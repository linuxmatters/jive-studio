package review

import "slices"

func conversation(tracks []Track) []Marker {
	if len(tracks) < 2 {
		return nil
	}
	// Skip the shared count-in and stop where the shortest recording ends.
	cue := tracks[0].Sound.SyncMS + tracks[0].OffsetMS
	for _, track := range tracks {
		if track.Sound.SyncMS == 0 || track.Sound.SyncMS+track.OffsetMS != cue {
			return nil
		}
	}
	return sharedMarkers(tracks, cue+1000)
}

func sharedMarkers(tracks []Track, start int64) []Marker {
	end := tracks[0].OffsetMS + int64(len(tracks[0].Sound.Levels))*10
	for _, track := range tracks {
		start = max(start, track.OffsetMS)
		end = min(end, track.OffsetMS+int64(len(track.Sound.Levels))*10)
	}
	if end <= start {
		return nil
	}

	n := int((end - start) / 10)
	sound, speech := make([]bool, n), make([]bool, n)
	words := make([][]int, len(tracks))
	var markers []Marker
	for i, track := range tracks {
		base := (start - track.OffsetMS) / 10
		levels := track.Sound.Levels[base : base+int64(n)]
		for t, level := range levels {
			if level >= -50 {
				sound[t] = true
			}
		}
		// Unlabelled sound breaks a pause but cannot establish spoken overlap.
		// Ignore suspect word spans stretched across long gaps.
		words[i] = make([]int, n)
		for k, w := range track.Words {
			if w.StartMS == nil || w.EndMS == nil || *w.EndMS-*w.StartMS > 1500 {
				continue
			}
			from := max(0, *w.StartMS/10-base)
			to := min(int64(n), *w.EndMS/10-base)
			for t := from; t < to; t++ {
				if levels[t] >= -35 {
					words[i][t] = k + 1
					speech[t] = true
				}
			}
		}
		for j := range words[:i] {
			markers = append(markers, overlaps(words, i, j, start)...)
		}
	}

	// Compare quiet gaps of at least 200 ms bracketed by audible words.
	var gaps []Marker
	var lengths []int64
	from := 0
	for t, audible := range sound {
		if !audible {
			continue
		}
		if t-from >= 20 && slices.Contains(speech[max(0, from-40):from], true) &&
			slices.Contains(speech[t:min(n, t+40)], true) {
			gaps = append(gaps, Marker{Kind: "Pause", Speaker: -1, StartMS: start + int64(from)*10, EndMS: start + int64(t)*10})
			lengths = append(lengths, int64(t-from)*10)
		}
		from = t + 1
	}
	slices.Sort(lengths)
	threshold := int64(1000)
	if len(lengths) >= 4 {
		q1, q3 := lengths[len(lengths)/4], lengths[3*len(lengths)/4]
		threshold = max(threshold, q3+3*(q3-q1)/2)
	}
	for _, gap := range gaps {
		if gap.EndMS-gap.StartMS > threshold {
			markers = append(markers, gap)
		}
	}
	return markers
}

func overlaps(words [][]int, i, j int, start int64) []Marker {
	var markers []Marker
	a, b := words[i], words[j]
	speaker := i
	for t := 0; t < len(a); {
		if a[t] == 0 || b[t] == 0 {
			// Point at the voice joining the other speaker.
			if a[t] != 0 {
				speaker = j
			} else if b[t] != 0 {
				speaker = i
			}
			t++
			continue
		}
		// Bridge short gaps between syllables. Require at least two words
		// per microphone to avoid marking a single acknowledgement.
		first, last, both := t, t, 0
		for ; t < len(a) && t-last <= 25; t++ {
			if a[t] != 0 && b[t] != 0 {
				last = t
				both++
			}
		}
		if both >= 30 && last-first+1 >= 40 && a[first] != a[last] && b[first] != b[last] {
			markers = append(markers, Marker{
				Kind: "Overlap", Speaker: speaker,
				StartMS: start + int64(first)*10, EndMS: start + int64(last+1)*10,
			})
		}
	}
	return markers
}

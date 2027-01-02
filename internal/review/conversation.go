package review

import "slices"

// A breath is short. The sounds of a quiet sentence last longer.
const shortSound = 30 // Blocks of 10 ms, in one pause.

func sharedMarkers(tracks []Track) []Marker {
	var start int64
	end := tracks[0].OffsetMS + int64(len(tracks[0].Sound.Levels))*10
	for _, track := range tracks {
		start = max(start, track.OffsetMS)
		end = min(end, track.OffsetMS+int64(len(track.Sound.Levels))*10)
	}
	if end <= start {
		return nil
	}

	n := int((end - start) / 10)
	sound, voice, speech := make([]bool, n), make([]bool, n), make([]bool, n)
	words := make([][]int, len(tracks))
	var markers []Marker
	for i, track := range tracks {
		base := (start - track.OffsetMS) / 10
		levels := track.Sound.Levels[base : base+int64(n)]
		usual, quiet := track.loudness()
		for t, level := range levels {
			if level >= quiet {
				sound[t] = true
			}
			if level >= usual-15 {
				voice[t] = true
			}
		}
		// Unlabelled sound breaks a pause but cannot establish spoken overlap.
		// Ignore suspect word spans stretched across long gaps.
		words[i] = make([]int, n)
		for k, w := range track.Words {
			if w.StartMS == nil || w.EndMS == nil {
				continue
			}
			from := max(0, *w.StartMS/10-base)
			to := min(int64(n), *w.EndMS/10-base)
			for t := from; t < to; t++ {
				voice[t] = true
				if levels[t] >= usual-15 && *w.EndMS-*w.StartMS <= 1500 {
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
	type span struct{ from, to int }
	beside := func(g span) bool {
		return slices.Contains(speech[max(0, g.from-40):g.from], true) &&
			slices.Contains(speech[g.to:min(n, g.to+40)], true)
	}
	var quiet []span
	var lengths []int64
	from := 0
	for t, audible := range sound {
		if !audible {
			continue
		}
		if gap := (span{from, t}); from < t {
			quiet = append(quiet, gap)
			if t-from >= 20 && beside(gap) {
				lengths = append(lengths, int64(t-from)*10)
			}
		}
		from = t + 1
	}
	slices.Sort(lengths)
	threshold := int64(1000)
	if len(lengths) >= 4 {
		q1, q3 := lengths[len(lengths)/4], lengths[3*len(lengths)/4]
		threshold = max(threshold, q3+3*(q3-q1)/2)
	}
	for i := 0; i < len(quiet); i++ {
		// A short, faint sound without a word does not end a pause.
		gap, last, faint := quiet[i], i, 0
		for j := i + 1; j < len(quiet); j++ {
			faint += quiet[j].from - gap.to
			if faint > shortSound || slices.Contains(voice[gap.to:quiet[j].from], true) {
				break
			}
			gap.to, last = quiet[j].to, j
		}
		if !beside(gap) {
			gap, last = quiet[i], i
		}
		if int64(gap.to-gap.from)*10 > threshold && beside(gap) {
			markers = append(markers, Marker{
				Kind: PauseMarker, Speaker: -1,
				StartMS: start + int64(gap.from)*10, EndMS: start + int64(gap.to)*10,
			})
		}
		i = last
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
				Kind: OverlapMarker, Speaker: speaker,
				StartMS: start + int64(first)*10, EndMS: start + int64(last+1)*10,
			})
		}
	}
	return markers
}

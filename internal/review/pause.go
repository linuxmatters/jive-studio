package review

import "slices"

// PauseCut is the quiet middle of a pause in absolute, aligned source frames.
// Faint sound can be a breath or a quiet word missing from the transcript.
type PauseCut struct {
	Start, End int
	Faint      bool
}

// Cover every 10 ms block touched, even with a fractional block of padding.
func levels(t Track, a, b int) []float64 {
	const rate = PlaybackRate
	a, b = a-t.PaddingFrames, b-t.PaddingFrames
	from, to := a*100/rate, (b*100+rate-1)/rate
	if a < 0 || a >= b || to > len(t.Sound.Levels) || b > Frame(t.Sound.DurationMS) {
		return nil
	}
	return t.Sound.Levels[from:to]
}

// PauseCuts shortens each Pause marker to that speaker's usual pause, with a
// separate sample for handovers. The editor checks music and existing edits.
func (s *Session) PauseCuts() []PauseCut {
	if !s.Synced() {
		return nil
	}
	lo, hi := 0, 0
	for _, t := range s.Tracks {
		hi = max(hi, t.PaddingFrames+Frame(t.Sound.DurationMS))
	}
	if s.StartFrame != nil {
		lo = *s.StartFrame
	}
	if s.EndFrame != nil {
		hi = *s.EndFrame
	}

	type span struct{ start, end, speaker int }
	var words []span
	for i, t := range s.Tracks {
		for _, w := range t.Words {
			if w.StartMS == nil || w.EndMS == nil {
				continue
			}
			a := max(lo, t.PaddingFrames+Frame(*w.StartMS))
			b := min(hi, t.PaddingFrames+Frame(*w.EndMS))
			if a < b {
				words = append(words, span{a, b, i})
			}
		}
	}
	slices.SortStableFunc(words, func(a, b span) int { return a.start - b.start })

	usual, limit, faint := make([]float64, len(s.Tracks)), make([]float64, len(s.Tracks)), make([]float64, len(s.Tracks))
	for i, t := range s.Tracks {
		usual[i], limit[i] = t.loudness()
		faint[i] = usual[i] - 50
	}
	audible := func(i, a, b int) bool {
		l := levels(s.Tracks[i], a, b)
		return len(l) > 0 && slices.Max(l) >= usual[i]-15
	}
	quiet := func(a, b int, limit []float64) bool {
		for i, t := range s.Tracks {
			l := levels(t, a, b)
			if len(l) == 0 || !(slices.Max(l) < limit[i]) {
				return false
			}
		}
		return true
	}

	// Take the union before measuring gaps. A short interjection can finish
	// while a longer word is still in progress on another microphone.
	samples := make(map[int][]int)
	var last span
	for _, w := range words {
		length := w.start - last.end
		if last.end != 0 && length >= Frame(200) && length <= Frame(3000) {
			g := span{last.end, w.start, last.speaker}
			if last.speaker != w.speaker {
				g.speaker = -1
			}
			clear := audible(last.speaker, max(last.start, last.end-Frame(400)), last.end) &&
				audible(w.speaker, w.start, min(w.end, w.start+Frame(400))) &&
				quiet(g.start+Frame(50), g.end-Frame(50), limit)
			if clear {
				samples[g.speaker] = append(samples[g.speaker], length)
			}
		}
		if w.end > last.end {
			last = w
		}
	}
	for _, durations := range samples {
		slices.Sort(durations)
	}

	var cuts []PauseCut
	for _, m := range s.Markers {
		from, to := Frame(m.StartMS), Frame(m.EndMS)
		if m.Kind != PauseMarker || from < lo || to > hi {
			continue
		}
		next := slices.IndexFunc(words, func(w span) bool { return w.start >= (from+to)/2 })
		if next < 1 {
			continue
		}
		speaker := words[next].speaker
		if slices.MaxFunc(words[:next], func(a, b span) int { return a.end - b.end }).speaker != speaker {
			speaker = -1
		}
		remain := Frame(400)
		if durations := samples[speaker]; len(durations) >= 8 {
			remain = max(remain, durations[len(durations)/2])
		}
		start, end := from+remain/2, to-(remain-remain/2)
		// A timed word can be too quiet to interrupt the marker.
		if start >= end || slices.ContainsFunc(words, func(w span) bool { return w.start < end && w.end > start }) {
			continue
		}
		// Look 150 ms beyond the cut in case a microphone moves by 90 ms.
		cuts = append(cuts, PauseCut{start, end, !quiet(start-Frame(150), end+Frame(150), faint)})
	}
	return cuts
}

// OnePause lengthens a cut of words that has a pause on each side, so that one
// natural pause stays instead of two. It keeps the longer pause, and 20 ms of
// the shorter one beside the next word. No timed word, other cut or voice
// without a word goes with it.
func (s *Session) OnePause(start, end int) (int, int) {
	if s.voice == nil {
		for _, t := range s.Tracks {
			speech, _ := t.loudness()
			s.voice = append(s.voice, speech-15)
		}
	}
	lo, hi := 0, 0
	for _, t := range s.Tracks {
		hi = max(hi, t.PaddingFrames+Frame(t.Sound.DurationMS))
	}
	limit := func(a, b int) {
		// Sound that continues past the cut leaves no pause there.
		if a < start {
			lo = max(lo, min(b, start))
		}
		if b > end {
			hi = min(hi, max(a, end))
		}
	}
	if s.StartFrame != nil {
		limit(0, *s.StartFrame)
	}
	if s.EndFrame != nil {
		limit(*s.EndFrame, max(hi, *s.EndFrame))
	}
	for _, c := range s.Cuts {
		if c.MuteTrack == 0 {
			limit(c.StartFrame+s.OriginFrame, c.EndFrame+s.OriginFrame)
		}
	}
	for _, t := range s.Tracks {
		for _, w := range t.Words {
			if w.StartMS != nil && w.EndMS != nil {
				limit(t.PaddingFrames+Frame(*w.StartMS), t.PaddingFrames+Frame(*w.EndMS))
			}
		}
	}
	const block, most = PlaybackRate / 100, 6 // Less than 60 ms can be a click or the edge of a word.
	for i, t := range s.Tracks {
		voiced := func(j int) bool {
			return j >= 0 && j < len(t.Sound.Levels) && t.Sound.Levels[j] >= s.voice[i]
		}
		first, n := 0, 0
		for j := (start - t.PaddingFrames) / block; n < most && t.PaddingFrames+j*block > lo; j-- {
			if voiced(j - 1) {
				if n++; n == 1 {
					first = j
				}
			}
		}
		if n == most {
			lo = max(lo, min(start, t.PaddingFrames+first*block))
		}
		n = 0
		for j := (end - t.PaddingFrames + block - 1) / block; n < most && t.PaddingFrames+j*block < hi; j++ {
			if voiced(j) {
				if n++; n == 1 {
					first = j
				}
			}
		}
		if n == most {
			hi = min(hi, max(end, t.PaddingFrames+first*block))
		}
	}
	before, after := start-lo, hi-end
	switch {
	case min(before, after) < Frame(40):
		return start, end
	case before < after:
		return lo + Frame(20), end
	}
	return start, hi - Frame(20)
}

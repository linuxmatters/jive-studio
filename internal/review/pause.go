package review

import "slices"

// PauseCut is the quiet middle of a pause in absolute, aligned source frames.
type PauseCut struct{ Start, End int }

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

// PauseCuts suggests cuts using each speaker's usual pauses and a separate
// sample for handovers. The editor checks music and existing edits.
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

	audible := func(i, a, b int) bool {
		l := levels(s.Tracks[i], a, b)
		return len(l) > 0 && slices.Max(l) >= -35
	}
	quiet := func(a, b int, limit float64) bool {
		for _, t := range s.Tracks {
			l := levels(t, a, b)
			if len(l) == 0 || !(slices.Max(l) < limit) {
				return false
			}
		}
		return true
	}

	// Take the union before measuring gaps. A short interjection can finish
	// while a longer word is still in progress on another microphone.
	samples := make(map[int][]int)
	var gaps []span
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
				quiet(g.start+Frame(50), g.end-Frame(50), -50)
			if clear {
				samples[g.speaker] = append(samples[g.speaker], length)
				if length > Frame(1000) {
					gaps = append(gaps, g)
				}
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
	for _, g := range gaps {
		durations := samples[g.speaker]
		if len(durations) < 8 {
			continue
		}
		q1, q3 := durations[len(durations)/4], durations[3*len(durations)/4]
		if g.end-g.start <= q3+3*(q3-q1)/2 {
			continue
		}
		remain := max(Frame(400), q3)
		start, end := g.start+remain/2, g.end-(remain-remain/2)
		// Leave 60 ms clear even if a microphone moves by 90 ms.
		if quiet(start-Frame(150), end+Frame(150), -70) {
			cuts = append(cuts, PauseCut{start, end})
		}
	}
	return cuts
}

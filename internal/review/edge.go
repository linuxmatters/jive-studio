package review

// WordBoundaryMS keeps up to 100 ms of quiet before a word or 200 ms after it.
// Both the transcript and the levels on every microphone must allow the gap.
func (s *Session) WordBoundaryMS(at int64, start bool) int64 {
	from, to := at, min(at+200, s.DurationMS())
	if start {
		from, to = max(0, at-100), at
	}
	exclude := func(begin, end int64) {
		if begin >= to || end <= from {
			return
		}
		if start {
			from = min(at, end)
		} else {
			to = max(at, begin)
		}
	}
	for _, t := range s.Tracks {
		_, quiet := t.loudness()
		for _, w := range t.Words {
			if w.StartMS != nil && w.EndMS != nil {
				exclude(t.OffsetMS+*w.StartMS, t.OffsetMS+*w.EndMS)
			}
		}
		// A manual cue can put a 10 ms block across the word boundary.
		for i := max(0, from-t.OffsetMS) / 10; i*10 < min(to-t.OffsetMS, t.Sound.DurationMS); i++ {
			if i >= int64(len(t.Sound.Levels)) || t.Sound.Levels[i] >= quiet {
				begin := t.OffsetMS + i*10
				exclude(begin, begin+10)
			}
		}
		if from == to {
			return at
		}
	}
	if start {
		return from
	}
	return to
}

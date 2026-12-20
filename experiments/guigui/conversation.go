package desktop

import "slices"

func (t turn) start() int { return t.Words[0].Start }
func (t turn) end() int   { return t.Words[len(t.Words)-1].End }

// Leave the upper fence of the handover durations, not a fixed timer.
// The example includes several short gaps. Only flag an unusually long
// gap if shortening it would remove at least half its duration.
func conversation(turns []turn, tracks [3][]int16) ([]turn, []marker) {
	var gaps []int
	end := 0
	for _, t := range turns {
		if end > 0 && t.start() > end {
			gaps = append(gaps, t.start()-end)
		}
		end = max(end, t.end())
	}
	slices.Sort(gaps)
	short, long := gaps[len(gaps)/4], gaps[3*len(gaps)/4]
	keep := long + 3*(long-short)/2
	var rows []turn
	var markers []marker
	end = 0
	for _, t := range turns {
		gap := t.start() - end
		if end > 0 && gap > 2*keep && silent(tracks, end, t.start()) {
			// An empty, protected line puts the gap in reading order.
			rows = append(rows, turn{-1, []word{{Start: end, End: t.start()}}})
			start := end + keep/2
			markers = append(markers, marker{edit{start, start + gap - keep, -1}, len(rows) - 1, "Pause", false})
		}
		if gap < 0 {
			// Only Tom's first interruption is muted in the simulated edit.
			markers = append(markers, marker{edit{t.start(), t.end(), t.Speaker}, len(rows), "Overlap", len(rows) == 3})
		}
		rows = append(rows, t)
		end = max(end, t.end())
	}
	return rows, markers
}

func silent(tracks [3][]int16, start, end int) bool {
	for _, track := range tracks {
		for _, sample := range track[start:end] {
			if sample != 0 {
				return false
			}
		}
	}
	return true
}

// Keep the audible fragments of each turn. A drag can cut part of a
// word, so an edit that touches a word need not silence the whole word.
func (e *editor) contributions(edits []edit) {
	e.live = make([][]edit, len(e.turns))
	for i, t := range e.turns {
		if t.Speaker < 0 {
			continue
		}
		parts := []edit{{t.start(), t.end(), t.Speaker}}
		for _, m := range edits {
			if m.Speaker >= 0 && m.Speaker != t.Speaker {
				continue
			}
			var next []edit
			for _, a := range parts {
				if a.Start < m.Start {
					next = append(next, edit{a.Start, min(a.End, m.Start), a.Speaker})
				}
				if a.End > m.End {
					next = append(next, edit{max(a.Start, m.End), a.End, a.Speaker})
				}
			}
			parts = next
		}
		e.live[i] = parts
	}
}

func (e *editor) audible(row, start, end int) bool {
	for _, a := range e.live[row] {
		if max(start, a.Start) < min(end, a.End) {
			return true
		}
	}
	return false
}

func (e *editor) overlapping(row int, w word) bool {
	for _, a := range e.live[row] {
		start, end := max(a.Start, w.Start), min(a.End, w.End)
		if start >= end {
			continue
		}
		for i, t := range e.turns {
			if t.Speaker != a.Speaker && e.audible(i, start, end) {
				return true
			}
		}
	}
	return false
}

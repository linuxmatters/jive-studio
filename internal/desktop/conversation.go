package desktop

// A pause and a sound without words have rows without a speaker.
const pauseRow = -1

func soundRow(track int) int { return -2 - track }

type turn struct {
	Speaker int // A track, pauseRow or a soundRow.
	Words   []word
}

type word struct {
	Text       string
	Start, End int
	Source     int // Index in the recording's original transcript, including untimed words.
}

func (t turn) start() int { return t.Words[0].Start }
func (t turn) end() int   { return t.Words[len(t.Words)-1].End }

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

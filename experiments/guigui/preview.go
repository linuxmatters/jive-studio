package desktop

import "strings"

func (e *editor) hasSecondAttempt() bool {
	if e.reviewIndex < 0 {
		return false
	}
	_, end := e.secondOccurrence(e.markers[e.reviewIndex])
	return end > 0
}

// Both attempts share a marker number. Move the highlight, not the
// selection, so the speech between the attempts is never selected.
func (e *editor) displayedMarker(i int) marker {
	m := e.markers[i]
	if i == e.reviewIndex && e.secondAttempt.end > 0 {
		m.Start, m.End, m.row = e.secondAttempt.start, e.secondAttempt.end, e.secondRow
	}
	return m
}

func (e *editor) preview(i int, second bool) {
	m := e.markers[i]
	if e.previewing == &e.markers[i] && second == (e.secondAttempt.end > 0) {
		e.toggle()
		return
	}
	next, last := e.secondOccurrence(m)
	lo, hi := 0, e.length
	attempt := span{}
	if second {
		if last <= next {
			return
		}
		lo = m.End
		m.Start, m.End = next, last
		attempt = span{next, last}
		m.row = markerRow(e.turns, m.title, m.edit)
		if m.row < 0 {
			return
		}
		e.secondRow = m.row
	} else if next >= m.End {
		hi = next
	}
	start, end := e.previewRange(m)
	start, end = max(lo, start), min(hi, end)
	if e.player.OutputTime(start) >= e.player.OutputTime(end) {
		return
	}
	if e.readOnly {
		if attempt != e.secondAttempt {
			e.currentRow = m.row
			e.reveal = true
		}
		if m.Speaker >= 0 && e.from == e.to && e.window.start == e.window.end {
			e.selectedTrack = m.Speaker
		}
		e.reviewIndex = i
	}
	e.secondAttempt = attempt
	e.notice = ""
	e.previewing = &e.markers[i]
	e.mixEnd = 0
	e.previewEnd = end
	e.player.Pause()
	e.player.Seek(start)
	e.player.PlayUntil(end)
}

func (e *editor) previewIcon(i int, second bool) (string, string) {
	if e.previewing != &e.markers[i] || second != (e.secondAttempt.end > 0) {
		return "play", "Play this passage in context"
	}
	if e.player.Playing() {
		return "pause", "Pause this preview"
	}
	return "play", "Resume this preview"
}

func (e *editor) previewRange(m marker) (int, int) {
	// Hear the lead into the shared count, even if the transcript
	// places a sentence boundary immediately before it.
	if e.readOnly && m.title == "Sync" {
		return max(0, m.Start-4*playbackRate), min(e.length, m.End+playbackRate)
	}
	// Measure context on the edited clock so a cut costs no listening time.
	edge := func(sample, direction int) int {
		const limit = 3 * playbackRate
		anchor := e.player.OutputTime(sample)
		phrase, fallback := limit+1, limit+1
		for i, t := range e.turns {
			for j, w := range t.Words {
				at, last := w.End, j
				if direction < 0 {
					at, last = w.Start, j-1
				}
				gap := direction * (e.player.OutputTime(at) - anchor)
				if gap < playbackRate/2 || gap > limit || !e.audible(i, w.Start, w.End) {
					continue
				}
				if e.overlapping(i, word{Start: at - 1, End: at + 1}) {
					continue
				}
				if last < 0 || last == len(t.Words)-1 || strings.ContainsAny(t.Words[last].Text, ".,?!:;") {
					phrase = min(phrase, gap)
				}
				if gap >= playbackRate {
					fallback = min(fallback, gap)
				}
			}
		}
		if phrase <= limit {
			return e.player.SourceTime(anchor + direction*phrase)
		}
		if fallback > limit {
			fallback = playbackRate
		}
		return e.player.SourceTime(anchor + direction*fallback)
	}
	return edge(m.Start, -1), edge(m.End, 1)
}

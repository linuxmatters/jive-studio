package main

import "strings"

func (e *editor) previewRange(m marker) (int, int) {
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

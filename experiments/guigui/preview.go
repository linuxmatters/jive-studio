package main

import "strings"

func (e *editor) previewIcon(i int) (string, string) {
	if e.previewing != &e.markers[i] {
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

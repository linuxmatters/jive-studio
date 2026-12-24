package desktop

import (
	"strings"

	"github.com/linuxmatters/jive-studio/internal/locale"
	"github.com/linuxmatters/jive-studio/internal/review"
	"github.com/nicksnyder/go-i18n/v2/i18n"
)

func (e *editor) hasSecondAttempt() bool {
	if e.reviewIndex < 0 {
		return false
	}
	_, ok := e.repeatMarker(e.markers[e.reviewIndex])
	return ok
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

// A restart counts once for navigation, but each occurrence has its own
// words, preview and action, even before the producer visits the marker.
type inlineMarker struct {
	marker
	index  int
	second bool
}

func (e *editor) inlineMarkers(dst []inlineMarker) []inlineMarker {
	dst = dst[:0]
	for i, m := range e.markers {
		dst = append(dst, inlineMarker{m, i, false})
		if repeat, ok := e.repeatMarker(m); ok {
			dst = append(dst, inlineMarker{repeat, i, true})
		}
	}
	return dst
}

func (e *editor) activeMarker(m inlineMarker) bool {
	return m.index == e.reviewIndex && m.second == (e.secondAttempt.end > 0)
}

func (e *editor) seekInline(m inlineMarker) {
	if m.second {
		e.seek(m.Start, m.row, e.caretAt(m.Start, m.Speaker))
		e.reviewIndex, e.secondRow = m.index, m.row
		e.secondAttempt = span{m.Start, m.End}
	} else {
		e.seekMarker(m.index)
	}
	e.reveal = false
}

func (e *editor) requestCut(m inlineMarker) {
	if !e.player.Playing() {
		e.seekInline(m)
		return
	}
	// Show Cut all voices without interrupting the listening pass.
	e.reviewIndex = m.index
	e.secondAttempt = span{}
	if m.second {
		e.secondRow = m.row
		e.secondAttempt = span{m.Start, m.End}
	}
}

func (e *editor) preview(i int, second bool) {
	m := e.markers[i]
	if e.previewing == &e.markers[i] && second == (e.secondAttempt.end > 0) {
		e.toggle()
		return
	}
	lo, hi := 0, e.length
	attempt := span{}
	repeat, ok := e.repeatMarker(m)
	if second {
		if !ok {
			return
		}
		lo, m = m.End, repeat
		e.secondRow = m.row
		attempt = span{m.Start, m.End}
	} else if ok {
		hi = repeat.Start
	}
	var start, end int
	if m.applied {
		start, end = e.reviewRange(m)
	} else {
		start, end = e.previewRange(m)
	}
	start, end = max(lo, start), min(hi, end)
	if e.player.OutputTime(start) >= e.player.SpeechEnd(end) {
		return
	}
	if attempt != e.secondAttempt {
		e.currentRow = m.row
		e.reveal = true
	}
	if m.Speaker >= 0 && e.from == e.to && e.window.start == e.window.end {
		e.selectedTrack = m.Speaker
	}
	e.reviewIndex = i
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
		if e.markers[i].applied {
			return "play", locale.Say(i18n.Message{ID: "review-this-edit-in-the-mix", Other: "Review this edit in the mix"})
		}
		return "play", locale.Say(i18n.Message{ID: "play-this-passage-in-context", Other: "Play this passage in context"})
	}
	if e.player.Playing() {
		return "pause", locale.Say(i18n.Message{ID: "pause-this-preview", Other: "Pause this preview"})
	}
	return "play", locale.Say(i18n.Message{ID: "resume-this-preview", Other: "Resume this preview"})
}

// Review the clicked turn, not the speaker who happens to be audible
// at the playhead. A pause or a removed turn needs speech on both sides.
func (e *editor) reviewRange(m marker) (int, int) {
	lo, hi := e.programme()
	if m.End <= lo || m.Start >= hi {
		// An explicit review can audition an edit outside the programme.
		lo, hi = 0, e.length
	}
	t := e.turns[m.row]
	start, end := max(lo, t.start()), min(hi, t.end())
	if t.Speaker >= 0 && m.Start < end && m.End > start && m.End <= t.end() &&
		e.player.OutputTime(start) < e.player.SpeechEnd(end) {
		return start, end
	}
	// Anchor the context to speech rather than the middle of a gap.
	// Otherwise both ends of a short review can land in silence.
	before, after := -1, e.length+1
	for _, parts := range e.live {
		for _, part := range parts {
			if part.End <= m.Start {
				before = max(before, part.End)
			}
			if part.Start >= m.End {
				after = min(after, part.Start)
			}
		}
	}
	if before >= lo {
		m.Start = before
	}
	if after <= hi {
		m.End = after
	}
	start, end = e.previewRange(m)
	return max(lo, start), min(hi, end)
}

func (e *editor) previewRange(m marker) (int, int) {
	// Hear the lead into the shared count, even if the transcript
	// places a sentence boundary immediately before it.
	if m.kind == review.SyncMarker {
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

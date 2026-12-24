package desktop

import (
	"slices"

	"github.com/linuxmatters/jive-studio/internal/locale"
	"github.com/nicksnyder/go-i18n/v2/i18n"
)

func (e *editor) duration(a edit) int {
	if len(e.player.placements) > 0 {
		// A selection removes source time, never a music lead-in.
		n := 0
		for _, p := range e.player.parts {
			n += max(0, min(p.End, a.End)-max(p.Start, a.Start))
		}
		return n
	}
	return e.player.OutputTime(a.End) - e.player.OutputTime(a.Start)
}

func (e *editor) rowAt(pos int) int {
	row := 0
	for i, t := range e.turns {
		if t.start() > pos {
			break
		}
		row = i
	}
	return row
}

// Prefer the most recent audible speaker during playback. A muted
// interruption must not take the highlight away from the main speaker.
func (e *editor) playbackRow(pos int) int {
	row := e.rowAt(pos)
	t := e.turns[row]
	if t.Speaker == pauseRow {
		return row
	}
	for i := row; i >= 0; i-- {
		if e.audible(i, pos, pos+1) {
			return i
		}
	}
	if t.Speaker < 0 && pos < t.end() {
		return row // A sound that nobody talks over.
	}
	for row > 0 && len(e.live[row]) == 0 {
		row--
	}
	return row
}

func (e *editor) textRow() int {
	for i := len(e.turns) - 1; i > 0; i-- {
		if e.rowStart(i) <= e.from {
			return i
		}
	}
	return 0
}

func (e *editor) seek(pos, row, caret int) {
	e.notice = ""
	e.player.Pause()
	e.player.Seek(pos)
	e.endPreview()
	e.reviewIndex = -1
	e.typing = false
	e.window = span{}
	e.currentRow = row
	e.selectedTrack = e.turns[row].Speaker
	e.wordEnd = 0
	e.from, e.to = caret, caret
	e.resetText = true
}

// A time selection can cover disjoint words in reading order. Use a
// native selection only when it would not include unrelated speech.
func (e *editor) selectTime(start, end, track int) {
	e.seek(start, e.playbackRow(start), e.caretAt(start, track))
	// The nearest word can belong to a different mic, especially in silence.
	e.selectedTrack = track
	e.window = span{start, end}
	e.reveal = true
	if start == end {
		e.currentRow = e.textRow()
		return
	}
	first, last := -1, -1
	skipped, disjoint := false, false
	for i, t := range e.turns {
		if t.Speaker < 0 {
			continue
		}
		for j, w := range t.Words {
			s := e.spans[i][j]
			if !e.audible(i, max(start, w.Start), min(end, w.End)) {
				skipped = first >= 0
				continue
			}
			if first < 0 {
				first = s.start
			}
			last = s.end
			disjoint = disjoint || skipped
		}
	}
	if first >= 0 {
		e.from = first
	}
	e.to = e.from
	if first >= 0 && !disjoint {
		e.to = last
	}
}

// A caret keeps the clicked word's start. A waveform click keeps its exact
// sample, even at zero or in the middle of a word.
func (e *editor) markSample() int {
	if a, row, _, _ := e.selectedAudio(); row >= 0 {
		return a.Start
	}
	if e.wordEnd > 0 {
		// Seeking into a cut skips to its end. The clicked word still
		// identifies the original source position.
		return e.caretWord().Start
	}
	return e.player.Position()
}

func (e *editor) caretAt(pos, track int) int {
	row := e.rowAt(pos)
	caret := e.rowStart(row)
	if pos >= e.turns[row].end() {
		caret = e.spans[row][len(e.spans[row])-1].end
	}
	for i, t := range e.turns {
		if !e.audible(i, pos, pos+1) {
			continue
		}
		for j, w := range t.Words {
			if w.Start <= pos && pos < w.End {
				caret = e.spans[i][j].start
				if t.Speaker == track {
					return caret
				}
				break
			}
		}
	}
	return caret
}

func (e *editor) seekStamp(row int) {
	// A muted turn can share its timecode with another speaker. Honour
	// the clicked row without scrolling the document under the pointer.
	e.seek(e.turns[row].start(), row, e.rowStart(row))
	if e.turns[row].Speaker >= 0 {
		// A subsequent Move to must retain the incoming word.
		e.wordEnd = e.displayedWord(row, 0).End
	}
}

// Step from the candidate, not the end of its preview. Two markers can
// share a time, and one preview can run past the next candidate.
func (e *editor) adjacentMarker(direction int) int {
	if e.reviewIndex >= 0 {
		return e.reviewIndex + direction
	}
	pos := e.player.Position()
	prev := -1
	for i, m := range e.markers {
		if m.Start >= pos {
			if direction > 0 {
				return i
			}
			break
		}
		prev = i
	}
	if direction > 0 {
		return len(e.markers)
	}
	return prev
}

func (e *editor) seekMarker(i int) {
	if i < 0 || i >= len(e.markers) {
		return
	}
	m := e.markers[i]
	caret := e.rowStart(m.row)
	for j, w := range e.turns[m.row].Words {
		if w.End > m.Start {
			caret = e.spans[m.row][j].start
			break
		}
	}
	e.seek(m.Start, m.row, caret)
	if m.Speaker >= 0 {
		// A waveform mute in silence can sit beside another voice's row.
		e.selectedTrack = m.Speaker
	}
	e.reviewIndex = i
	e.reveal = true
}

func (e *editor) jump(direction int) bool {
	pos := e.player.Position()
	target, row := 0, 0
	for i, parts := range e.live {
		if len(parts) == 0 {
			continue
		}
		start := parts[0].Start
		if direction > 0 && start > pos {
			target, row = start, i
			break
		}
		if direction < 0 && start < pos {
			target, row = start, i
		}
	}
	if direction > 0 && target == 0 {
		return false
	}
	e.seek(target, row, e.caretAt(target, e.turns[row].Speaker))
	return true
}

// A cut can remove words the editor did not select. Name every affected
// voice, including the third speaker in a staggered interruption.
func (e *editor) atRisk(a edit) string {
	return e.cutRisk(a, false)
}

func (e *editor) cutRisk(a edit, marker bool) string {
	var affected []string
	for i, t := range e.turns {
		if !e.audible(i, a.Start, a.End) {
			continue
		}
		for j, w := range t.Words {
			s := e.spans[i][j]
			if !e.audible(i, max(w.Start, a.Start), min(w.End, a.End)) {
				continue
			}
			if marker {
				// Previewing a marker leaves any previous selection intact.
				// Only the indicated speaker's phrase belongs to this cut.
				if t.Speaker == a.Speaker && w.Start >= a.Start && w.End <= a.End {
					continue
				}
			} else if e.window.end > e.window.start || s.end > e.from && s.start < e.to && s.start != s.end {
				continue
			}
			if slices.Contains(affected, e.presenters[t.Speaker]) {
				continue
			}
			affected = append(affected, e.presenters[t.Speaker])
			break
		}
	}
	switch n := len(affected); {
	case n == 0:
		return ""
	case n <= 2:
		return named(affected)
	case n == len(e.presenters):
		return locale.Say(i18n.Message{
			ID:          "all-voices",
			Description: "It goes into sentences such as \"Cut also removes speech from ...\".",
			Other:       "all voices",
		})
	default:
		return locale.Say(i18n.Message{
			ID:          "other-voices",
			Description: "It goes into sentences such as \"Cut also removes speech from ...\".",
			Other:       "other voices",
		})
	}
}

// Selected words leave one pause. A selection on the waveform is exact.
func (e *editor) selectionCut(a edit) edit {
	if e.window.end > e.window.start {
		return edit{a.Start, a.End, -1}
	}
	return wordCut(e.session, a)
}

func (e *editor) cutAudio(explicit bool) {
	a, _, ok, _ := e.selectedAudio()
	if !ok {
		return
	}
	if !explicit && e.atRisk(a) != "" {
		e.notice = locale.Say(otherSpeechOverlapsUseCutAllVoicesToText)
		return
	}
	e.changePassage(e.selectionCut(a), false)
}

// A waveform can select a cough without any timed words. Check the
// retained microphone, not the transcript, for an existing mute.
func (e *editor) canMute(a edit) bool {
	for _, part := range e.player.parts {
		if part.Start < a.End && part.End > a.Start && slices.Contains(part.Speakers, a.Speaker) {
			return true
		}
	}
	return false
}

func (e *editor) muteAudio() {
	a, _, _, ok := e.selectedAudio()
	if !ok {
		return
	}
	e.changePassage(a, false)
}

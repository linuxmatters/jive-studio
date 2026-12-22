package desktop

import (
	"fmt"
	"slices"

	"github.com/linuxmatters/jive-studio/internal/review"
)

// Markers refer to source samples, never to the changing output clock.
type marker struct {
	edit
	row     int
	title   string
	applied bool
}

// A snapshot shares the immutable word mapping and marker list until an edit.
type revision struct {
	document
	markers  []marker
	from, to int
	window   span // Exact source samples for a waveform drag, independent of word boundaries.
}

type editor struct {
	revision
	session            *review.Session
	pauseSession       *review.Session
	pauseCuts          []edit
	suggestions        []marker
	editUndo, editRedo []decisions
	saveCountdown      int
	presenters         []string
	selectedTrack      int
	cueDrag            bool
	wordEnd            int // End of the word clicked in the text, never a waveform position.
	notice             string
	musicIssue         string
	mixEnd             int  // Output frame, including music-only intervals.
	unplaced           int  // Words retained in the transcript without a timed selection.
	readOnly           bool // Original recording view. Sessions allow text corrections.
	reviewIndex        int  // Current candidate, or -1 after a manual seek.
	turns              []turn
	live               [][]edit
	currentRow         int
	reveal             bool
	player             *playback
	sourceLengths      []int
	length             int
	past, future       []revision
	resetText          bool
	typing             bool
	previewEnd         int
	previewing         *marker
	secondAttempt      span
	secondRow          int
	generation         int
}

func firstCut(turns []turn, tracks [3][]int16) editor {
	turns, suggestions := conversation(turns, tracks)
	e := editor{turns: turns, length: len(tracks[0]), player: newPlayback(tracks[:], 32768)}
	e.document = newDocument(turns)
	// Simulate a confident cut and leave the hesitation for review.
	e.markers = []marker{
		{edit{turns[0].Words[0].Start, turns[0].Words[2].End, -1}, 0, "False start", true},
		{edit{turns[4].Words[1].Start, turns[4].Words[1].End, -1}, 4, "Hesitation", false},
	}
	e.markers = append(e.markers, suggestions...)
	e.remix(0)
	return e
}

func (e *editor) remember() {
	e.past = append(e.past, e.revision)
	e.future = nil
	e.typing = false
}

func (e *editor) history(redo bool) {
	if e.session != nil {
		e.passageHistory(redo)
		return
	}
	if e.readOnly {
		return
	}
	src, dst := &e.past, &e.future
	if redo {
		src, dst = dst, src
	}
	n := len(*src)
	if n == 0 {
		return
	}
	*dst = append(*dst, e.revision)
	prev := (*src)[n-1]
	*src = (*src)[:n-1]
	audioChanged := !slices.Equal(e.markers, prev.markers)
	e.revision = prev
	e.typing = false
	e.resetText = true
	if audioChanged {
		e.remix(e.player.Position())
	}
}

func (e *editor) correct(value string, a, b int) {
	if value == e.text {
		return
	}
	if e.session != nil {
		if a != b || !e.correctWord(value, a) {
			e.resetText = true
			e.notice = "Type over one word or right-click the selection for Correct text"
		}
		return
	}
	if e.readOnly {
		return
	}
	if e.protectedSelection() {
		e.resetText = true
		return
	}
	d := e.revise(value, a)
	if d.text == e.text {
		e.resetText = true
		return
	}

	// Treat typing over a selection as one correction, not an undo
	// step for every letter. Moving the caret ends the group.
	inserting := a > e.from && a == b && a <= len(value) && value[a:] == e.text[e.to:] && value[a-1] != '\n'
	if !inserting || !e.typing || e.from != e.to {
		e.remember()
	}
	e.typing = inserting
	e.player.Pause()
	e.endPreview()
	e.document = d
	e.from, e.to = a, b
	e.window = span{}
	e.resetText = d.text != value
}

func (e *editor) remix(position int) {
	var edits []edit
	for _, m := range e.markers {
		if m.applied {
			edits = append(edits, m.edit)
		}
	}
	e.musicIssue = ""
	if e.session != nil && e.session.Synced() {
		if err := e.player.ApplySession(edits, e.session); err != nil {
			e.musicIssue = err.Error()
		}
	} else {
		e.player.Apply(edits)
	}
	e.contributions(edits)
	e.player.Seek(position)
	e.followPlayback(e.player.Position())
	e.endPreview()
	e.generation++
}

func (e *editor) leadIn(start int) int {
	return e.player.SourceTime(max(0, e.player.OutputTime(start)-playbackRate))
}

func (e *editor) toggleMarker(i int) {
	if e.readOnly {
		return
	}
	e.remember()
	e.markers = slices.Clone(e.markers)
	m := e.markers[i]
	if m.title == "" {
		e.markers = slices.Delete(e.markers, i, i+1)
	} else {
		e.markers[i].applied = !m.applied
	}
	e.remix(e.leadIn(m.Start))
}

func (e *editor) applySelection(a edit, row int) {
	if e.readOnly {
		return
	}
	for i, m := range e.markers {
		if m.edit == a {
			if !m.applied {
				e.toggleMarker(i)
			}
			return
		}
	}
	e.remember()
	e.markers = append(slices.Clone(e.markers), marker{edit: a, row: row, applied: true})
	e.remix(e.leadIn(a.Start))
}

// A text range can span speakers. Take the union in source time, not the
// time of the last word in reading order: the last turn can be an overlap.
func (e *editor) selectedAudio() (a edit, row int, canCut, canMute bool) {
	if e.window.end > e.window.start {
		a = edit{Start: e.window.start, End: e.window.end, Speaker: -1}
		if e.session != nil && e.selectedTrack >= 0 {
			a.Speaker = e.selectedTrack
			canMute = e.canMute(a)
		}
		return a, e.rowAt(a.Start), e.duration(a) > 0, canMute
	}
	row = -1
	if e.from == e.to {
		return
	}
	for i, t := range e.turns {
		if t.Speaker < 0 {
			continue
		}
		for j, w := range t.Words {
			s := e.spans[i][j]
			if s.start >= e.to || s.end <= e.from || s.start == s.end {
				continue
			}
			if row < 0 {
				row = i
				a.Start = w.Start
				a.Speaker = t.Speaker
			}
			if t.Speaker != a.Speaker {
				a.Speaker = -1
			}
			a.Start = min(a.Start, w.Start)
			a.End = max(a.End, w.End)
			canMute = canMute || e.audible(i, w.Start, w.End)
		}
	}
	return a, row, e.duration(a) > 0, canMute && a.Speaker >= 0
}

func (e *editor) displayedWord(i, j int) word {
	w := e.turns[i].Words[j]
	row := e.spans[i]
	for k := j + 1; k < len(row) && row[k] == row[j]; k++ {
		next := e.turns[i].Words[k]
		w.Start, w.End = min(w.Start, next.Start), max(w.End, next.End)
	}
	return w
}

func (e *editor) caretWord() word {
	for i, t := range e.turns {
		for j := range t.Words {
			s := e.spans[i][j]
			if s.end > e.from || s.start == e.from || (e.from == e.to && s.end == e.from) {
				return e.displayedWord(i, j)
			}
		}
	}
	end := e.turns[len(e.turns)-1].end()
	return word{Start: end, End: end}
}

// Follow the sound without replacing a deliberate text or time selection.
func (e *editor) followPlayback(pos int) {
	e.currentRow = e.playbackRow(pos)
	if e.from != e.to || e.window.start < e.window.end {
		return
	}
	e.wordEnd = 0
	if e.previewing == nil {
		e.selectedTrack = e.turns[e.currentRow].Speaker
	}
	// In the gap between two words, keep the caret at the end of the
	// preceding word. Jumping to the row start would scroll back a line.
	caret := e.rowStart(e.currentRow)
	for j, w := range e.turns[e.currentRow].Words {
		if w.Start > pos {
			break
		}
		s := e.spans[e.currentRow][j]
		if pos < w.End {
			caret = s.start
			break
		}
		caret = s.end
	}
	if caret != e.from {
		e.from, e.to = caret, caret
		e.resetText = true
		e.typing = false
	}
}

func (e *editor) endPreview() {
	e.mixEnd = 0
	e.previewing = nil
	e.previewEnd = 0
	e.secondAttempt = span{}
}

func (e *editor) toggle() {
	switch {
	case e.player.Playing():
		e.player.Pause()
		e.followPlayback(e.player.Position())
	case e.mixEnd > e.player.OutputPosition():
		e.player.PlayUntilOutput(e.mixEnd)
	case e.previewing != nil:
		e.player.PlayUntil(e.previewEnd)
	default:
		// An explicit selection can audition audio outside the programme.
		var start, end int
		if a, _, ok, _ := e.selectedAudio(); ok {
			start, end = a.Start, a.End
		} else if e.session != nil {
			if len(e.player.placements) > 0 {
				lo, hi := e.mixBounds()
				if out := e.player.OutputPosition(); out < lo || out >= hi {
					e.player.SeekOutput(lo)
				}
				e.mixEnd = hi
				e.player.PlayUntilOutput(hi)
				return
			}
			start, end = e.programme()
		} else {
			e.player.Play()
			return
		}
		if pos := e.player.Position(); pos < start || pos >= end {
			e.player.Seek(start)
		}
		e.previewEnd = end
		e.player.PlayUntil(end)
	}
}

func clock(sample int) string {
	t := sample * 10 / playbackRate
	return fmt.Sprintf("%02d:%02d.%d", t/600, t/10%60, t%10)
}

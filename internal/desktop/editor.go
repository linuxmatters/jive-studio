package desktop

import (
	"errors"
	"fmt"
	"strings"

	"github.com/linuxmatters/jive-studio/internal/locale"
	"github.com/linuxmatters/jive-studio/internal/review"
	"github.com/nicksnyder/go-i18n/v2/i18n"
)

// Markers refer to source samples, never to the changing output clock.
type marker struct {
	edit
	row     int
	kind    string
	applied bool
}

type editor struct {
	document
	markers            []marker
	from, to           int
	window             span // Exact source samples for a waveform drag, independent of word boundaries.
	session            *review.Session
	pauseSession       *review.Session
	pauseCuts          []review.PauseCut
	suggestions        []marker
	ignored            []marker
	editUndo, editRedo []decisions
	saveCountdown      int
	presenters         []string
	selectedTrack      int
	cueDrag            bool
	syncUnlocked       bool // Until the next edit. See syncLocked.
	wordEnd            int  // End of the word clicked in the text, never a waveform position.
	notice             string
	musicIssue         string
	issueBreak         int // The marker that musicIssue names, or -1.
	mixEnd             int // Output frame, including music-only intervals.
	unplaced           int // Words retained in the transcript without a timed selection.
	reviewIndex        int // Current candidate, or -1 after a manual seek.
	turns              []turn
	live               [][]edit
	currentRow         int
	reveal             bool
	player             *playback
	sourceLengths      []int
	length             int
	resetText          bool
	typing             bool
	previewEnd         int
	previewing         *marker
	secondAttempt      span
	secondRow          int
	generation         int
}

// typedSpace reports whether one space was typed at the caret or over the selection.
func (e *editor) typedSpace(value string, caret int) bool {
	return caret > 0 && len(value) == len(e.text)-(e.to-e.from)+1 && value[caret-1] == ' ' &&
		strings.HasPrefix(e.text, value[:caret-1]) && strings.HasSuffix(e.text, value[caret:])
}

func (e *editor) correct(value string, a, b int) {
	if value == e.text {
		return
	}
	if a == b && e.saveCountdown <= 0 && e.typedSpace(value, a) {
		e.resetText = true // Space plays or pauses. See shortcuts.
		return
	}
	if a != b || !e.correctWord(value, a) {
		e.resetText = true
		e.notice = locale.Say(i18n.Message{
			ID:    "type-over-one-word-or-right-click-the",
			Other: "Type over one word or right-click the selection for Correct text",
		})
	}
}

// Playback needs every saved edit, including those hidden from review.
func (e *editor) savedEdits() []edit {
	s := e.session
	if s == nil || !s.Synced() {
		return nil
	}
	var edits []edit
	for _, c := range s.Cuts {
		edits = append(edits, edit{c.StartFrame + s.OriginFrame, c.EndFrame + s.OriginFrame, c.MuteTrack - 1})
	}
	return edits
}

func (e *editor) remix(position int) {
	edits := e.savedEdits()
	e.musicIssue, e.issueBreak = "", -1
	if s := e.session; s != nil && s.Synced() {
		if err := e.player.ApplySession(edits, s); err != nil {
			e.musicIssue = err.Error()
			if problem, ok := errors.AsType[*review.BreakError](err); ok {
				e.issueBreak = problem.Break
			}
		}
	} else {
		e.player.Apply(nil)
	}
	e.contributions(edits)
	e.markers, e.ignored = e.reviewMarkers(edits)
	e.player.Seek(position)
	e.followPlayback(e.player.Position())
	e.endPreview()
	e.generation++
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
		} else {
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

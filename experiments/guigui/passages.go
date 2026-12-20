package desktop

import (
	"cmp"
	"slices"

	"github.com/linuxmatters/jive-studio/internal/review"
)

// The transcript stays intact. Rebuild its visible suggestions and the
// playback clock from the same saved cuts and mutes after opening or realigning.
func (e *editor) attachSession(s *review.Session) {
	e.session = s
	e.suggestions = e.markers
	if len(s.Corrections) > 0 {
		e.document = newDocument(e.turns, s.Corrections...)
	}
	if len(s.Cuts) > 0 || !s.Music.IsZero() {
		e.applyPassages(0)
	}
}

func (e *editor) applyPassages(pos int) {
	e.player.Pause()
	e.endPreview()
	e.reviewIndex = -1
	e.markers = nil
	if e.session.Synced() {
		for _, c := range e.session.Cuts {
			start := c.StartFrame + e.session.OriginFrame
			end := c.EndFrame + e.session.OriginFrame
			a := edit{Start: start, End: end, Speaker: c.MuteTrack - 1}
			row, title := e.rowAt(start), "Cut"
			if a.Speaker >= 0 {
				title = "Mute"
				if i := markerRow(e.turns, title, a); i >= 0 {
					row = i
				}
			}
			e.markers = append(e.markers, marker{a, row, title, true})
		}
	}
	e.remix(pos)
	for _, m := range e.suggestions {
		if e.duration(m.edit) == 0 || m.title == "Overlap" && !e.canMute(m.edit) {
			continue
		}
		if m.title == "Restart" {
			if _, end := e.secondOccurrence(m); end == 0 {
				continue // There is no longer a pair to compare.
			}
		}
		e.markers = append(e.markers, m)
	}
	slices.SortStableFunc(e.markers, func(a, b marker) int { return cmp.Compare(a.Start, b.Start) })
	e.selectTime(e.player.Position(), e.player.Position(), e.selectedTrack)
}

// Show an action only for the highlighted suggestion. Both restart
// attempts use the same marker, but never the time between them.
func (e *editor) markerAction(i int) (action, risk string) {
	if e.session == nil || !e.session.Synced() {
		return "", ""
	}
	m := e.displayedMarker(i)
	if m.applied {
		return "Restore", ""
	}
	if i != e.reviewIndex || m.Speaker < 0 {
		return "", ""
	}
	switch m.title {
	case "Overlap":
		return "Mute " + e.presenters[m.Speaker], ""
	case "Restart":
		action = "Cut first"
		if e.secondAttempt.end > 0 {
			action = "Cut second"
		}
	case "Hesitation", "Repetition":
		action = "Cut"
	default:
		return "", ""
	}
	return action, e.cutRisk(m.edit, true)
}

func (e *editor) actOnMarker(i int, confirmed bool) {
	action, risk := e.markerAction(i)
	if action == "" {
		return
	}
	if risk != "" && !confirmed {
		e.notice = "Other speech overlaps. Use Cut all voices to confirm."
		return
	}
	m := e.displayedMarker(i)
	if !m.applied && m.title != "Overlap" {
		m.Speaker = -1
	}
	e.changePassage(m.edit, m.applied)
}

// History stores source-relative decisions, not the row order or clock
// that happened to be in use before a sync adjustment.
type decisions struct {
	cuts        []review.Cut
	corrections []review.Correction
	music       review.Music
}

func (e *editor) decisions() decisions {
	return decisions{e.session.Cuts, e.session.Corrections, e.session.Music}
}

// Write first. A failed save must not change playback or consume an undo.
func (e *editor) saveDecisions(d decisions, pos int) bool {
	next := *e.session
	next.Cuts, next.Corrections = d.cuts, d.corrections
	next.Music = d.music
	if err := next.CheckBounds(e.length); err != nil {
		e.notice = err.Error()
		return false
	}
	if err := next.Save(); err != nil {
		e.notice = err.Error()
		return false
	}
	old := e.session.Music
	audioChanged := !slices.Equal(e.session.Cuts, d.cuts) || old.Channels != d.music.Channels ||
		old.Intro != d.music.Intro || old.Sting != d.music.Sting || old.Outro != d.music.Outro ||
		!slices.Equal(old.Breaks, d.music.Breaks)
	e.session, e.saveCountdown, e.typing = &next, 0, false
	if audioChanged {
		out := e.player.OutputPosition()
		keepPosition := old.Channels != d.music.Channels && e.player.MusicOnly(out)
		e.applyPassages(pos)
		// A source position alone cannot identify a point in a lead-in.
		if keepPosition {
			e.seekMix(out)
		}
	} else {
		e.document = newDocument(e.turns, d.corrections...)
		e.selectTime(pos, pos, e.selectedTrack)
	}
	return true
}

func (e *editor) changePassage(a edit, restore bool) {
	s := e.session
	if !s.Synced() {
		e.notice = "Set sync on each microphone before editing audio"
		return
	}
	origin := s.OriginFrame
	c := review.Cut{StartFrame: a.Start - origin, EndFrame: a.End - origin, MuteTrack: a.Speaker + 1}
	cuts := slices.Clone(s.Cuts)
	if restore {
		cuts = slices.DeleteFunc(cuts, func(v review.Cut) bool { return v == c })
	} else {
		cuts = append(cuts, c)
	}
	prior := e.decisions()
	if !e.saveDecisions(decisions{cuts, s.Corrections, s.Music}, a.Start) {
		return
	}
	e.editUndo = append(e.editUndo, prior)
	e.editRedo = nil
	if !restore {
		for i, m := range e.markers {
			if m.applied && m.edit == a {
				e.seekMarker(i)
				break
			}
		}
	}
}

func (e *editor) canRestore(stack []decisions) bool {
	return len(stack) > 0 && (e.session.Synced() || slices.Equal(e.session.Cuts, stack[len(stack)-1].cuts))
}

func (e *editor) passageHistory(redo bool) {
	src, dst := &e.editUndo, &e.editRedo
	if redo {
		src, dst = dst, src
	}
	if !e.canRestore(*src) {
		return
	}
	prior := e.decisions()
	n := len(*src) - 1
	if e.saveDecisions((*src)[n], e.player.Position()) {
		*dst = append(*dst, prior)
		*src = (*src)[:n]
	}
}

package desktop

import (
	"fmt"
	"slices"

	"github.com/linuxmatters/jive-studio/internal/review"
)

// Magic Edit applies the suggestions that remove no other presenter's words.
// Each edit keeps its own Restore, and one Undo reverses them all.
func (e *editor) autoEdit() {
	s := e.session
	origin := s.OriginFrame
	lo, hi := e.programme()
	cuts := slices.Clone(s.Cuts)
	for _, m := range e.markers {
		switch m.title {
		case "Hesitation", "Repetition", "Pause":
		default:
			continue // Overlaps and restarts need a choice.
		}
		action, risk, a := e.markerAction(m)
		if action == "" || risk != "" || a.Start < lo || a.End > hi {
			continue
		}
		c := review.Cut{StartFrame: a.Start - origin, EndFrame: a.End - origin}
		if slices.ContainsFunc(cuts, func(v review.Cut) bool {
			return (v.MuteTrack == 0 || v.MuteTrack == m.Speaker+1) && v.StartFrame < c.EndFrame && v.EndFrame > c.StartFrame
		}) {
			continue
		}
		// The length of a shortened pause can change, but it stays in its marker.
		if slices.ContainsFunc(s.Kept, func(v review.Cut) bool {
			return v.StartFrame >= m.Start-origin && v.EndFrame <= m.End-origin
		}) {
			continue
		}
		cuts = append(cuts, c)
	}
	n := len(cuts) - len(s.Cuts)
	if n == 0 {
		e.notice = "Nothing left to edit automatically"
		return
	}
	prior := e.decisions()
	next := prior
	next.cuts = cuts
	if !e.saveInPlace(next) {
		return
	}
	e.editUndo, e.editRedo = append(e.editUndo, prior), nil
	e.notice = fmt.Sprintf("Applied %d edits. Restore any that sound wrong", n)
	if n == 1 {
		e.notice = "Applied 1 edit. Restore it if it sounds wrong"
	}
}

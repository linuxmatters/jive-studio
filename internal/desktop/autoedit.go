package desktop

import (
	"slices"

	"github.com/linuxmatters/jive-studio/internal/locale"
	"github.com/linuxmatters/jive-studio/internal/review"
	"github.com/nicksnyder/go-i18n/v2/i18n"
)

// Magic Edit applies the suggestions that remove no other presenter's words.
// Each edit keeps its own Restore, and one Undo reverses them all.
func (e *editor) autoEdit() {
	s := e.session
	origin := s.OriginFrame
	lo, hi := e.programme()
	cuts := slices.Clone(s.Cuts)
	batch := *s
	for _, m := range e.markers {
		switch m.kind {
		case review.HesitationMarker, review.RepetitionMarker, review.PauseMarker:
		default:
			continue // Overlaps and restarts need a choice.
		}
		action, risk, a := e.markerAction(m)
		if action == noAction || risk != "" || a.Start < lo || a.End > hi || e.corrected(m) {
			continue
		}
		if action == cutAction {
			a = m.edit
		}
		if slices.ContainsFunc(cuts, func(v review.Cut) bool {
			return (v.MuteTrack == 0 || v.MuteTrack == m.Speaker+1) && v.StartFrame+origin < a.End && v.EndFrame+origin > a.Start
		}) {
			continue
		}
		// Compare the middle. The length of a shortened pause can change, and a
		// small sync adjustment can move the marker.
		if slices.ContainsFunc(s.Kept, func(v review.Cut) bool {
			a := edit{v.StartFrame + origin, v.EndFrame + origin, -1}
			return m.covers(word{Start: a.Start, End: a.End}) || e.cutsMarker(a, m)
		}) {
			continue
		}
		if action == cutAction {
			batch.Cuts = cuts // An earlier cut can hold a pause beside this one.
			a = wordCut(&batch, a)
		}
		cuts = append(cuts, review.Cut{StartFrame: a.Start - origin, EndFrame: a.End - origin})
	}
	n := len(cuts) - len(s.Cuts)
	if n == 0 {
		e.notice = locale.Say(i18n.Message{
			ID:    "nothing-left-to-edit-automatically",
			Other: "Nothing left to edit automatically",
		})
		return
	}
	prior := e.decisions()
	next := prior
	next.cuts = cuts
	if !e.saveInPlace(next) {
		return
	}
	e.editUndo, e.editRedo = append(e.editUndo, prior), nil
	e.notice = locale.Say(i18n.Message{
		ID:          "edits-applied",
		Description: "Edits that Studio made by itself.",
		One:         "Applied {{.Count}} edit. Restore it if it sounds wrong",
		Other:       "Applied {{.Count}} edits. Restore any that sound wrong",
	}, locale.With{"Count": n})
}

// Suggestions come from the words as recognised. After a correction, the
// words may no longer be a filler or a repetition.
func (e *editor) corrected(m marker) bool {
	repeat, ok := e.secondOccurrence(m)
	return slices.ContainsFunc(e.session.Corrections, func(c review.Correction) bool {
		return c.Track == m.Speaker && slices.ContainsFunc(e.turns, func(t turn) bool {
			return t.Speaker == c.Track && slices.ContainsFunc(t.Words, func(w word) bool {
				return w.Source >= c.Word && w.Source < c.End() && (m.covers(w) || ok && repeat.covers(w))
			})
		})
	})
}

package main

import (
	"cmp"
	"slices"

	"github.com/linuxmatters/jive-studio/internal/review"
)

// The transcript stays intact. Rebuild its visible suggestions and the
// playback clock from the same saved cuts after opening or realigning.
func (e *editor) attachSession(s *review.Session) {
	e.session = s
	e.suggestions = e.markers
	if len(s.Cuts) > 0 {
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
			start := reviewSample(c.StartMS + e.session.OriginMS)
			end := reviewSample(c.EndMS + e.session.OriginMS)
			e.markers = append(e.markers, marker{edit{start, end, -1}, e.rowAt(start), "Cut", true})
		}
	}
	e.remix(pos)
	for _, m := range e.suggestions {
		if e.duration(m.edit) > 0 {
			e.markers = append(e.markers, m)
		}
	}
	slices.SortStableFunc(e.markers, func(a, b marker) int { return cmp.Compare(a.Start, b.Start) })
	e.selectTime(e.player.Position(), e.player.Position(), e.selectedTrack)
}

// Write first. A failed save must not change playback or consume an undo.
func (e *editor) savePassages(cuts []review.Cut, pos int) bool {
	next := *e.session
	next.Cuts = cuts
	if err := next.CheckBounds(); err != nil {
		e.notice = err.Error()
		return false
	}
	if err := next.Save(); err != nil {
		e.notice = err.Error()
		return false
	}
	e.session = &next
	e.applyPassages(pos)
	return true
}

func (e *editor) changePassage(a edit, restore bool) {
	s := e.session
	if !s.Synced() {
		e.notice = "Set sync on each microphone before cutting"
		return
	}
	c := review.Cut{StartMS: sampleMS(a.Start) - s.OriginMS, EndMS: min(sampleMS(a.End), s.DurationMS()) - s.OriginMS}
	cuts := slices.Clone(s.Cuts)
	if restore {
		cuts = slices.DeleteFunc(cuts, func(v review.Cut) bool { return v == c })
	} else {
		cuts = append(cuts, c)
	}
	if !e.savePassages(cuts, a.Start) {
		return
	}
	e.cutUndo = append(e.cutUndo, s.Cuts)
	e.cutRedo = nil
	if !restore {
		for i, m := range e.markers {
			if m.applied && sampleMS(m.Start) == c.StartMS+s.OriginMS && sampleMS(m.End) == c.EndMS+s.OriginMS {
				e.seekMarker(i)
				break
			}
		}
	}
}

func (e *editor) passageHistory(redo bool) {
	src, dst := &e.cutUndo, &e.cutRedo
	if redo {
		src, dst = dst, src
	}
	if len(*src) == 0 || !e.session.Synced() {
		return
	}
	prior := e.session.Cuts
	n := len(*src) - 1
	if e.savePassages((*src)[n], e.player.Position()) {
		*dst = append(*dst, prior)
		*src = (*src)[:n]
	}
}

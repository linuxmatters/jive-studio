package desktop

import (
	"github.com/linuxmatters/jive-studio/experiments/firstcut"
	"github.com/linuxmatters/jive-studio/internal/review"
)

func (e *editor) pauseCut(m marker) (edit, bool) {
	s := e.session
	if m.title != "Pause" || m.applied || s == nil || !s.Synced() || e.musicIssue != "" {
		return edit{}, false
	}
	lo, hi := e.programme()
	if m.Start <= lo || m.End >= hi {
		return edit{}, false
	}
	for _, c := range s.Cuts {
		if c.StartFrame+s.OriginFrame < m.End && c.EndFrame+s.OriginFrame > m.Start {
			return edit{}, false
		}
	}
	margin := review.Frame(150)
	if e.player.musicBetween(e.player.OutputTime(m.Start)-margin, e.player.OutputTime(m.End)+margin) {
		return edit{}, false
	}

	// Sync and programme changes replace the session. Compare the word gaps
	// once per session, without running the speech trials or applying a draft.
	if e.pauseSession != s {
		e.pauseSession, e.pauseCuts = s, nil
		gaps := *s
		gaps.Markers = nil
		for _, d := range firstcut.Compare(&gaps) {
			if d.Kind == "Pause" && d.Method == "context" && d.Action == firstcut.Apply {
				e.pauseCuts = append(e.pauseCuts, edit{d.Start, d.End, -1})
			}
		}
	}
	for _, a := range e.pauseCuts {
		if m.Start < a.Start && a.End < m.End {
			return a, true
		}
	}
	return edit{}, false
}

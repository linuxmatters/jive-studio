package desktop

import "github.com/linuxmatters/jive-studio/internal/review"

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

	// Sync and programme changes replace the session. Compare gaps once per session.
	if e.pauseSession != s {
		e.pauseSession, e.pauseCuts = s, s.PauseCuts()
	}
	for _, a := range e.pauseCuts {
		if m.Start < a.Start && a.End < m.End {
			return edit{a.Start, a.End, -1}, true
		}
	}
	return edit{}, false
}

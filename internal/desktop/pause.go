package desktop

import "github.com/linuxmatters/jive-studio/internal/review"

func (e *editor) pauseCut(m marker) (cut edit, faint, ok bool) {
	s := e.session
	if m.kind != review.PauseMarker || m.applied || s == nil || !s.Synced() || e.musicIssue != "" {
		return edit{}, false, false
	}
	lo, hi := e.programme()
	if m.Start <= lo || m.End >= hi {
		return edit{}, false, false
	}
	for _, c := range s.Cuts {
		if c.StartFrame+s.OriginFrame < m.End && c.EndFrame+s.OriginFrame > m.Start {
			return edit{}, false, false
		}
	}
	margin := review.Frame(150)
	if e.player.musicBetween(e.player.OutputTime(m.Start)-margin, e.player.OutputTime(m.End)+margin) {
		return edit{}, false, false
	}

	// Sync and programme changes replace the session. Compare gaps once per session.
	if e.pauseSession != s {
		e.pauseSession, e.pauseCuts = s, s.PauseCuts()
	}
	for _, a := range e.pauseCuts {
		if m.Start < a.Start && a.End < m.End {
			return edit{a.Start, a.End, -1}, a.Faint, true
		}
	}
	return edit{}, false, false
}

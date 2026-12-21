package desktop

import (
	"github.com/linuxmatters/jive-studio/internal/review"
)

func (r *studio) changeMusic(m review.Music) bool {
	r.stopMusicPreview()
	prior := r.decisions()
	next := prior
	next.music = m
	if !r.saveDecisions(next, r.player.Position()) {
		return false
	}
	r.editUndo = append(r.editUndo, prior)
	r.editRedo = nil
	return true
}

func (e *editor) seekMix(out int) {
	pos := e.player.SourceTime(out)
	e.selectTime(pos, pos, -1)
	e.player.SeekOutput(out)
}

func (e *editor) mixBounds() (int, int) {
	start, end := e.programme()
	lo, hi := e.player.OutputTime(start), e.player.OutputTime(end)
	for _, p := range e.player.placements {
		lo = min(lo, p.Output)
	}
	return lo, hi
}

func (r *studio) jumpMusic(index int) {
	start, end := r.programme()
	at := start
	switch {
	case index == -2:
		at = end
	case index >= 0 && index < len(r.session.Music.Breaks):
		at = r.session.OriginFrame + r.session.Music.Breaks[index].Anchor
	}
	at = max(0, min(at, r.length))
	r.selectTime(at, at, -1)
	if index < 0 {
		for _, p := range r.player.placements {
			if p.Break == index {
				r.player.SeekOutput(p.Output)
				break
			}
		}
	}
}

func (r *studio) previewMusic(index int) {
	lo, hi := r.mixBounds()
	for i, p := range r.player.placements {
		if p.Break != index {
			continue
		}
		// Audition the transition without moving the transcript or break target.
		r.musicPanel.returnTo, r.musicPanel.breakAt = r.player.OutputPosition(), r.markSample(false)
		r.player.SeekOutput(max(lo, p.Output-2*playbackRate))
		r.mixEnd = min(hi, p.Output+len(r.player.music[i][0])+2*playbackRate)
		r.player.PlayUntilOutput(r.mixEnd)
		return
	}
	r.notice = r.musicIssue
}

func (r *studio) stopMusicPreview() {
	if r.mode != arrangingMusic || r.mixEnd == 0 {
		return
	}
	r.player.Pause()
	r.player.SeekOutput(r.musicPanel.returnTo)
	r.mixEnd = 0
}

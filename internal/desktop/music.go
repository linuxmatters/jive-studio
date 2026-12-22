package desktop

import (
	"os"
	"slices"

	"github.com/linuxmatters/jive-studio/internal/review"
)

// The running export checked the clips assigned at the time of confirmation.
// Do not let a later drop, reuse or undo turn a replacement into an input.
func (r *studio) replacingClip(m review.Music) bool {
	if r.exporting == nil || len(r.exportPanel.job.replacing) == 0 {
		return false
	}
	for _, clip := range m.Clips() {
		if clip == nil || clip.File == "" {
			continue
		}
		source, _ := os.Stat(clip.File)
		for _, f := range r.exportPanel.job.replacing {
			if f.Protected != "" {
				continue
			}
			target, _ := os.Stat(f.Path)
			if f.Path == clip.File || source != nil && target != nil && os.SameFile(source, target) {
				r.notice = "Wait for the export to finish before using this file as music"
				return true
			}
		}
	}
	return false
}

func (r *studio) changeMusic(m review.Music) bool {
	if r.replacingClip(m) {
		return false
	}
	r.stopMusicPreview()
	prior := r.decisions()
	// Assigning a first sting also joins the ends for an old, empty
	// marker. Replacing a clip or changing a cue keeps the producer's choice.
	if len(m.Breaks) == len(prior.music.Breaks) {
		m.Breaks = slices.Clone(m.Breaks)
		for i, b := range m.Breaks {
			if !b.Advert && b.EffectiveClip(m) != nil && prior.music.Breaks[i].EffectiveClip(prior.music) == nil {
				m.Breaks[i].Join = true
			}
		}
	}
	next := prior
	next.music = m
	if !r.saveDecisions(next, r.player.Position()) {
		return false
	}
	r.editUndo = append(r.editUndo, prior)
	r.editRedo = nil
	r.notice = ""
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
	// A lead-in can put the cue in quiet. Keep the audio there, but
	// place the caret on the incoming turn rather than opening the preamble.
	if index != -2 && r.turns[r.currentRow].end() <= at && r.currentRow+1 < len(r.turns) {
		r.currentRow++
		r.from, r.to = r.rowStart(r.currentRow), r.rowStart(r.currentRow)
	}
	r.page.view.centre = true
	if index < 0 {
		for _, p := range r.player.placements {
			if p.Break == index {
				r.player.SeekOutput(p.Output)
				break
			}
		}
	}
}

// The lanes and Preview share a single interval on the output clock.
func (r *studio) musicWindow(index int) (from, to, clipAt int) {
	lo, hi := r.mixBounds()
	from, to = hi, lo
	for i, p := range r.player.placements {
		// A shared transition must not cut the advert short or stop
		// before the sting brings in the incoming voice.
		if p.Break != index && (index < 0 || p.Break < 0 ||
			r.session.Music.Breaks[p.Break].Anchor != r.session.Music.Breaks[index].Anchor) {
			continue
		}
		from = min(from, p.Output, r.player.OutputTime(p.Outgoing))
		to = max(to, p.Output+len(r.player.music[i][0]), r.player.SpeechEnd(p.Incoming))
		if p.Break == index {
			clipAt = p.Output
		}
	}
	if from >= to {
		return 0, 0, 0
	}
	return max(lo, from-2*playbackRate), min(hi, to+2*playbackRate), clipAt
}

func (r *studio) previewMusic(index int) {
	from, to, _ := r.musicWindow(index)
	if from >= to {
		r.notice = r.musicIssue
		return
	}
	// Audition the transition without moving the transcript or marker target.
	r.musicPanel.returnTo, r.musicPanel.breakAt = r.player.OutputPosition(), r.markSample()
	r.player.SeekOutput(from)
	r.mixEnd = to
	r.player.PlayUntilOutput(r.mixEnd)
}

func (r *studio) stopMusicPreview() {
	if r.mode != arrangingMusic || r.mixEnd == 0 {
		return
	}
	r.player.Pause()
	r.player.SeekOutput(r.musicPanel.returnTo)
	r.mixEnd = 0
}

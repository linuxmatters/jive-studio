//go:build cutsafety

package desktop

import "github.com/linuxmatters/jive-studio/internal/review"

// Compare sound only after the real overlap check allows a transcript cut.
// A block belongs to its own recording, not the padded playback clock.
func (e *editor) extraRisk(a edit, relative bool) string {
	if a.Speaker < 0 || e.window.end > e.window.start || e.session == nil || !e.session.Synced() {
		return ""
	}
	selected := e.session.Tracks[a.Speaker]
	for _, p := range e.player.parts {
		for _, mic := range p.Speakers {
			if mic == a.Speaker {
				continue
			}
			track := e.session.Tracks[mic]
			from := max(p.Start, a.Start) - track.PaddingFrames
			to := min(p.End, a.End) - track.PaddingFrames
			run := 0
			for i := max(0, from*100/playbackRate); i < len(track.Sound.Levels); i++ {
				if review.Frame(int64(i)*10) < from {
					continue
				}
				if review.Frame(int64(i+1)*10) > to || int64(i+1)*10 > track.Sound.DurationMS {
					break
				}
				level := track.Sound.Levels[i]
				mid := review.Frame(int64(i)*10+5) + track.PaddingFrames - selected.PaddingFrames
				j := mid * 100 / playbackRate
				if level < -38 || (relative && mid >= 0 && j < len(selected.Sound.Levels) && level < selected.Sound.Levels[j]-6) {
					run = 0
					continue
				}
				run++
				if run == 6 {
					return track.Name
				}
			}
		}
	}
	return ""
}

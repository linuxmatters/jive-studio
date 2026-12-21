package desktop

import (
	"fmt"
	"slices"
	"strings"

	"github.com/guigui-gui/guigui"
	bw "github.com/guigui-gui/guigui/basicwidget"
)

func exactClock(ms int64) string {
	return fmt.Sprintf("%02d:%02d.%03d", ms/60000, ms/1000%60, ms%1000)
}

func (r *studio) sessionTools(a *guigui.ChildAdder) {
	s := r.session
	begin, finish := r.mixBounds()
	inProgramme := s.Synced() && r.out >= begin && r.out <= finish
	elapsed := "Source " + clock(r.now)
	detail := "Source " + exactClock(sampleMS(r.now))
	var styles bw.TextStyles
	if inProgramme {
		current := clock(r.out - begin)
		elapsed = current + "  /  " + clock(finish-begin)
		styles.SetColorInRange(len(current), len(elapsed), subtle)
		detail += "\nMix " + exactClock(sampleMS(r.out-begin)) + "  /  " + exactClock(sampleMS(finish-begin))
	}
	label(&r.elapsed, elapsed, ink, 1, true)
	r.elapsed.SetOverrideStyles(&styles, false)
	a.AddWidget(&r.elapsedTip)
	r.elapsedTip.SetText(detail)

	hint, colour := "", subtle
	blockedTimecode := !s.Synced() && r.points.popup.IsOpen() && r.points.target.kind == turnTimecode
	switch {
	case r.cueDrag:
		at := r.now - s.Tracks[r.selectedTrack].PaddingFrames
		hint = "Release to move sync on " + names[r.selectedTrack] + " to " + exactClock(sampleMS(at))
	case !s.Synced():
		var missing []string
		untimed := false
		for i, cue := range s.CueFrames {
			if cue != nil {
				continue
			}
			name := names[i]
			if !slices.ContainsFunc(r.turns, func(t turn) bool { return t.Speaker == i }) {
				name += " (no timed words)"
				untimed = true
			}
			missing = append(missing, name)
		}
		hint, colour = "Sync needed: "+strings.Join(missing, ", "), amber
		if untimed || blockedTimecode {
			hint += "   ·   Timecode commands need sync"
		} else {
			hint += "   ·   Right-click the same spoken cue on each microphone"
		}
	case r.from != r.to || r.window.start < r.window.end:
		if selection, _, canCut, _ := r.selectedAudio(); canCut {
			hint = fmt.Sprintf("%.2f s selected", float64(r.duration(selection))/playbackRate)
			if risk := r.atRisk(selection); risk != "" {
				hint += "   ·   Cut also removes speech from " + risk
				colour = amber
			}
		} else {
			hint = "Already cut   ·   Use Restore beside the cut"
		}
	case !inProgramme:
		hint = "Outside programme"
	}
	if r.unplaced > 0 {
		if hint != "" {
			hint += "   ·   "
		}
		hint += fmt.Sprintf("Untimed words: %d", r.unplaced)
	}
	switch {
	case r.notice != "" && !blockedTimecode:
		hint, colour = r.notice, amber
	case r.musicIssue != "":
		hint, colour = r.musicIssue, amber
	case s.Synced() && r.from == r.to && !r.cueDrag:
		if issue := r.correctionIssue(); issue != "" {
			hint, colour = issue, amber
		}
	}
	if r.notice != "" || r.musicIssue != "" || !s.Synced() {
		a.AddWidget(&r.messageTip)
		r.messageTip.SetText(hint)
	}
	label(&r.hint, hint, colour, 1, false)
	r.hint.SetHorizontalAlign(bw.HorizontalAlignStart)
	r.hint.SetEllipsisString("…")
}

func (r *studio) jumpToCue(track int) {
	at := r.cueSample(track)
	if at < 0 {
		at = r.player.Position()
	}
	r.selectTime(at, at, track)
	for i, m := range r.markers {
		if m.title == "Sync" {
			r.reviewIndex = i
			break
		}
	}
}

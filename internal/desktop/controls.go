package desktop

import (
	"fmt"
	"image"
	"slices"
	"strings"

	"github.com/guigui-gui/guigui"
	bw "github.com/guigui-gui/guigui/basicwidget"
)

type navigator struct {
	steps [2]bw.Text
	tips  [2]bw.TooltipArea
	count bw.Text
}

func (n *navigator) add(a *guigui.ChildAdder, prev, next, total int, hints [2]string, jump func(int)) {
	a.AddWidget(&n.count)
	n.count.SetHorizontalAlign(bw.HorizontalAlignCenter)
	for i, index := range [2]int{prev, next} {
		t, tip := &n.steps[i], &n.tips[i]
		a.AddWidget(t)
		a.AddWidget(tip)
		arrow := [2]string{" ↑ ", " ↓ "}[i]
		clr := theme.line
		t.SetHotspotRanges(nil)
		if index >= 0 && index < total {
			clr = theme.ink
			t.SetHotspotRanges([]bw.TextRange{{EndInBytes: len(arrow)}})
			t.OnHotspotDown(func(*guigui.Context, bw.TextRange) { jump(index) })
		}
		label(t, arrow, clr, 1.15, true)
		t.SetHorizontalAlign(bw.HorizontalAlignCenter)
		tip.SetText(hints[i])
	}
}

func (n *navigator) placeStep(l *guigui.ChildLayouter, i int, box image.Rectangle) {
	l.LayoutWidget(&n.steps[i], box)
	l.LayoutWidget(&n.tips[i], box)
}

func (n *navigator) setCount(name string, current, total int) {
	var count string
	if current >= 0 && current < total {
		count = fmt.Sprintf("%s %d/%d", name, current+1, total)
		if len(count) > 14 {
			count = fmt.Sprintf("%d/%d", current+1, total)
		}
	} else {
		count = fmt.Sprintf("%d %s", total, strings.ToLower(name))
		if total != 1 {
			count += "s"
		}
	}
	label(&n.count, count, theme.subtle, 0.93, false)
}

func (r *studio) segmentTools(a *guigui.ChildAdder) {
	var segments []int
	current := -1
	if s := r.session; s != nil && s.Synced() {
		// Go to uses -1 for the opening and project indices for later segments.
		segments = append(segments, -1)
		if start, _ := r.programme(); r.now >= start {
			current = 0
		}
		for _, i := range s.Music.BreakOrder() {
			b := s.Music.Breaks[i]
			if b.Advert {
				continue
			}
			if r.now >= s.OriginFrame+b.Anchor {
				current = len(segments)
			}
			segments = append(segments, i)
		}
	}
	r.segmentNav.add(a, current-1, current+1, len(segments), [2]string{"Previous segment", "Next segment"}, func(index int) {
		r.jumpMusic(segments[index])
	})
	r.segmentNav.setCount("Segment", current, len(segments))
}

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
		styles.SetColorInRange(len(current), len(elapsed), theme.subtle)
		detail += "\nMix " + exactClock(sampleMS(r.out-begin)) + "  /  " + exactClock(sampleMS(finish-begin))
	}
	label(&r.elapsed, elapsed, theme.ink, 1, true)
	r.elapsed.SetOverrideStyles(&styles, false)
	a.AddWidget(&r.elapsedTip)
	r.elapsedTip.SetText(detail)

	hint, colour := "", theme.subtle
	blockedTimecode := !s.Synced() && r.points.popup.IsOpen() && r.points.target.kind == turnTimecode
	switch {
	case r.cueDrag:
		at := r.now - s.Tracks[r.selectedTrack].PaddingFrames
		hint = "Release to move sync on " + r.presenters[r.selectedTrack] + " to " + exactClock(sampleMS(at))
	case !s.Synced():
		var missing []string
		untimed := false
		for i, cue := range s.CueFrames {
			if cue != nil {
				continue
			}
			name := r.presenters[i]
			if !slices.ContainsFunc(r.turns, func(t turn) bool { return t.Speaker == i }) {
				name += " (no timed words)"
				untimed = true
			}
			missing = append(missing, name)
		}
		hint, colour = "Sync needed: "+strings.Join(missing, ", "), theme.warning.text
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
				colour = theme.warning.text
			}
		} else {
			hint = "Already cut   ·   Use Restore beside the cut"
		}
	case r.syncUnlocked && r.syncLockable():
		hint, colour = "Sync unlocked   ·   Moving it moves every edit to other words", theme.warning.text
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
		hint, colour = r.notice, theme.warning.text
	case r.musicIssue != "":
		hint, colour = r.musicIssue, theme.warning.text
	case s.Synced() && r.from == r.to && !r.cueDrag:
		if issue := r.correctionIssue(); issue != "" {
			hint, colour = issue, theme.warning.text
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

func (e *editor) jumpToCue(track int) {
	at := e.cueSample(track)
	if at < 0 {
		at = e.player.Position()
	}
	e.selectTime(at, at, track)
	for i, m := range e.markers {
		if m.title == "Sync" {
			e.reviewIndex = i
			break
		}
	}
}

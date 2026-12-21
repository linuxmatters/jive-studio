package desktop

import (
	"fmt"
	"image"
	"image/color"

	"github.com/guigui-gui/guigui"
	bw "github.com/guigui-gui/guigui/basicwidget"
	"github.com/hajimehoshi/ebiten/v2"
	"github.com/hajimehoshi/ebiten/v2/inpututil"
)

func exactClock(ms int64) string {
	return fmt.Sprintf("%02d:%02d.%03d", ms/60000, ms/1000%60, ms%1000)
}

// Keep the action, the saved position and its clear button together.
// Clicking the time only seeks, so checking a point cannot move it.
type pointTool struct {
	set, clear tool
	stamp      bw.Text
	present    bool
}

func (p *pointTool) add(c *guigui.Context, a *guigui.ChildAdder, name, key, hint string, value *int, fallback string, tint color.RGBA, enabled bool, save func(bool), jump func()) {
	action := "Set " + name
	colour := subtle
	a.AddWidget(&p.stamp)
	p.stamp.SetHorizontalAlign(bw.HorizontalAlignCenter)
	p.stamp.SetHotspotRanges(nil)
	p.present = value != nil
	if p.present {
		action = "Move " + name
		fallback = exactClock(sampleMS(*value))
		if enabled {
			colour = tint
			p.stamp.SetHotspotRanges([]bw.TextRange{{EndInBytes: len(fallback)}})
			p.stamp.OnHotspotDown(func(*guigui.Context, bw.TextRange) { jump() })
		}
		p.clear.add(c, a, "", "×", "Clear "+name+"  Shift+"+key, true, func() { save(true) })
	}
	label(&p.stamp, fallback, colour, 1, value != nil)
	p.set.add(c, a, "", action, hint+"  "+key, enabled, func() { save(false) })
	p.set.button.SetTintColor(tint)
}

func (r *studio) setupPoints(c *guigui.Context, a *guigui.ChildAdder, key string) {
	s := r.session
	track := r.selectedTrack
	name, tint := "Select mic", subtle
	var cue *int
	if track >= 0 {
		name, tint, cue = "Mic: "+names[track], voices[track], s.CueFrames[track]
		if r.cueDrag {
			cue = new(r.now - s.Tracks[track].PaddingFrames)
		}
	}
	a.AddWidget(&r.track)
	label(&r.track, name, tint, 1.05, true)
	r.track.SetEllipsisString("…")
	lo, hi := r.programme()
	synced := s.Synced()
	r.syncPoint.add(c, a, "sync", key+"S", "Mark the same sound on each mic. Sync shows the source time.",
		cue, "Not set", syncColour, track >= 0,
		func(clear bool) { r.setCue(track, clear) }, func() { r.jumpToCue(track) })
	r.start.add(c, a, "Start", key+"I", "Keep audio from the first selected word or waveform point",
		s.StartFrame, exactClock(0), startColour, synced,
		func(clear bool) { r.setBoundary(true, clear) }, func() { r.jumpBoundary(lo) })
	r.end.add(c, a, "End", key+"O", "Keep audio through the last selected word or waveform point",
		s.EndFrame, exactClock(sampleMS(r.length)), endColour, synced,
		func(clear bool) { r.setBoundary(false, clear) }, func() { r.jumpBoundary(hi) })
}

func (r *studio) sessionTools(c *guigui.Context, a *guigui.ChildAdder, key string) {
	if r.mode == settingPoints {
		r.setupPoints(c, a, key)
	}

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
	switch {
	case r.cueDrag:
		hint = "Release to move sync on " + names[r.selectedTrack]
	case !s.Synced():
		n := 0
		for _, v := range s.CueFrames {
			if v != nil {
				n++
			}
		}
		hint = fmt.Sprintf("Sync %d/%d   ·   Mark the same sound on each mic", n, len(s.CueFrames))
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
	case r.notice != "":
		hint, colour = r.notice, amber
	case r.musicIssue != "":
		hint, colour = r.musicIssue, amber
	case s.Synced() && r.from == r.to && !r.cueDrag:
		if issue := r.correctionIssue(); issue != "" {
			hint, colour = issue, amber
		}
	}
	if r.notice != "" || r.musicIssue != "" {
		a.AddWidget(&r.messageTip)
		r.messageTip.SetText(hint)
	}
	label(&r.hint, hint, colour, 1, false)
	r.hint.SetHorizontalAlign(bw.HorizontalAlignStart)
	r.hint.SetEllipsisString("…")
}

func (r *studio) jumpBoundary(at int) {
	r.selectTime(at, at, -1)
	r.centreRow(r.currentRow)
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

func (r *studio) placeSessionTools(l *guigui.ChildLayouter, origin image.Point, width, u, size int) {
	box := func(x, w int) image.Rectangle {
		return image.Rect(x, 0, x+w, size).Add(origin)
	}
	l.LayoutWidget(&r.track, box(0, 15*u/4))
	group := 8*u + size
	gap := (width - 4*u - 3*group) / 2
	for i, p := range []*pointTool{&r.syncPoint, &r.start, &r.end} {
		x := 4*u + i*(group+gap)
		p.set.place(l, box(x, 4*u))
		l.LayoutWidget(&p.stamp, box(x+4*u, 4*u))
		if p.present {
			p.clear.place(l, box(x+8*u, size))
		}
	}
}

func (r *studio) pointShortcuts() {
	clear := ebiten.IsKeyPressed(ebiten.KeyShift)
	switch {
	case inpututil.IsKeyJustPressed(ebiten.KeyS):
		if i := r.selectedTrack; i >= 0 && (!clear || r.session.CueFrames[i] != nil) {
			r.setCue(i, clear)
		}
	case inpututil.IsKeyJustPressed(ebiten.KeyI):
		if !clear && r.session.Synced() || clear && r.session.StartFrame != nil {
			r.setBoundary(true, clear)
		}
	case inpututil.IsKeyJustPressed(ebiten.KeyO):
		if !clear && r.session.Synced() || clear && r.session.EndFrame != nil {
			r.setBoundary(false, clear)
		}
	}
}

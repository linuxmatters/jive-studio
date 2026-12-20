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

func (r *studio) sessionTools(c *guigui.Context, a *guigui.ChildAdder, key string) {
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

	label(&r.episode, s.Title, ink, 1, true)
	r.episode.SetEllipsisString("…")
	hint := "Drag to select."
	switch {
	case r.cueDrag:
		hint = "Release to move sync on " + names[track]
	case !synced:
		n := 0
		for _, v := range s.CueFrames {
			if v != nil {
				n++
			}
		}
		hint = fmt.Sprintf("Sync %d/%d   ·   Mark a shared sound", n, len(s.CueFrames))
	case r.from != r.to || r.window.start < r.window.end:
		selection, _, canCut, _ := r.selectedAudio()
		switch {
		case !canCut:
			hint = "Use Restore beside the cut to bring it back"
		case r.atRisk(selection) != "":
			hint = "Cut also removes the highlighted speech"
		case r.window.start == r.window.end:
			hint = "Type to correct. Delete cuts all voices."
		default:
			hint = "Delete cuts time on all microphones"
		}
		if canCut {
			hint = fmt.Sprintf("%.2f s   ·   %s", float64(r.duration(selection))/playbackRate, hint)
		}
	case len(r.player.placements) > 0:
		begin, finish := r.mixBounds()
		if r.out < begin || r.out > finish {
			hint = "Outside programme"
		} else {
			hint = "Mix " + exactClock(sampleMS(r.out-begin)) + "  /  " + exactClock(sampleMS(finish-begin))
		}
	case r.hasSecondAttempt():
		hint = "First: Enter   ·   Second: Shift+Enter"
	case r.reviewIndex >= 0 && r.markers[r.reviewIndex].title == "Sync":
		hint = "Drag a blue handle to sync one mic   ·   Enter to preview"
	case r.reviewIndex >= 0 && r.markers[r.reviewIndex].applied:
		m := r.markers[r.reviewIndex]
		hint = fmt.Sprintf("%.2f s cut   ·   Enter to hear the join", float64(m.End-m.Start)/playbackRate)
		if m.Speaker >= 0 {
			hint = fmt.Sprintf("%s muted for %.2f s   ·   Enter to preview", names[m.Speaker], float64(m.End-m.Start)/playbackRate)
		}
	case sampleMS(r.now) < sampleMS(lo) || sampleMS(r.now) >= sampleMS(hi):
		hint = "Outside programme   ·   Drag to select"
	case !r.vertical:
		hint = clock(r.player.SourceTime(r.overview.start)) + " to " + clock(r.player.SourceTime(r.overview.end)) + "   ·   Scroll to seek"
	}
	colour := subtle
	if r.unplaced > 0 {
		hint = fmt.Sprintf("Untimed words: %d   ·   %s", r.unplaced, hint)
	}
	switch {
	case r.notice != "":
		hint, colour = r.notice, amber
	case r.musicIssue != "":
		hint, colour = r.musicIssue, amber
	case r.player.MusicOnly(r.out):
		colour = musicColour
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

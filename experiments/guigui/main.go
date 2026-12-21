package desktop

import (
	"context"
	"errors"
	"fmt"
	"image"
	"image/color"
	"path/filepath"
	"runtime"

	"github.com/guigui-gui/guigui"
	bw "github.com/guigui-gui/guigui/basicwidget"
	"github.com/hajimehoshi/ebiten/v2"
	"github.com/hajimehoshi/ebiten/v2/inpututil"
	"github.com/hajimehoshi/ebiten/v2/vector"
)

var (
	paper  = rgb(0x16191f)
	chrome = rgb(0x1d212a)
	line   = rgb(0x333946)
	ink    = rgb(0xf1f2f5)
	subtle = rgb(0xa0aaba)
	voices = []color.RGBA{rgb(0x6edcc7), rgb(0xf2b577), rgb(0xb8a0ff)}
)

func rgb(n uint32) color.RGBA {
	return color.RGBA{byte(n >> 16 & 255), byte(n >> 8 & 255), byte(n & 255), 255}
}

func label(t *bw.Text, value string, clr color.Color, scale float64, bold bool) {
	var style bw.TextStyle
	style.SetBold(bold)
	style.SetColor(clr)
	style.SetTabular(true)
	t.SetBaseStyle(&style)
	t.SetScale(scale)
	t.SetVerticalAlign(bw.VerticalAlignMiddle)
	t.SetValue(value)
}

type tool struct {
	button bw.Button
	tip    bw.TooltipArea
}

func (t *tool) add(c *guigui.Context, a *guigui.ChildAdder, glyph, text, tip string, enabled bool, act func()) {
	a.AddWidget(&t.button)
	a.AddWidget(&t.tip)
	if glyph != "" {
		t.button.SetIcon(icon(c, glyph))
	} else {
		t.button.SetIcon(nil)
	}
	t.button.SetText(text)
	t.button.OnDown(func(*guigui.Context) { act() })
	c.SetEnabled(&t.button, enabled)
	t.tip.SetText(tip)
}

func (t *tool) place(l *guigui.ChildLayouter, rect image.Rectangle) {
	l.LayoutWidget(&t.button, rect)
	l.LayoutWidget(&t.tip, rect)
}

type editorMode int

const (
	editing editorMode = iota
	settingPoints
	arrangingMusic
	exportingMix
)

type studio struct {
	guigui.DefaultWidget
	editor
	title, elapsed, episode, hint bw.Text
	messageTip, elapsedTip        bw.TooltipArea
	project                       projectMenu
	points                        pointMenu
	mode                          editorMode
	lastSize                      image.Point
	compact                       bool
	legend                        guigui.WidgetSlice[*bw.Text]
	track                         bw.Text
	syncPoint, start, end         pointTool
	done, export                  tool
	musicPanel                    musicPanel
	channels                      [2]tool
	out                           int
	exporting                     <-chan string
	undo, redo, play, cut, mute   tool
	beginning, previous, next     tool
	cueMark                       tool
	steps                         [2]bw.Text
	stepTips                      [2]bw.TooltipArea
	markerCount                   bw.Text
	view                          bw.SegmentedControl[int]
	vertical                      bool
	panel                         bw.Panel
	page                          transcript
	overview                      waveform
	now                           int
	playing                       bool
	dragging                      bool
	waveDrag                      bool
	anchor                        int
	cueGrip                       image.Point
}

func Run(paths []string) error {
	return run(paths, "", true)
}

// Demo keeps the original synthetic and read-only studies out of the application controls.
func Demo(path string) error {
	return run(nil, path, false)
}

func run(paths []string, path string, prepare bool) (err error) {
	root := &studio{}
	var window guigui.Widget = root
	title := "Jive Studio"
	switch {
	case prepare:
		for i, p := range paths {
			abs, err := filepath.Abs(p)
			if err != nil {
				return err
			}
			paths[i] = abs
		}
		ctx, cancel := context.WithCancel(context.Background())
		loader := newImport(ctx, paths)
		window = loader
		defer func() {
			cancel()
			loader.wait()
			if loader.child != nil {
				err = errors.Join(err, loader.child.flushCorrections())
			}
		}()
	case path != "":
		e, err := loadReview(path)
		if err != nil {
			return err
		}
		title += " | Episode 98 | Read-only"
		e.initPresenters()
		root.editor = e
		for i, m := range root.markers {
			if m.title == "Sync" {
				root.seekMarker(i)
				break
			}
		}
	default:
		title += " | The mint tin radio"
		turns, tracks, err := fixture()
		if err != nil {
			return err
		}
		root.editor = firstCut(turns, tracks)
	}
	ebiten.SetPreferredColorMode(ebiten.ColorModeDark)
	return guigui.Run(window, &guigui.RunOptions{
		Title:      title,
		WindowSize: image.Pt(1150, 760), WindowMinSize: image.Pt(940, 560), AppScale: 1.125,
	})
}

func (r *studio) Build(c *guigui.Context, a *guigui.ChildAdder) error {
	mod, jumpKey := "Ctrl+", "Alt+"
	if runtime.GOOS == "darwin" {
		mod, jumpKey = "Command+", "Command+Option+"
	}

	if r.session == nil || r.mode != editing {
		a.AddWidget(&r.title)
		title := "Jive Studio"
		switch r.mode {
		case settingPoints:
			title = "Sync, start and end"
		case arrangingMusic:
			title = "Running order"
		case exportingMix:
			title = "Export mix"
		}
		label(&r.title, title, ink, 1.12, true)
	}
	if r.session != nil {
		if r.mode != editing {
			r.done.add(c, a, "", "Done", "Return to the transcript  Esc", true, r.closePanel)
		}
		r.undo.add(c, a, "undo", "", "Undo  "+mod+"Z", r.canRestore(r.editUndo), func() { r.history(false) })
		r.redo.add(c, a, "redo", "", "Redo  "+mod+"Shift+Z", r.canRestore(r.editRedo), func() { r.history(true) })
	}
	a.AddWidget(&r.hint)
	r.hint.SetHorizontalAlign(bw.HorizontalAlignEnd)
	if r.mode == arrangingMusic {
		r.musicPanel.configure(r)
		a.AddWidget(&r.musicPanel)
		label(&r.hint, r.notice, amber, 1, false)
		if r.notice != "" {
			a.AddWidget(&r.messageTip)
			r.messageTip.SetText(r.notice)
		}
		return nil
	}
	a.AddWidget(&r.elapsed)
	a.AddWidget(&r.panel)
	if r.mode != exportingMix {
		a.AddWidget(&r.view)
	}
	glyph, action := "play", "Play"
	if r.playing {
		glyph, action = "pause", "Pause"
	}
	r.play.add(c, a, glyph, "", action+"  "+mod+"Enter", true, r.toggle)
	r.play.button.SetTintColor(voices[0])
	r.beginning.add(c, a, "beginning", "", "Beginning  "+jumpKey+"Home", true, func() { r.navigate(0) })
	r.previous.add(c, a, "previous", "", "Previous turn  "+jumpKey+"Left", true, func() { r.navigate(-1) })
	r.next.add(c, a, "next", "", "Next turn  "+jumpKey+"Right", true, func() { r.navigate(1) })

	r.view.SetItems([]bw.SegmentedControlItem[int]{{Text: "Transcript", Value: 0}, {Text: "Vertical", Value: 1}})
	mode := 0
	if r.vertical {
		mode = 1
	}
	r.view.SelectItemByIndex(mode)
	r.view.OnItemSelected(func(_ *guigui.Context, i int) {
		r.vertical = i == 1
		r.reveal = !r.page.folded(r.currentRow)
	})

	r.page.editor = &r.editor
	r.page.vertical = r.vertical
	r.page.inspect = r.mode != editing
	r.page.now = r.now
	r.page.out = r.out
	r.page.setup = r.showSetup
	r.page.selectBreak = func(i int) { r.musicPanel.selectBreak(i); r.jumpMusic(i) }
	r.panel.SetContent(&r.page)
	r.panel.SetContentConstraints(bw.PanelContentConstraintsFixedWidth)
	if !r.vertical {
		a.AddWidget(&r.overview)
		r.overview.editor = &r.editor
		r.overview.now = r.now
		r.overview.out = r.out
		if !r.waveDrag {
			r.overview.framePlayhead()
		}
		r.legend.SetLen(r.overview.lanes())
		for i, t := range r.legend.All() {
			a.AddWidget(t)
			if i == len(r.player.tracks) {
				t.SetHotspotRanges(nil)
				label(t, "Clips", musicColour, 1, true)
				continue
			}
			label(t, names[i], voices[i], 1, true)
			t.SetEllipsisString("…")
			if r.session != nil {
				t.SetHotspotRanges([]bw.TextRange{{EndInBytes: len(names[i])}})
				t.OnHotspotDown(func(*guigui.Context, bw.TextRange) { r.jumpToCue(i) })
			}
		}
	}

	s, row, canCut, canMute := r.selectedAudio()
	if r.session != nil {
		r.sessionTools(c, a, jumpKey)
		if r.mode == exportingMix {
			r.exportTools(c, a, mod)
			return nil
		}
		if r.mode == editing {
			r.manualTools(c, a, mod, s, canCut, canMute)
			r.reviewTools(c, a, jumpKey)
			r.project.build(c, a, r)
		}
		r.points.build(c, a, r)
		return nil
	}
	a.AddWidget(&r.episode)
	elapsed := clock(r.player.OutputTime(r.now)) + "  /  " + clock(r.player.OutputTime(r.length))
	if row >= 0 && canCut {
		elapsed += fmt.Sprintf("     %.2f s selected", float64(r.duration(s))/playbackRate)
	}
	label(&r.elapsed, elapsed, ink, 1, true)
	if r.readOnly {
		label(&r.episode, "Episode 98   ·   Read-only", ink, 1, true)
		hint := jumpKey + "Up / Down for markers.    Enter to preview."
		if !r.vertical {
			hint = "Waveform   " + clock(r.player.SourceTime(r.overview.start)) + " to " + clock(r.player.SourceTime(r.overview.end))
		}
		label(&r.hint, hint, subtle, 1, false)
		r.reviewTools(c, a, jumpKey)
		return nil
	}
	label(&r.episode, "The mint tin radio", ink, 1.04, true)
	r.undo.add(c, a, "undo", "", "Undo  "+mod+"Z", len(r.past) > 0, func() { r.history(false) })
	r.redo.add(c, a, "redo", "", "Redo  "+mod+"Shift+Z", len(r.future) > 0, func() { r.history(true) })

	r.manualTools(c, a, mod, s, canCut, canMute)
	risk := r.atRisk(s)
	hint := "Drag to select.    " + mod + "Enter to play or pause."
	hintColour := subtle
	if row >= 0 {
		hint = "Cut audio removes time from all tracks."
		if risk != "" {
			hintColour = rgb(0xffbe87)
			hint = "This cuts " + risk + "."
			if canMute {
				hint = "Mute " + names[s.Speaker] + " to keep " + risk + " audible."
			}
		}
		if !canCut {
			hint = "This passage is already cut. Restore it beside the transcript."
		}
	}
	label(&r.hint, hint, hintColour, 1, false)
	return nil
}

func (r *studio) manualTools(c *guigui.Context, a *guigui.ChildAdder, mod string, s edit, canCut, canMute bool) {
	if r.session != nil && !r.session.Synced() {
		canCut, canMute = false, false
	}
	cut, tip := "Cut audio", "Remove time from all tracks  "+mod+"K"
	var tint color.Color
	if risk := r.atRisk(s); canCut && risk != "" {
		cut, tip = "Cut all voices", "Confirm removing speech from "+risk
		tint = amber
	}
	r.cut.add(c, a, "cut", cut, tip, canCut, func() { r.cutAudio(true) })
	r.cut.button.SetTintColor(tint)
	name, tip := "Mute", "Silence one presenter without removing time"
	tint = nil
	if canMute {
		tip = "Mute " + names[s.Speaker] + " without removing time"
		if len([]rune(names[s.Speaker])) <= 7 {
			name += " " + names[s.Speaker]
		}
		tint = voices[s.Speaker]
	}
	r.mute.add(c, a, "mute", name, tip+"  "+mod+"L", canMute, r.muteAudio)
	r.mute.button.SetTintColor(tint)
	if r.compact && r.session != nil {
		r.cut.button.SetIcon(nil)
		r.mute.button.SetIcon(nil)
	}
}

func (r *studio) showSetup() { r.mode = settingPoints }

func (r *studio) history(redo bool) {
	r.stopMusicPreview()
	r.editor.history(redo)
}

func (r *studio) showMusic() {
	r.player.Pause()
	r.musicPanel.clip = nil // Recheck the file when the panel reopens.
	r.mixEnd, r.previewEnd, r.previewing = 0, 0, nil
	r.mode = arrangingMusic
	r.notice = ""
}

func (r *studio) showExport() { r.mode = exportingMix }

func (r *studio) closePanel() {
	r.stopMusicPreview()
	r.musicPanel.dragging = false
	r.mode = editing
	r.resetText = true
}

func (r *studio) exportTools(c *guigui.Context, a *guigui.ChildAdder, mod string) {
	// Clicking the current default also makes it an explicit choice.
	for i, name := range []string{"Mono", "Stereo"} {
		r.channels[i].add(c, a, "", name, "Use "+name+" for playback and export", true, func() {
			m := r.session.Music
			if m.Channels != i+1 {
				m.Channels = i + 1
				r.changeMusic(m)
			}
		})
		r.channels[i].button.SetToggleable(true)
		r.channels[i].button.SetPressed(r.session.Music.OutputChannels() == i+1)
	}
	text := "Export FLAC + WAV"
	if r.exporting != nil {
		text = "Exporting…"
	}
	r.export.add(c, a, "", text, "Write the selected mix as FLAC and WAV  "+mod+"E", r.session.Synced() && r.exporting == nil && r.musicIssue == "", r.exportMix)
}

func (r *studio) reviewTools(c *guigui.Context, a *guigui.ChildAdder, key string) {
	prev, next := r.adjacentMarker(-1), r.adjacentMarker(1)
	for i, index := range []int{prev, next} {
		t, tip := &r.steps[i], &r.stepTips[i]
		a.AddWidget(t)
		a.AddWidget(tip)
		arrow, hint := "  ↑  ", "Previous marker  "+key+"Up"
		if i == 1 {
			arrow, hint = "  ↓  ", "Next marker  "+key+"Down"
		}
		clr := line
		t.SetHotspotRanges(nil)
		if index >= 0 && index < len(r.markers) {
			clr = ink
			t.SetHotspotRanges([]bw.TextRange{{EndInBytes: len(arrow)}})
			t.OnHotspotDown(func(*guigui.Context, bw.TextRange) { r.seekMarker(index) })
		}
		label(t, arrow, clr, 1.15, true)
		t.SetHorizontalAlign(bw.HorizontalAlignCenter)
		tip.SetText(hint)
	}
	a.AddWidget(&r.markerCount)
	count := fmt.Sprintf("%d markers", len(r.markers))
	if r.session != nil {
		if r.reviewIndex >= 0 {
			count = fmt.Sprintf("Marker %d / %d", r.reviewIndex+1, len(r.markers))
		}
		if r.compact || len(count) > 15 {
			count = fmt.Sprintf("%d", len(r.markers))
			if r.reviewIndex >= 0 {
				count = fmt.Sprintf("%d/%d", r.reviewIndex+1, len(r.markers))
			}
		}
		label(&r.markerCount, count, subtle, 0.96, false)
		r.markerCount.SetHorizontalAlign(bw.HorizontalAlignCenter)
		return
	}
	glyph, title, tip := "play", "Preview", "Jump to a marker to preview it"
	i := r.reviewIndex
	r.cueMark.button.SetTintColor(amber)
	if i >= 0 {
		m := r.markers[i]
		count = fmt.Sprintf("Marker %d / %d", i+1, len(r.markers))
		title = fmt.Sprintf("%s   %.2f s", m.title, float64(m.End-m.Start)/playbackRate)
		if m.applied {
			title = "Review"
		}
		glyph, tip = r.previewIcon(i, false)
		tip += "  Enter"
	}
	label(&r.markerCount, count, subtle, 1, true)
	r.cueMark.add(c, a, glyph, title, tip, i >= 0, func() { r.preview(i, false) })
}

func (r *studio) bottom(u, h int) int {
	y := h - 3*u/2
	if r.mode == arrangingMusic {
		return y
	}
	if r.mode == settingPoints {
		y -= 3 * u / 2
	}
	if !r.vertical {
		y -= max(4*u, min(h/3, r.legend.Len()*u))
	}
	return y
}

func (r *studio) Layout(c *guigui.Context, b *guigui.WidgetBounds, l *guigui.ChildLayouter) {
	u := bw.UnitSize(c)
	w, h := b.Bounds().Dx(), b.Bounds().Dy()
	top, bottom := 9*u/4, r.bottom(u, h)
	rect := func(x, y, width, height int) image.Rectangle {
		return image.Rect(x, y, x+width, y+height).Add(b.Bounds().Min)
	}
	size := bw.LineHeight(c) + 2*bw.RoundedCornerRadius(c)
	y := (top - size) / 2
	if r.session == nil || r.mode != editing {
		l.LayoutWidget(&r.title, rect(2*u, 0, 6*u, top))
	} else {
		width := 4 * u
		if r.compact {
			width = 7 * u / 2
		}
		l.LayoutWidget(&r.project, rect(7*u/4, y, width, size))
	}
	if r.mode != editing {
		r.done.place(l, rect(w-4*u, y, 13*u/4, size))
	}
	placeStep := func(i, x int) {
		box := rect(x, y, size, size)
		l.LayoutWidget(&r.steps[i], box)
		l.LayoutWidget(&r.stepTips[i], box)
	}
	transport := 37 * u / 4
	switch {
	case r.session != nil:
		history := 13 * u / 2
		if r.compact {
			history = 11 * u / 2
		}
		if r.mode != editing {
			history = 8 * u
		}
		r.undo.place(l, rect(history, y, size, size))
		r.redo.place(l, rect(history+3*u/2, y, size, size))
		transport = history + 15*u/4
		if r.compact {
			transport = history + 3*u
		}
		if r.mode == arrangingMusic {
			l.LayoutWidget(&r.musicPanel, rect(0, top, w, bottom-top))
			message := rect(u, bottom, w-2*u, 3*u/2)
			l.LayoutWidget(&r.hint, message)
			if r.notice != "" {
				l.LayoutWidget(&r.messageTip, message)
			}
			return
		}
		if r.mode == exportingMix {
			for i := range r.channels {
				r.channels[i].place(l, rect(w-17*u+i*3*u, y, 11*u/4, size))
			}
			r.export.place(l, rect(w-21*u/2, y, 6*u, size))
			break
		}
		viewWidth, margin, count := 27*u/4, 3*u/4, 4*u
		if r.compact {
			viewWidth, margin, count = 6*u, u/3, 9*u/4
		}
		view := w - margin - viewWidth
		l.LayoutWidget(&r.points, b.Bounds())
		if r.mode == settingPoints {
			view = w - 9*u/2 - viewWidth
		} else {
			x, width := transport+27*u/4, 17*u/4
			if r.compact {
				x, width = transport+6*u, 7*u/2
			}
			r.mute.place(l, rect(x, y, width, size))
			r.cut.place(l, rect(x+width+u/4, y, width+u/2, size))
			placeStep(0, view-count-2*size-margin)
			l.LayoutWidget(&r.markerCount, rect(view-count-size-margin, y, count, size))
			placeStep(1, view-size-margin)
		}
		l.LayoutWidget(&r.view, rect(view, y, viewWidth, size))
	case r.readOnly:
		transport = 6 * u
		x := (w - 10*u) / 2
		l.LayoutWidget(&r.markerCount, rect(x, y, 4*u, size))
		placeStep(0, x+4*u)
		r.cueMark.place(l, rect(x+11*u/2, y, 6*u, size))
		placeStep(1, x+47*u/4)
	default:
		r.undo.place(l, rect(6*u, y, size, size))
		r.redo.place(l, rect(15*u/2, y, size, size))
		r.mute.place(l, rect(31*u/2, y, 17*u/4, size))
		r.cut.place(l, rect(20*u, y, 21*u/4, size))
	}
	for i, t := range []*tool{&r.beginning, &r.previous, &r.play, &r.next} {
		t.place(l, rect(transport+i*3*u/2, y, size, size))
	}
	l.LayoutWidget(&r.panel, rect(0, top, w, bottom-top))
	if r.session == nil {
		l.LayoutWidget(&r.view, rect(w-9*u, y, 33*u/4, size))
		l.LayoutWidget(&r.elapsed, rect(u, bottom, 11*u, 3*u/2))
		l.LayoutWidget(&r.episode, rect(12*u, bottom, 7*u, 3*u/2))
		l.LayoutWidget(&r.hint, rect(19*u, bottom, w-20*u, 3*u/2))
	} else {
		clockRect := rect(u, bottom, 6*u, 3*u/2)
		l.LayoutWidget(&r.elapsed, clockRect)
		l.LayoutWidget(&r.elapsedTip, clockRect)
		message := rect(7*u, bottom, w-8*u, 3*u/2)
		l.LayoutWidget(&r.hint, message)
		if r.notice != "" || r.musicIssue != "" {
			l.LayoutWidget(&r.messageTip, message)
		}
		if r.mode == settingPoints {
			bottom += 3 * u / 2
			r.placeSessionTools(l, b.Bounds().Min.Add(image.Pt(u, bottom)), w-2*u, u, size)
		}
	}
	if !r.vertical {
		y := bottom + 3*u/2
		height := h - y - u/3
		left := 3 * u
		if r.session != nil {
			left = 13 * u / 4
		}
		l.LayoutWidget(&r.overview, rect(left, y, w-left-u, height))
		n := r.legend.Len()
		for i, t := range r.legend.All() {
			l.LayoutWidget(t, rect(u, y+i*height/n, left-5*u/4, height/n))
		}
	}
}

func (r *studio) Draw(c *guigui.Context, b *guigui.WidgetBounds, dst *ebiten.Image) {
	u := bw.UnitSize(c)
	rect := b.Bounds()
	dst.Fill(paper)
	block := func(x, y, w, h int, clr color.Color) {
		vector.FillRect(dst, float32(rect.Min.X+x), float32(rect.Min.Y+y), float32(w), float32(h), clr, false)
	}
	top, bottom := 9*u/4, r.bottom(u, rect.Dy())
	block(0, 0, rect.Dx(), top, chrome)
	block(0, top-1, rect.Dx(), 1, line)
	block(0, bottom, rect.Dx(), rect.Dy()-bottom, chrome)
	block(0, bottom, rect.Dx(), 1, line)
	if r.session != nil && !r.compact && r.mode == editing {
		for _, x := range []int{6 * u, 39 * u / 4, 33 * u / 2} {
			block(x, top/3, 1, top/3, line)
		}
	}
	for i, h := range []int{4, 8, 12, 7, 4} {
		block(3*u/4+i*u/5, (top-h*u/12)/2, u/8, h*u/12, voices[i/2%len(voices)])
	}
}

func (r *studio) WriteStateKey(_ *guigui.Context, k *guigui.StateKeyWriter) {
	k.WriteBool(r.compact)
	k.WriteBool(r.vertical)
	k.WriteInt(r.now)
	k.WriteInt(r.out)
	k.WriteInt(int(r.mode))
	k.WriteString(r.musicIssue)
	k.WriteBool(r.playing)
	k.WriteInt(r.currentRow)
	k.WriteInt(r.reviewIndex)
	k.WriteInt(r.secondAttempt.start)
	k.WriteInt(r.selectedTrack)
	k.WriteString(r.notice)
	k.WriteBool(r.exporting != nil)
	k.WriteInt(len(r.past))
	k.WriteInt(len(r.future))
	k.WriteInt(r.from)
	k.WriteInt(r.to)
	k.WriteInt(r.window.start)
	k.WriteInt(r.window.end)
	k.WriteBool(r.resetText)
	k.WriteInt(r.generation)
}

func commandKey() bool {
	if runtime.GOOS == "darwin" {
		return ebiten.IsKeyPressed(ebiten.KeyMeta)
	}
	return ebiten.IsKeyPressed(ebiten.KeyControl)
}

func (r *studio) navigate(direction int) {
	if direction == 0 && len(r.player.placements) > 0 {
		start, _ := r.mixBounds()
		r.seekMix(start)
		return
	}
	if !r.jump(direction) {
		return
	}
	r.centreRow(r.currentRow)
}

func (r *studio) centreRow(row int) {
	if r.mode == arrangingMusic || row >= r.page.rows.Len() {
		return
	}
	if r.page.folded(row) {
		r.reveal = true
		return
	}
	// The panel clamps this content offset at the beginning and end.
	box := r.page.rows.At(row).bounds
	if r.session != nil {
		// Centre the timecode and actions, even when the turn wraps.
		box.Max.Y = box.Min.Y + r.page.lineHeight(r.page.unit)
	}
	r.panel.ForceSetScrollOffset(0, float64(r.page.visible.Dy()-box.Min.Y-box.Max.Y)/2)
}

func (r *studio) shortcuts() {
	if r.mode != editing && inpututil.IsKeyJustPressed(ebiten.KeyEscape) {
		r.closePanel()
		return
	}
	audioKey := r.mode == editing && !transportModifier() && !ebiten.IsKeyPressed(ebiten.KeyShift)
	enter := inpututil.IsKeyJustPressed(ebiten.KeyEnter) || inpututil.IsKeyJustPressed(ebiten.KeyNumpadEnter)
	switch {
	case commandKey():
		switch {
		case r.session != nil && !transportModifier() && inpututil.IsKeyJustPressed(ebiten.KeyS):
			r.saveProject()
		case r.session != nil && !transportModifier() && inpututil.IsKeyJustPressed(ebiten.KeyE):
			r.exportMix()
		case inpututil.IsKeyJustPressed(ebiten.KeyZ):
			r.history(ebiten.IsKeyPressed(ebiten.KeyShift))
		case inpututil.IsKeyJustPressed(ebiten.KeyY):
			r.history(true)
		case r.mode == arrangingMusic:
			if enter {
				r.musicPanel.togglePreview()
			}
		case audioKey && inpututil.IsKeyJustPressed(ebiten.KeyK):
			r.cutAudio(false)
		case audioKey && inpututil.IsKeyJustPressed(ebiten.KeyL):
			r.muteAudio()
		case enter:
			r.toggle()
		}
	case r.mode == arrangingMusic:
		if enter {
			r.musicPanel.togglePreview()
		}
		return
	case r.mode == editing && r.session != nil && inpututil.IsKeyJustPressed(ebiten.KeyDelete):
		r.cutAudio(false)
	case r.readOnly && enter && r.reviewIndex >= 0:
		second := r.secondAttempt.end > 0 || ebiten.IsKeyPressed(ebiten.KeyShift) && r.hasSecondAttempt()
		r.preview(r.reviewIndex, second)
	}
	if r.mode != arrangingMusic && transportModifier() {
		if r.session != nil && r.mode != exportingMix {
			if inpututil.IsKeyJustPressed(ebiten.KeyB) {
				r.musicPanel.addBreak(r)
				return
			}
			r.pointShortcuts()
		}
		switch {
		case inpututil.IsKeyJustPressed(ebiten.KeyHome):
			r.navigate(0)
		case inpututil.IsKeyJustPressed(ebiten.KeyArrowLeft):
			r.navigate(-1)
		case inpututil.IsKeyJustPressed(ebiten.KeyArrowRight):
			r.navigate(1)
		case r.readOnly && inpututil.IsKeyJustPressed(ebiten.KeyArrowUp):
			r.seekMarker(r.adjacentMarker(-1))
		case r.readOnly && inpututil.IsKeyJustPressed(ebiten.KeyArrowDown):
			r.seekMarker(r.adjacentMarker(1))
		}
	}
}

func (r *studio) Tick(c *guigui.Context, bounds *guigui.WidgetBounds) error {
	if size := bounds.Bounds().Size(); r.lastSize != size {
		r.lastSize = size
		r.compact = size.X < 41*bw.UnitSize(c)
		r.reveal = !r.page.folded(r.currentRow)
	}
	select {
	case r.notice = <-r.exporting:
		r.exporting = nil
	default:
	}
	if r.saveCountdown > 1 {
		r.saveCountdown--
	} else if r.saveCountdown == 1 {
		if err := r.flushCorrections(); err != nil {
			r.notice = "Correction not saved: " + err.Error()
		}
	}
	// Do not cut the previous frame's selection while a drag is still in progress.
	blocked := r.project.blocked() || r.points.blocked()
	if !blocked && !r.dragging && !r.waveDrag && !ebiten.IsMouseButtonPressed(ebiten.MouseButtonLeft) {
		r.shortcuts()
	}
	if r.mode == arrangingMusic {
		if files := ebiten.DroppedFiles(); files != nil {
			paths, err := droppedPaths(files)
			switch {
			case err != nil:
				r.notice = err.Error()
			case len(paths) != 1:
				r.notice = "Drop one clip or project at a time"
			default:
				r.musicPanel.drop(r, paths[0])
			}
		}
	} else if !blocked {
		r.scrollSelection(c)
		r.waveformSelection()
	}
	a, b := r.page.sourceSelection(r.page.speech.Selection())
	if !blocked && r.mode != arrangingMusic && !r.reveal && !r.resetText && (r.from != a || r.to != b || (r.dragging && inpututil.IsMouseButtonJustPressed(ebiten.MouseButtonLeft))) {
		r.notice = ""
		r.typing = false
		r.window = span{}
		r.from, r.to = a, b
		r.player.Pause()
		r.endPreview()
		r.reviewIndex = -1
		word := r.caretWord()
		pos := word.Start
		r.wordEnd = word.End
		r.currentRow = r.textRow()
		r.selectedTrack = r.turns[r.currentRow].Speaker
		if s, _, ok, _ := r.selectedAudio(); ok {
			pos = s.Start
			r.selectedTrack = s.Speaker
		}
		r.player.Seek(pos)
		if a == b && r.page.folded(r.currentRow) {
			// A caret entering a placeholder is navigation. Extending a
			// selection through it must leave the passage closed.
			r.reveal = true
		} else if !ebiten.IsMouseButtonPressed(ebiten.MouseButtonLeft) {
			r.page.revealCaret(c, &r.panel)
		}
	}
	r.out = r.player.OutputPosition()
	r.now = r.player.SourceTime(r.out)
	if r.reveal && r.mode != arrangingMusic && r.currentRow < r.page.rows.Len() {
		r.reveal = false
		if f := r.page.foldAt(r.currentRow); f != nil && f.closed {
			// Centre a hidden destination only after Layout measures it.
			r.page.toggleFold(f)
			r.resetText, r.reveal, r.page.view.centre = true, true, true
		} else if r.page.view.centre || r.readOnly && r.reviewIndex >= 0 {
			r.centreRow(r.currentRow)
			r.page.view.centre = false
		} else if !r.vertical || !r.waveDrag {
			r.panel.EnsureRectangleVisible(r.page.rows.At(r.currentRow).bounds)
		}
	}
	if r.mode == arrangingMusic {
		if r.mixEnd > 0 && r.out >= r.mixEnd {
			r.stopMusicPreview()
		}
		r.playing = r.player.Playing()
		return nil
	}
	if r.mixEnd > 0 && r.out >= r.mixEnd {
		r.player.Pause()
		r.out = r.mixEnd
		r.player.SeekOutput(r.out)
		r.now = r.player.SourceTime(r.out)
		r.mixEnd = 0
	}
	if r.previewEnd != 0 && r.out >= r.player.SpeechEnd(r.previewEnd) {
		r.player.Pause()
		r.out = r.player.SpeechEnd(r.previewEnd)
		r.player.SeekOutput(r.out)
		r.now = r.player.Position()
		r.followPlayback(r.now)
		r.previewing = nil
		r.previewEnd = 0
	}
	if r.player.Playing() || r.playing && r.now == r.length {
		// Do not dismiss Cut all voices while the producer reads the warning.
		if r.readOnly && r.reviewIndex >= 0 && r.previewing == nil && r.notice == "" &&
			r.now > r.displayedMarker(r.reviewIndex).End+3*playbackRate {
			r.reviewIndex = -1
		}
		previous := r.currentRow
		r.followPlayback(r.now)
		if r.currentRow < r.page.rows.Len() && (!r.playing || r.currentRow != previous) && r.previewing == nil && r.from == r.to && !ebiten.IsMouseButtonPressed(ebiten.MouseButtonLeft) {
			r.panel.EnsureRectangleVisible(r.page.rows.At(r.currentRow).bounds)
		}
	}
	r.playing = r.player.Playing()
	return nil
}

func transportModifier() bool {
	return ebiten.IsKeyPressed(ebiten.KeyAlt) && (runtime.GOOS != "darwin" || commandKey())
}

// The vertical waveform spans several widgets. Keep one drag anchor
// when the pointer moves from one speaker's row to another.
func (r *studio) waveformSelection() {
	cursor := image.Pt(ebiten.CursorPosition())
	pressed := inpututil.IsMouseButtonJustPressed(ebiten.MouseButtonLeft)
	if !pressed && !r.waveDrag {
		return
	}
	if r.cueDrag {
		cursor = cursor.Add(r.cueGrip)
	}
	w := &r.overview
	if pressed {
		w = r.waveformAt(cursor)
		if w == nil {
			return
		}
	} else if r.vertical {
		w = nil
		for i := r.page.built.start; i < r.page.built.end; i++ {
			if r.page.folded(i) {
				continue
			}
			row := r.page.rows.At(i)
			w = &row.strip
			if cursor.Y < w.rect.Max.Y {
				break
			}
		}
		if w == nil {
			r.waveDrag = false
			return
		}
	}
	sample, track := w.sample(cursor)
	if pressed && track < 0 {
		r.seekMix(w.outputAt(cursor))
		return
	}
	if pressed {
		if centre, hit := w.hitCue(cursor, track); hit {
			r.cueDrag = true
			r.cueGrip = centre.Sub(cursor)
			sample, _ = w.sample(centre)
		}
		r.anchor = sample
	} else {
		track = r.selectedTrack
	}
	r.waveDrag = ebiten.IsMouseButtonPressed(ebiten.MouseButtonLeft)
	if r.cueDrag {
		// A click or a drag back to the original pixel must not round
		// a saved time to the waveform's current resolution.
		at := r.cueSample(track)
		if sample == r.anchor {
			sample = at
		}
		// Padding belongs to the shared clock, not this recording.
		pad := r.session.Tracks[track].PaddingFrames
		sample = max(pad, min(sample, pad+r.sourceLengths[track]-1))
		if pressed || sample != r.now {
			r.selectTime(sample, sample, track)
		}
		if !r.waveDrag {
			r.cueDrag = false
			if sample != at {
				r.setCue(track, false)
			} else {
				r.jumpToCue(track)
			}
		}
		return
	}
	start, end := min(sample, r.anchor), max(sample, r.anchor)
	if pressed || r.window != (span{start, end}) {
		r.selectTime(start, end, track)
	}
}

// The document lives inside a Panel. Scroll that viewport when a drag
// crosses its edge, without seeking or starting playback.
func (r *studio) scrollSelection(c *guigui.Context) {
	if !ebiten.IsMouseButtonPressed(ebiten.MouseButtonLeft) {
		r.dragging = false
		return
	}
	cursor := image.Pt(ebiten.CursorPosition())
	visible := r.page.visible
	if inpututil.IsMouseButtonJustPressed(ebiten.MouseButtonLeft) {
		r.dragging = cursor.In(visible.Intersect(r.page.textBounds))
	}
	if r.dragging || r.vertical && r.waveDrag {
		dy := cursor.Y - min(max(cursor.Y, visible.Min.Y), visible.Max.Y)
		if dy != 0 {
			speed := float64(bw.UnitSize(c)) / 2
			r.panel.ForceSetScrollOffsetByDelta(0, max(-speed, min(speed, -float64(dy)/4)))
		}
	}
}

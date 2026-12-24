package desktop

import (
	"context"
	"errors"
	"image"
	"image/color"
	"path/filepath"
	"runtime"

	"github.com/guigui-gui/guigui"
	bw "github.com/guigui-gui/guigui/basicwidget"
	"github.com/hajimehoshi/ebiten/v2"
	"github.com/hajimehoshi/ebiten/v2/inpututil"
	"github.com/hajimehoshi/ebiten/v2/vector"
	"github.com/linuxmatters/jive-studio/internal/appearance"
	"github.com/linuxmatters/jive-studio/internal/locale"
	"github.com/nicksnyder/go-i18n/v2/i18n"
)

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
	glyph  string
}

func (t *tool) add(c *guigui.Context, a *guigui.ChildAdder, glyph, text, tip string, enabled bool, act func()) {
	a.AddWidget(&t.button)
	a.AddWidget(&t.tip)
	t.glyph = glyph
	t.tint(c, nil)
	t.button.SetText(text)
	t.button.OnDown(func(*guigui.Context) { act() })
	c.SetEnabled(&t.button, enabled)
	t.tip.SetText(tip)
}

// Tint the icon with the button, or it keeps the untinted text colour.
func (t *tool) tint(c *guigui.Context, clr color.Color) {
	t.button.SetTintColor(clr)
	t.button.SetIcon(icon(c, t.glyph, clr))
}

func (t *tool) place(l *guigui.ChildLayouter, rect image.Rectangle) {
	l.LayoutWidget(&t.button, rect)
	l.LayoutWidget(&t.tip, rect)
}

type editorMode int

const (
	editing editorMode = iota
	editingShow
	arrangingMusic
	exportingMix
)

type studio struct {
	guigui.DefaultWidget
	editor
	chooser                     fileChooser
	elapsed, hint               bw.Text
	messageTip, elapsedTip      bw.TooltipArea
	workspaces                  bw.SegmentedControl[editorMode]
	exportViews                 [len(exportDestinations)]exportView
	publicationDivider          image.Rectangle
	restart, transition, auto   tool
	windowTitle                 string
	save                        tool
	points                      pointMenu
	mode                        editorMode
	workspaceInput              [exportingMix + 1]*bw.TextInput
	resumeInput                 bool
	lastSize                    image.Point
	lastText                    int
	compact, tight              bool // Too narrow for icons beside labels, and for the word Save.
	iconless, wordless          bool // Mute and Cut have no room for their icons, or for their words.
	tabs, muteRoom, cutRoom     int  // The widths of the workspaces, Mute and Cut.
	legend                      guigui.WidgetSlice[*bw.Text]
	showModels                  func()
	showPanel                   showPanel
	musicPanel                  musicPanel
	exportPanel                 exportPanel
	out                         int
	exporting                   <-chan string
	undo, redo, play, cut, mute tool
	beginning, previous, next   tool
	markerNav, segmentNav       navigator
	arrows                      image.Rectangle
	panel                       bw.Panel
	page                        transcript
	overview                    waveform
	now                         int
	playing                     bool
	dragging                    bool
	waveDrag                    bool
	anchor                      int
	cueGrip                     image.Point
}

func Run(version string, paths []string) (err error) {
	if err := setStudioIcon(); err != nil {
		return err
	}
	for i, p := range paths {
		abs, err := filepath.Abs(p)
		if err != nil {
			return err
		}
		paths[i] = abs
	}
	ctx, cancel := context.WithCancel(context.Background())
	loader := newImport(ctx, version, paths)
	loader.child.page.size = savedTextSize()
	defer func() {
		cancel()
		loader.wait()
		if loader.child.session != nil {
			err = errors.Join(err, loader.child.flushCorrections(), loader.child.session.Close())
		}
	}()
	if runtime.GOOS == "linux" {
		// Without a preference Guigui runs gsettings to find the mode. Start
		// dark and let the desktop portal change it. macOS needs neither.
		ebiten.SetPreferredColorMode(ebiten.ColorModeDark)
		loader.dark = appearance.Watch(ctx)
	}
	return guigui.Run(loader, &guigui.RunOptions{
		Title:          "Jive Studio",
		RunGameOptions: &ebiten.RunGameOptions{X11ClassName: "jive-studio", X11InstanceName: "jive-studio"},
		WindowSize:     image.Pt(1150, 760), WindowMinSize: image.Pt(940, 560), AppScale: 1.125,
	})
}

func (r *studio) Build(c *guigui.Context, a *guigui.ChildAdder) error {
	if runtime.GOOS == "linux" {
		c.SetPreferredKeyBindingMode(guigui.KeyBindingModeControlDefault)
	}
	mod, jumpKey := shortcutKeys()
	r.fit(c, c.AppBounds().Dx())

	if r.mode == arrangingMusic {
		r.musicPanel.configure(r)
	}
	r.buildToolbar(c, a, mod)
	if r.mode == exportingMix {
		a.AddWidget(&r.exportPanel)
		return nil
	}
	a.AddWidget(&r.hint)
	r.hint.SetHorizontalAlign(bw.HorizontalAlignEnd)
	if r.mode != editing {
		if r.mode == editingShow {
			r.showPanel.root = r
			a.AddWidget(&r.showPanel)
		} else {
			a.AddWidget(&r.musicPanel)
		}
		label(&r.hint, r.notice, theme.warning.text, 1, false)
		if r.notice != "" {
			a.AddWidget(&r.messageTip)
			r.messageTip.SetText(r.notice)
		}
		return nil
	}
	a.AddWidget(&r.elapsed)
	glyph, action := "play", locale.Say(playText)
	if r.playing {
		glyph, action = "pause", locale.Say(pauseText)
	}
	r.play.add(c, a, glyph, "", withKeys(action, locale.Say(keySpaceText)), true, r.toggle)
	r.play.tint(c, theme.accent.fill)
	r.beginning.add(c, a, "beginning", "", withKeys(locale.Say(i18n.Message{
		ID:          "beginning",
		Description: "A tip. The button that jumps to the start.",
		Other:       "Beginning",
	}), jumpKey+locale.Say(i18n.Message{ID: "key-home", Description: "The Home key on the keyboard.", Other: "Home"})), true, func() { r.navigate(0) })
	r.previous.add(c, a, "previous", "", withKeys(locale.Say(i18n.Message{
		ID:          "previous-turn",
		Description: "A turn is one passage of speech by one presenter.",
		Other:       "Previous turn",
	}), jumpKey+locale.Say(keyLeftText)), true, func() { r.navigate(-1) })
	r.next.add(c, a, "next", "", withKeys(locale.Say(i18n.Message{
		ID:          "next-turn",
		Description: "A turn is one passage of speech by one presenter.",
		Other:       "Next turn",
	}), jumpKey+locale.Say(keyRightText)), true, func() { r.navigate(1) })

	if r.player == nil {
		label(&r.elapsed, locale.Say(sourceTimeText, locale.With{"Time": "00:00.0"}), theme.subtle, 1, true)
		r.manualTools(c, a, mod, edit{}, false, false)
		r.reviewTools(a, jumpKey)
		return nil
	}
	a.AddWidget(&r.panel)
	r.page.editor = &r.editor
	r.page.now = r.now
	r.page.out = r.out
	r.page.selectBreak = func(i int) { r.musicPanel.selectBreak(i); r.jumpMusic(i) }
	r.panel.SetContent(&r.page)
	r.panel.SetContentConstraints(bw.PanelContentConstraintsFixedWidth)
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
			label(t, locale.Say(clipsText), theme.music.text, 1, true)
			continue
		}
		label(t, r.presenters[i], theme.presenter(i).text, 1, true)
		inProjectForms(t)
		t.SetEllipsisString("…")
		t.SetHotspotRanges([]bw.TextRange{{EndInBytes: len(r.presenters[i])}})
		t.OnHotspotDown(func(*guigui.Context, bw.TextRange) { r.jumpToCue(i) })
	}

	s, _, canCut, canMute := r.selectedAudio()
	r.sessionTools(a)
	r.manualTools(c, a, mod, s, canCut, canMute)
	r.reviewTools(a, jumpKey)
	r.points.build(c, a, r)
	return nil
}

func (r *studio) manualTools(c *guigui.Context, a *guigui.ChildAdder, mod string, s edit, canCut, canMute bool) {
	if r.session != nil && !r.session.Synced() {
		canCut, canMute = false, false
	}
	cut, tip := locale.Say(cutAudioText), withKeys(locale.Say(i18n.Message{ID: "remove-time-from-all-tracks", Other: "Remove time from all tracks"}), mod+"K")
	var tint color.Color
	if canCut {
		tint = theme.end.fill
		if risk := r.atRisk(s); risk != "" {
			cut, tip = locale.Say(cutAllVoicesText), locale.Say(i18n.Message{
				ID:          "confirm-removing-speech",
				Description: "Names is a list of presenters, or \"all voices\" or \"other voices\".",
				Other:       "Confirm removing speech from {{.Names}}",
			}, locale.With{"Names": risk})
		}
	}
	r.cut.add(c, a, "cut", cut, tip, canCut, func() { r.cutAudio(true) })
	r.cut.tint(c, tint)
	r.auto.add(c, a, "auto", "", locale.Say(i18n.Message{
		ID:          "magic-edit-tip",
		Description: "Magic Edit is the name of a feature that removes hesitations.",
		Other:       "Magic Edit: cut fillers and repeats, shorten pauses",
	}), r.session != nil && r.session.Synced(), r.autoEdit)
	name, tip := locale.Say(muteText), locale.Say(i18n.Message{
		ID:    "silence-one-presenter-without-removing-time",
		Other: "Silence one presenter without removing time",
	})
	tint = nil
	if canMute {
		tip = locale.Say(muteNameTipText, locale.With{"Name": r.presenters[s.Speaker]})
		if shortName(r.presenters[s.Speaker]) {
			name = locale.Say(muteNameText, locale.With{"Name": r.presenters[s.Speaker]})
		}
		tint = theme.warning.fill
	}
	r.mute.add(c, a, "mute", name, withKeys(tip, mod+"L"), canMute, r.muteAudio)
	r.mute.tint(c, tint)
	switch {
	case r.wordless:
		r.cut.button.SetText("")
		r.mute.button.SetText("")
	case r.iconless:
		r.cut.button.SetIcon(nil)
		r.mute.button.SetIcon(nil)
	}
}

func (r *studio) history(redo bool) {
	r.stopMusicPreview()
	r.editor.history(redo)
}

func (r *studio) reviewTools(a *guigui.ChildAdder, key string) {
	prev, next := -1, -1
	if r.player != nil {
		prev, next = r.adjacentMarker(-1), r.adjacentMarker(1)
	}
	hints := [2]string{withKeys(locale.Say(i18n.Message{ID: "previous-marker", Other: "Previous marker"}), key+locale.Say(keyUpText)), withKeys(locale.Say(i18n.Message{ID: "next-marker", Other: "Next marker"}), key+locale.Say(keyDownText))}
	r.markerNav.add(a, prev, next, len(r.markers), hints, r.seekMarker)
	r.markerNav.setCount(countTips{
		i18n.Message{
			ID:          "markers",
			Description: "Markers are the places in the transcript that need a decision.",
			One:         "{{.Count}} marker",
			Other:       "{{.Count}} markers",
		},
		i18n.Message{
			ID:    "marker-position",
			Other: "Marker {{.Position}} of {{.Total}}",
		},
	}, r.reviewIndex, len(r.markers))
	r.segmentTools(a)
}

func (r *studio) bottom(u, h int) int {
	if r.mode == exportingMix || r.mode != editing && r.notice == "" {
		return h
	}
	y := h - 3*u/2
	if r.mode != editing {
		return y
	}
	// A fifth of the window, or more when many presenters need the room. Always
	// allow for the Clips lane, or the transcript would move when it appears.
	y -= max(4*u, h/5, min(h/3, (len(r.presenters)+1)*u))
	return y
}

func toolbarHeight(c *guigui.Context) int {
	return bw.LineHeight(c) + 2*bw.RoundedCornerRadius(c)
}

// A longer name has no room beside Mute.
func shortName(name string) bool { return len([]rune(name)) <= 7 }

func toolbarBounds(c *guigui.Context, app image.Rectangle) image.Rectangle {
	size := toolbarHeight(c)
	app.Min.Y += (9*bw.UnitSize(c)/4 - size) / 2
	app.Max.Y = app.Min.Y + size
	return app
}

func (r *studio) Layout(c *guigui.Context, b *guigui.WidgetBounds, l *guigui.ChildLayouter) {
	u := bw.UnitSize(c)
	w, h := b.Bounds().Dx(), b.Bounds().Dy()
	top, bottom := 9*u/4, r.bottom(u, h)
	rect := func(x, y, width, height int) image.Rectangle {
		return image.Rect(x, y, x+width, y+height).Add(b.Bounds().Min)
	}
	bar := toolbarBounds(c, b.Bounds())
	bar.Max.X -= quitSpace(c, r.compact)
	r.layoutToolbar(c, l, bar)
	if r.player == nil {
		l.LayoutWidget(&r.elapsed, rect(u, bottom, 6*u, 3*u/2))
		return
	}
	if r.mode == exportingMix {
		l.LayoutWidget(&r.exportPanel, rect(0, top, w, h-top))
		return
	}
	if r.mode != editing {
		if r.mode == editingShow {
			l.LayoutWidget(&r.showPanel, rect(0, top, w, bottom-top))
		} else {
			l.LayoutWidget(&r.musicPanel, rect(0, top, w, bottom-top))
		}
		if r.notice != "" {
			message := rect(u, bottom, w-2*u, 3*u/2)
			l.LayoutWidget(&r.hint, message)
			l.LayoutWidget(&r.messageTip, message)
		}
		return
	}
	l.LayoutWidget(&r.points, b.Bounds())
	l.LayoutWidget(&r.panel, rect(0, top, w, bottom-top))
	clockRect := rect(u, bottom, 6*u, 3*u/2)
	l.LayoutWidget(&r.elapsed, clockRect)
	l.LayoutWidget(&r.elapsedTip, clockRect)
	message := rect(7*u, bottom, w-8*u, 3*u/2)
	l.LayoutWidget(&r.hint, message)
	if r.notice != "" || r.musicIssue != "" || !r.session.Synced() {
		l.LayoutWidget(&r.messageTip, message)
	}
	y := bottom + 3*u/2
	height := h - y - u/3
	left := 13 * u / 4
	l.LayoutWidget(&r.overview, rect(left, y, w-left-u, height))
	n := r.legend.Len()
	for i, t := range r.legend.All() {
		l.LayoutWidget(t, rect(u, y+i*height/n, left-9*u/8, height/n))
	}
}

func (r *studio) Draw(c *guigui.Context, b *guigui.WidgetBounds, dst *ebiten.Image) {
	u := bw.UnitSize(c)
	rect := b.Bounds()
	dst.Fill(theme.paper)
	block := func(x, y, w, h int, clr color.Color) {
		vector.FillRect(dst, float32(rect.Min.X+x), float32(rect.Min.Y+y), float32(w), float32(h), clr, false)
	}
	top, bottom := 9*u/4, r.bottom(u, rect.Dy())
	block(0, 0, rect.Dx(), top, theme.chrome)
	block(0, top-1, rect.Dx(), 1, theme.line)
	block(0, bottom, rect.Dx(), rect.Dy()-bottom, theme.chrome)
	block(0, bottom, rect.Dx(), 1, theme.line)
	// A Guigui background tinted for this divider vanishes on a light bar.
	if d := r.publicationDivider; r.mode == exportingMix {
		vector.FillRect(dst, float32(d.Min.X), float32(d.Min.Y), float32(d.Dx()), float32(d.Dy()), theme.line, false)
	}
	if r.player == nil {
		block(13*u/4, bottom+3*u/2, rect.Dx()-17*u/4, rect.Dy()-bottom-3*u/2-u/3, theme.paper)
	}
	if r.mode == editing {
		r.drawArrows(c, dst)
	}
	if r.compact {
		return
	}
	drawStudioIcon(dst, rect.Min.Add(image.Pt(u, top/2)), 5*u/4)
}

func (r *studio) WriteStateKey(_ *guigui.Context, k *guigui.StateKeyWriter) {
	k.WriteBool(r.player != nil)
	k.WriteBool(r.compact)
	k.WriteBool(r.tight)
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
	k.WriteInt(r.from)
	k.WriteInt(r.to)
	k.WriteInt(r.window.start)
	k.WriteInt(r.window.end)
	k.WriteBool(r.resetText)
	k.WriteInt(r.generation)
	k.WriteInt(r.page.size)
}

// shortcutKeys names the modifiers for commands and for jumps.
func shortcutKeys() (command, jump string) {
	if runtime.GOOS == "darwin" {
		command = locale.Say(i18n.Message{
			ID:          "key-command",
			Description: "A key on the keyboard of a Mac.",
			Other:       "Command",
		}) + "+"
		return command, command + locale.Say(i18n.Message{
			ID:          "key-option",
			Description: "A key on the keyboard of a Mac.",
			Other:       "Option",
		}) + "+"
	}
	return locale.Say(i18n.Message{
			ID:          "key-ctrl",
			Description: "The Control key as printed on the keyboard.",
			Other:       "Ctrl",
		}) + "+", locale.Say(i18n.Message{
			ID:          "key-alt",
			Description: "The Alt key as printed on the keyboard.",
			Other:       "Alt",
		}) + "+"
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
	// Centre the timecode and actions, even when the turn wraps.
	box.Max.Y = box.Min.Y + r.page.lineHeight(r.page.unit)
	r.panel.ForceSetScrollOffset(0, float64(r.page.visible.Dy()-box.Min.Y-box.Max.Y)/2)
}

func (r *studio) shortcuts(c *guigui.Context) {
	if r.mode == arrangingMusic && r.musicPanel.menu.IsOpen() {
		return
	}
	if r.mode == exportingMix && r.showPanel.picker.popup.IsOpen() {
		if inpututil.IsKeyJustPressed(ebiten.KeyEscape) {
			r.showPanel.picker.popup.SetOpen(false)
		}
		return
	}
	if r.session != nil && commandKey() && !transportModifier() {
		switch {
		case letterPressed(ebiten.KeyS):
			r.saveProject()
			return
		case letterPressed(ebiten.KeyE):
			r.switchWorkspace(exportingMix)
			return
		case r.textSizeKeys():
			return
		}
	}
	if r.mode != editing && inpututil.IsKeyJustPressed(ebiten.KeyEscape) {
		if r.mode == exportingMix && r.exportPanel.back() {
			return
		}
		r.closePanel()
		return
	}
	space := inpututil.IsKeyJustPressed(ebiten.KeySpace) && !commandKey() && !ebiten.IsKeyPressed(ebiten.KeyControl) &&
		!ebiten.IsKeyPressed(ebiten.KeyAlt) && !ebiten.IsKeyPressed(ebiten.KeyShift)
	if space && r.mode == exportingMix && r.workspaceInput[exportingMix] == nil {
		r.exportPanel.togglePreview()
	}
	if r.mode == editingShow || r.mode == exportingMix || r.mode == arrangingMusic && c.IsFocusedOrHasFocusedDescendant(&r.musicPanel.chapter) {
		return
	}
	audioKey := r.mode == editing && !transportModifier() && !ebiten.IsKeyPressed(ebiten.KeyShift)
	enter := inpututil.IsKeyJustPressed(ebiten.KeyEnter) || inpututil.IsKeyJustPressed(ebiten.KeyNumpadEnter)
	switch {
	case commandKey():
		switch {
		case letterPressed(ebiten.KeyZ):
			r.history(ebiten.IsKeyPressed(ebiten.KeyShift))
		case letterPressed(ebiten.KeyY):
			r.history(true)
		case r.mode == arrangingMusic:
			if enter {
				r.musicPanel.togglePreview()
			}
		case audioKey && letterPressed(ebiten.KeyK):
			r.cutAudio(false)
		case audioKey && letterPressed(ebiten.KeyL):
			r.muteAudio()
		case enter:
			r.toggle()
		}
	case r.mode == arrangingMusic:
		if enter || space {
			r.musicPanel.togglePreview()
		}
		return
	case space && r.saveCountdown <= 0: // Not while typing over a word.
		r.toggle()
	case audioKey && inpututil.IsKeyJustPressed(ebiten.KeyPageUp):
		r.page.pageBy(c, &r.panel, -1)
	case audioKey && inpututil.IsKeyJustPressed(ebiten.KeyPageDown):
		r.page.pageBy(c, &r.panel, 1)
	case r.mode == editing && r.session != nil && inpututil.IsKeyJustPressed(ebiten.KeyDelete):
		r.cutAudio(false)
	case enter && r.reviewIndex >= 0:
		second := r.secondAttempt.end > 0 || ebiten.IsKeyPressed(ebiten.KeyShift) && r.hasSecondAttempt()
		r.preview(r.reviewIndex, second)
	}
	if r.mode == editing && transportModifier() {
		switch {
		case inpututil.IsKeyJustPressed(ebiten.KeyHome):
			r.navigate(0)
		case inpututil.IsKeyJustPressed(ebiten.KeyArrowLeft):
			r.navigate(-1)
		case inpututil.IsKeyJustPressed(ebiten.KeyArrowRight):
			r.navigate(1)
		case inpututil.IsKeyJustPressed(ebiten.KeyArrowUp):
			r.seekMarker(r.adjacentMarker(-1))
		case inpututil.IsKeyJustPressed(ebiten.KeyArrowDown):
			r.seekMarker(r.adjacentMarker(1))
		}
	}
}

// fit decides what the toolbar can show. The words of some languages need more
// room than the English words.
func (r *studio) fit(c *guigui.Context, width int) {
	u := bw.UnitSize(c)
	r.compact, r.tight = width < 42*u, width < 44*u
	r.iconless, r.wordless = r.compact, false
	bar := width - quitSpace(c, r.compact)
	for _, drop := range []*bool{&r.tight, &r.iconless, &r.wordless} {
		if r.toolbarEnd(c, bar) <= bar {
			return
		}
		*drop = true
	}
	r.toolbarEnd(c, bar)
}

func (r *studio) Tick(c *guigui.Context, bounds *guigui.WidgetBounds) error {
	if r.player == nil {
		r.fit(c, bounds.Bounds().Dx())
		return nil
	}
	if size := bounds.Bounds().Size(); r.lastSize != size || r.lastText != r.page.size {
		r.lastSize, r.lastText = size, r.page.size
		r.fit(c, size.X)
		r.reveal = !r.page.folded(r.currentRow)
	}
	select {
	case r.notice = <-r.exporting:
		r.exporting = nil
		r.exportPanel.rememberMP3()
	default:
		if r.exporting != nil {
			r.exportPanel.advance()
			r.exportPanel.rememberMP3()
		}
	}
	if r.saveCountdown > 1 {
		r.saveCountdown--
	} else if r.saveCountdown == 1 {
		if err := r.flushCorrections(); err != nil {
			r.notice = locale.Say(i18n.Message{ID: "correction-not-saved", Other: "Correction not saved: {{.Error}}"}, locale.With{"Error": err})
		}
	}
	// Models keeps the editor visible. Its raw keyboard and mouse reads
	// in Tick must respect the same input boundary as Guigui's handlers.
	if c.Passthrough(r) {
		r.resumeInput = true
		return nil
	}
	r.rememberInput(c)
	// Do not cut the previous frame's selection while a drag is still in progress.
	blocked := r.points.blocked()
	if r.page.focusSpeech && !blocked && r.mode == editing {
		// Text delegates focus to a child that does not exist until after Build.
		c.SetFocused(&r.page.speech, true)
		r.page.focusSpeech = false
	}
	if !blocked && !r.dragging && !r.waveDrag && !ebiten.IsMouseButtonPressed(ebiten.MouseButtonLeft) {
		before := r.mode
		r.shortcuts(c)
		if r.mode != before {
			return nil
		}
	}
	if r.mode == editingShow || r.mode == exportingMix {
		return nil
	}
	if r.mode == arrangingMusic {
		if files := ebiten.DroppedFiles(); files != nil {
			paths, err := droppedPaths(files)
			switch {
			case err != nil:
				r.notice = err.Error()
			case len(paths) != 1:
				r.notice = locale.Say(i18n.Message{
					ID:    "drop-one-clip-or-project-at-a-time",
					Other: "Drop one clip or project at a time",
				})
			default:
				r.musicPanel.drop(r, paths[0])
			}
		}
	} else if !blocked {
		r.scrollSelection(c)
		r.waveformSelection(image.Pt(ebiten.CursorPosition()),
			inpututil.IsMouseButtonJustPressed(ebiten.MouseButtonLeft), ebiten.IsMouseButtonPressed(ebiten.MouseButtonLeft))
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
		} else if r.page.view.centre || r.reviewIndex >= 0 {
			r.centreRow(r.currentRow)
			r.page.view.centre = false
		} else {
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
		if r.reviewIndex >= 0 && r.previewing == nil && r.notice == "" &&
			r.now > r.displayedMarker(r.reviewIndex).End+3*playbackRate {
			r.reviewIndex = -1
		}
		r.followPlayback(r.now)
		if !blocked && r.player.Playing() && r.previewing == nil && r.from == r.to && r.window.start == r.window.end {
			r.page.followLine(c, &r.panel, !r.playing)
		}
	}
	r.playing = r.player.Playing()
	return nil
}

func transportModifier() bool {
	return ebiten.IsKeyPressed(ebiten.KeyAlt) && (runtime.GOOS != "darwin" || commandKey())
}

func (r *studio) waveformSelection(cursor image.Point, pressed, down bool) {
	if !pressed && !r.waveDrag {
		return
	}
	if r.cueDrag {
		cursor = cursor.Add(r.cueGrip)
	}
	w := &r.overview
	if pressed && !cursor.In(w.rect) {
		return
	}
	if !pressed && down && !r.cueDrag {
		// Move the output window before mapping the pointer to source
		// time. Never remap the anchor when a cut or clip scrolls by.
		step := max(1, (w.end-w.start)/60)
		switch {
		case cursor.X <= w.rect.Min.X:
			step = -min(step, w.start)
		case cursor.X >= w.rect.Max.X-1:
			step = min(step, w.player.OutputTime(r.length)-w.end)
		default:
			step = 0
		}
		w.start += step
		w.end += step
	}
	sample, track := w.sample(cursor)
	if pressed && track < 0 {
		r.seekMix(w.outputAt(cursor))
		return
	}
	if pressed {
		if centre, hit := w.hitCue(cursor, track); hit {
			if r.syncLocked() {
				r.jumpToCue(track)
				return
			}
			r.cueDrag = true
			r.cueGrip = centre.Sub(cursor)
			sample, _ = w.sample(centre)
		}
		r.anchor = sample
	} else {
		track = r.selectedTrack
	}
	r.waveDrag = down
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
				r.setCueAt(track, false, sample)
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
	if r.dragging {
		dy := cursor.Y - min(max(cursor.Y, visible.Min.Y), visible.Max.Y)
		if dy != 0 {
			speed := float64(bw.UnitSize(c)) / 2
			r.panel.ForceSetScrollOffsetByDelta(0, max(-speed, min(speed, -float64(dy)/4)))
		}
	}
}

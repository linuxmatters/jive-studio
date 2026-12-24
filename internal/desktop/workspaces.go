package desktop

import (
	"image"
	"path/filepath"

	"github.com/guigui-gui/guigui"
	bw "github.com/guigui-gui/guigui/basicwidget"
	"github.com/guigui-gui/guigui/basicwidget/basicwidgetdraw"
	"github.com/hajimehoshi/ebiten/v2"
	"github.com/linuxmatters/jive-studio/internal/locale"
	"github.com/nicksnyder/go-i18n/v2/i18n"
)

func (r *studio) projectFilename() string {
	if r.session == nil {
		return ""
	}
	if path := r.session.ProjectPath(); path != "" {
		return filepath.Base(path)
	}
	return locale.Say(i18n.Message{ID: "unsaved", Other: "{{.Title}} (unsaved)"}, locale.With{"Title": r.session.Title})
}

func (r *studio) buildToolbar(c *guigui.Context, a *guigui.ChildAdder, mod string) {
	if name := r.projectFilename(); name != r.windowTitle {
		r.windowTitle = name
		c.SetWindowTitle(name + " | Jive Studio")
	}
	a.AddWidget(&r.workspaces)
	r.workspaces.SetItems([]bw.SegmentedControlItem[editorMode]{
		{Text: locale.Say(showText), Value: editingShow},
		{Text: locale.Say(editText), Value: editing},
		{Text: locale.Say(orderText), Value: arrangingMusic},
		{Text: locale.Say(exportText), Value: exportingMix},
	})
	r.workspaces.SelectItemByValue(r.mode)
	r.workspaces.OnItemSelected(func(_ *guigui.Context, index int) {
		item, _ := r.workspaces.ItemByIndex(index)
		r.switchWorkspace(item.Value)
	})
	save := locale.Say(saveText)
	if r.tight {
		save = ""
	}
	r.save.add(c, a, "save", save, withKeys(locale.Say(i18n.Message{ID: "save-project", Other: "Save project"}), mod+"S"), r.session != nil, r.saveProject)
	if r.mode == editing || r.mode == arrangingMusic {
		r.undo.add(c, a, "undo", "", withKeys(locale.Say(undoText), mod+"Z"), r.canRestore(r.editUndo), func() { r.history(false) })
		r.redo.add(c, a, "redo", "", withKeys(locale.Say(i18n.Message{ID: "redo", Other: "Redo"}), mod+locale.Say(keyShiftText)+"+Z"), r.canRestore(r.editRedo), func() { r.history(true) })
	}
	switch r.mode {
	case arrangingMusic:
		p := &r.musicPanel
		glyph := "play"
		if r.playing {
			glyph = "pause"
		}
		r.restart.add(c, a, "previous", "", locale.Say(i18n.Message{ID: "restart-transition", Other: "Restart transition"}), p.previewAvailable(), p.restartPreview)
		r.transition.add(c, a, glyph, p.previewLabel(), withKeys(locale.Say(i18n.Message{
			ID:    "hear-this-transition-with-speech",
			Other: "Hear this transition with speech",
		}), locale.Say(keySpaceText)), p.previewAvailable(), p.togglePreview)
		r.transition.tint(c, theme.accent.fill)
	case exportingMix:
		r.buildExportViews(c, a)
	}
}

func arrowsWidth(u int) int { return 11 * u / 2 }

type toolSizes struct {
	size, margin, gap, start, save, history, transport int
}

func (r *studio) toolSizes(c *guigui.Context) toolSizes {
	u, size := bw.UnitSize(c), toolWidth(c, r.compact)
	t := toolSizes{size: size, margin: u / 2, gap: u / 4, start: 2 * u, save: size}
	if r.compact {
		t.margin, t.gap, t.start = u/4, u/8, u/4
	}
	if !r.tight {
		c := liveCanvas{ctx: c, u: u}
		t.save = max(3*u, c.measure(locale.Say(saveText), 1, true)+7*u/4)
	}
	t.history = 2*size + t.gap + t.margin
	t.transport = 4*size + 3*t.gap + arrowsWidth(u)
	return t
}

// toolbarEnd sets the widths of the words in the toolbar, and returns the end of
// the tools for a selection.
func (r *studio) toolbarEnd(ctx *guigui.Context, bar int) int {
	u, t := bw.UnitSize(ctx), r.toolSizes(ctx)
	r.tabs, r.muteRoom, r.cutRoom = 17*u/2, 9*u/2, 5*u
	if r.compact {
		r.tabs, r.muteRoom, r.cutRoom = 31*u/4, 11*u/3, 4*u
	}
	c := liveCanvas{ctx: ctx, u: u}
	for _, name := range []i18n.Message{showText, editText, orderText, exportText} {
		r.tabs = max(r.tabs, 4*(c.measure(locale.Say(name), 1, true)+u/5))
	}
	edge := u / 2
	if !r.iconless {
		edge += 3 * u / 4
	}
	// Keep the width for the longest labels, even with no selection.
	r.muteRoom = max(r.muteRoom, c.measure(locale.Say(muteText), 1, true)+edge)
	for _, name := range r.presenters {
		if shortName(name) {
			r.muteRoom = max(r.muteRoom, c.measure(locale.Say(muteNameText, locale.With{"Name": name}), 1, true)+edge)
		}
	}
	for _, label := range []i18n.Message{cutAudioText, cutAllVoicesText} {
		r.cutRoom = max(r.cutRoom, c.measure(locale.Say(label), 1, true)+edge)
	}
	if r.wordless {
		r.muteRoom, r.cutRoom = t.size, t.size
	}
	x := max(t.start+r.tabs+t.save+2*t.margin, (bar-t.history-t.transport)/2)
	return x + t.history + t.transport + 2*t.gap + r.muteRoom + r.cutRoom + t.margin + t.size
}

func (r *studio) layoutToolbar(c *guigui.Context, l *guigui.ChildLayouter, bar image.Rectangle) {
	u, t := bw.UnitSize(c), r.toolSizes(c)
	size, margin, gap, x := t.size, t.margin, t.gap, t.start
	box := func(x, width int) image.Rectangle {
		return image.Rect(x, 0, x+width, bar.Dy()).Add(bar.Min)
	}
	l.LayoutWidget(&r.workspaces, box(x, r.tabs))
	x += r.tabs + margin
	r.save.place(l, box(x, t.save))
	x += t.save + margin
	end := bar.Dx() - margin
	switch r.mode {
	case editingShow:
		return
	case exportingMix:
		r.layoutExportViews(c, l, box(x, end-x))
		return
	}
	transport, listen := t.transport, 0
	if r.mode == arrangingMusic {
		listen = wide(c, 11*u/2, &r.transition.button)
		transport = size + gap + listen
	}
	x = max(x, (bar.Dx()-t.history-transport)/2)
	r.undo.place(l, box(x, size))
	r.redo.place(l, box(x+size+gap, size))
	x += t.history
	if r.mode == arrangingMusic {
		r.restart.place(l, box(x, size))
		r.transition.place(l, box(x+size+gap, listen))
		return
	}
	for i, t := range []*tool{&r.beginning, &r.previous, &r.play, &r.next} {
		t.place(l, box(x+i*(size+gap), size))
	}
	x += 4*size + 3*gap
	// Leave the same gap on both sides of the arrows.
	width, middle := arrowsWidth(u), bar.Min.Y+bar.Dy()/2
	r.arrows = image.Rect(bar.Min.X+x+2*u/5, middle-7*u/8, bar.Min.X+x+width-2*u/5+gap, middle+7*u/8)
	for i, n := range []*navigator{&r.markerNav, &r.segmentNav} {
		row := r.arrows
		row.Min.Y += i * row.Dy() / 2
		row.Max.Y = row.Min.Y + r.arrows.Dy()/2
		n.place(l, row, u)
	}
	x += width + gap
	r.mute.place(l, box(x, r.muteRoom))
	x += r.muteRoom + gap
	r.cut.place(l, box(x, r.cutRoom))
	r.auto.place(l, box(x+r.cutRoom+margin, size))
}

const (
	episodeTab = videoTab + 1 + iota
	notesTab
	descriptionTab
)

var exportDestinations = [...]struct {
	tab   int
	name  i18n.Message
	glyph string
}{
	{episodeTab, episodeText, "document"},
	{coverTab, coverTagsText, "cover"},
	{videoTab, previewText, "play"},
	{notesTab, showNotesText, "edit"},
	{descriptionTab, videoDescriptionText, "video"},
}

// Keep view navigation quieter than the workspace selection. The native
// button owns the text, icon, input and state key, including SetPressed.
type exportView struct {
	bw.Button
	selected bool
}

func (v *exportView) Draw(c *guigui.Context, b *guigui.WidgetBounds, dst *ebiten.Image) {
	radius := bw.RoundedCornerRadius(c)
	if v.selected {
		basicwidgetdraw.DrawRoundedRect(c, dst, b.Bounds(), theme.sync.wash, radius)
	} else if b.IsHitAtCursor() && c.IsEnabled(v) {
		basicwidgetdraw.DrawRoundedRect(c, dst, b.Bounds(), theme.raised, radius)
	}
	if c.IsFocused(v) {
		basicwidgetdraw.DrawRoundedRectBorder(c, dst, b.Bounds(), theme.sync.fill, theme.sync.fill, radius, 1, basicwidgetdraw.RoundedRectBorderTypeRegular)
	}
}

func (r *studio) buildExportViews(c *guigui.Context, a *guigui.ChildAdder) {
	p := &r.exportPanel
	for i, item := range exportDestinations {
		b := &r.exportViews[i]
		a.AddWidget(b)
		progress := r.exporting != nil && item.tab == videoTab
		if progress {
			item.glyph = "waveform"
			item.name = i18n.Message{
				ID:          "progress",
				Description: "The page that shows the progress of an export.",
				Other:       "Progress",
			}
		}
		b.SetText(locale.Say(item.name))
		if r.compact {
			b.SetIcon(nil)
		} else {
			b.SetIcon(icon(c, item.glyph, nil))
		}
		b.selected = !p.progress && !p.browser.open && p.preview.tab == item.tab
		if progress {
			b.selected = p.progress
		}
		b.SetPressed(b.selected)
		b.OnDown(func(*guigui.Context) {
			if progress {
				r.switchWorkspace(exportingMix)
				return
			}
			p.selectView(item.tab)
		})
		c.SetEnabled(b, p.browser.plan == nil && p.browser.deleting == nil &&
			(r.exporting == nil || progress || item.tab == episodeTab || item.tab == notesTab || item.tab == descriptionTab))
	}
}

func (r *studio) layoutExportViews(c *guigui.Context, l *guigui.ChildLayouter, bar image.Rectangle) {
	u := bw.UnitSize(c)
	gap := u / 8
	var widths [len(exportDestinations)]int
	total := u/2 - gap
	for i := range exportDestinations {
		widths[i] = r.exportViews[i].Measure(c, guigui.Constraints{}).X
		total += widths[i] + gap
	}
	x := bar.Min.X + max(0, (bar.Dx()-total)/2)
	excess := max(0, total-bar.Dx())
	for i, w := range widths {
		if exportDestinations[i].tab == notesTab {
			d := x + (u/2-gap)/2
			r.publicationDivider = image.Rect(d, bar.Min.Y+u/5, d+max(1, u/24), bar.Max.Y-u/5)
			x += u / 2
		}
		shrink := (excess + len(widths) - 1 - i) / (len(widths) - i)
		excess -= shrink
		w -= shrink
		l.LayoutWidget(&r.exportViews[i], image.Rect(x, bar.Min.Y, x+w, bar.Max.Y))
		x += w + gap
	}
}

func (p *exportPanel) selectView(tab int) {
	p.preview.stop()
	p.root.showPanel.video.stop()
	p.stopCopy()
	p.preview.tab = tab
	p.progress, p.browser.open = false, false
	p.root.notice = ""
	p.root.workspaceInput[exportingMix] = nil
}

func (r *studio) openEpisode() {
	r.switchWorkspace(exportingMix)
	r.exportPanel.selectView(episodeTab)
}

func (r *studio) switchWorkspace(mode editorMode) {
	if mode == r.mode {
		if mode == exportingMix && r.exporting != nil {
			r.showPanel.video.stop()
			r.exportPanel.progress = true
		}
		return
	}
	switch r.mode {
	case arrangingMusic:
		r.musicPanel.chapter.CommitWithCurrentInputValue()
		r.stopMusicPreview()
		r.musicPanel.dragging = false
	case exportingMix:
		r.showPanel.video.stop()
		r.exportPanel.stopCopy()
		r.exportPanel.preview.stop()
	case editing:
		r.player.Pause()
		r.playing = false
		r.mixEnd, r.previewEnd, r.previewing = 0, 0, nil
	}
	r.mode = mode
	r.resumeInput = true
	r.notice = ""
	switch mode {
	case editing:
		r.resetText = true
	case arrangingMusic:
		r.musicPanel.clip = nil // Recheck the file when the panel reopens.
	case exportingMix:
		r.exportPanel.open()
	}
}

// A toolbar click takes focus before its handler runs. Remember the previous
// field in Tick and return to it once the new widget tree is ready.
func (r *studio) rememberInput(c *guigui.Context) {
	if r.resumeInput {
		r.resumeInput = false
		if field := r.workspaceInput[r.mode]; field != nil {
			c.SetFocused(field, true)
		}
		return
	}
	var field *bw.TextInput
	switch r.mode {
	case arrangingMusic:
		if c.IsFocusedOrHasFocusedDescendant(&r.musicPanel.chapter) {
			field = &r.musicPanel.chapter
		}
	case exportingMix:
		field = r.showPanel.focusedInput(c)
		if c.IsFocusedOrHasFocusedDescendant(&r.exportPanel.folder) {
			field = &r.exportPanel.folder
		}
	}
	r.workspaceInput[r.mode] = field
}

func (r *studio) showMusic() { r.switchWorkspace(arrangingMusic) }

func (r *studio) closePanel() { r.switchWorkspace(editing) }

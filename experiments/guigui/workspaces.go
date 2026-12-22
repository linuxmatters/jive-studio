package desktop

import (
	"image"
	"path/filepath"
	"slices"

	"github.com/guigui-gui/guigui"
	bw "github.com/guigui-gui/guigui/basicwidget"
	"github.com/guigui-gui/guigui/basicwidget/basicwidgetdraw"
	"github.com/hajimehoshi/ebiten/v2"
)

func (r *studio) projectFilename() string {
	if r.session == nil {
		return ""
	}
	if path := r.session.ProjectPath(); path != "" {
		return filepath.Base(path)
	}
	return r.session.Title + " (unsaved)"
}

func (r *studio) buildToolbar(c *guigui.Context, a *guigui.ChildAdder, mod string) {
	if name := r.projectFilename(); name != r.windowTitle {
		r.windowTitle = name
		c.SetWindowTitle(name + " | Jive Studio")
	}
	a.AddWidget(&r.workspaces)
	r.workspaces.SetItems([]bw.SegmentedControlItem[editorMode]{
		{Text: "Show", Value: editingShow},
		{Text: "Edit", Value: editing},
		{Text: "Order", Value: arrangingMusic},
		{Text: "Export", Value: exportingMix},
	})
	r.workspaces.SelectItemByValue(r.mode)
	r.workspaces.OnItemSelected(func(_ *guigui.Context, index int) {
		item, _ := r.workspaces.ItemByIndex(index)
		r.switchWorkspace(item.Value)
	})
	r.save.add(c, a, "save", "Save", "Save project  "+mod+"S", r.session != nil, r.saveProject)
	if r.mode == editing || r.mode == arrangingMusic {
		r.undo.add(c, a, "undo", "", "Undo  "+mod+"Z", r.canRestore(r.editUndo), func() { r.history(false) })
		r.redo.add(c, a, "redo", "", "Redo  "+mod+"Shift+Z", r.canRestore(r.editRedo), func() { r.history(true) })
	}
	switch r.mode {
	case arrangingMusic:
		p := &r.musicPanel
		glyph := "play"
		if r.playing {
			glyph = "pause"
		}
		r.restart.add(c, a, "previous", "", "Restart transition", p.previewAvailable(), p.restartPreview)
		r.transition.add(c, a, glyph, p.previewLabel(), "Hear this transition with speech  Enter", p.previewAvailable(), p.togglePreview)
		r.transition.button.SetTintColor(voices[0])
	case exportingMix:
		r.buildExportViews(c, a)
	}
}

func (r *studio) layoutToolbar(c *guigui.Context, l *guigui.ChildLayouter, bar image.Rectangle) {
	u, size := bw.UnitSize(c), bar.Dy()
	margin, gap, x := u/2, u/4, 2*u
	tabs, save, step := 17*u/2, 3*u, u
	mute, cut := 9*u/2, 5*u
	if r.compact {
		margin, gap, x = u/4, u/8, u/4
		tabs, save, step = 31*u/4, 5*u/2, 3*u/4
		mute, cut = 11*u/3, 4*u
	}
	box := func(x, width int) image.Rectangle {
		return image.Rect(x, 0, x+width, size).Add(bar.Min)
	}
	l.LayoutWidget(&r.workspaces, box(x, tabs))
	x += tabs + margin
	r.save.place(l, box(x, save))
	x += save + margin
	end := bar.Dx() - margin
	switch r.mode {
	case editingShow:
		return
	case exportingMix:
		r.layoutExportViews(c, l, box(x, end-x))
		return
	}
	history := 2*size + gap + margin
	transport := 4*size + 3*gap + 2*step + 4*u
	if r.mode == arrangingMusic {
		transport = size + gap + 11*u/2
	}
	x = max(x, (bar.Dx()-history-transport)/2)
	r.undo.place(l, box(x, size))
	r.redo.place(l, box(x+size+gap, size))
	x += history
	if r.mode == arrangingMusic {
		r.restart.place(l, box(x, size))
		r.transition.place(l, box(x+size+gap, 11*u/2))
		return
	}
	for i, t := range []*tool{&r.beginning, &r.previous, &r.play, &r.next} {
		t.place(l, box(x+i*(size+gap), size))
	}
	x += 4*size + 3*gap
	// Keep both counts labelled without taking a line from the transcript.
	height := 7 * u / 8
	for i, n := range []*navigator{&r.markerNav, &r.segmentNav} {
		y := bar.Min.Y + size/2 + u/12 + (i-1)*height
		row := image.Rect(bar.Min.X+x, y, bar.Min.X+x+step, y+height)
		n.placeStep(l, 0, row)
		l.LayoutWidget(&n.count, image.Rect(row.Max.X, y, row.Max.X+4*u, y+height))
		n.placeStep(l, 1, row.Add(image.Pt(step+4*u, 0)))
	}
	// Reserve space for both longer overlap labels even with no selection.
	x += 2*step + 4*u + margin
	r.mute.place(l, box(x, mute))
	r.cut.place(l, box(x+mute+gap, cut))
}

const (
	episodeTab = videoTab + 1 + iota
	notesTab
	descriptionTab
)

var exportDestinations = [...]struct {
	tab         int
	name, glyph string
}{
	{episodeTab, "Episode", "document"},
	{coverTab, "Cover & tags", "cover"},
	{thumbnailTab, "Thumbnail", "thumbnail"},
	{videoTab, "Preview", "play"},
	{notesTab, "Show Notes", "edit"},
	{descriptionTab, "Video Description", "video"},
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
		basicwidgetdraw.DrawRoundedRect(c, dst, b.Bounds(), rgb(0x304668), radius)
	} else if b.IsHitAtCursor() && c.IsEnabled(v) {
		basicwidgetdraw.DrawRoundedRect(c, dst, b.Bounds(), line, radius)
	}
	if c.IsFocused(v) {
		basicwidgetdraw.DrawRoundedRectBorder(c, dst, b.Bounds(), syncColour, syncColour, radius, 1, basicwidgetdraw.RoundedRectBorderTypeRegular)
	}
}

func (r *studio) buildExportViews(c *guigui.Context, a *guigui.ChildAdder) {
	p := &r.exportPanel
	a.AddWidget(&r.publicationDivider)
	r.publicationDivider.SetTintColor(subtle)
	for i, item := range exportDestinations {
		if item.tab == thumbnailTab && !slices.Contains(p.details.Outputs, ".mp4") {
			continue
		}
		b := &r.exportViews[i]
		a.AddWidget(b)
		progress := r.exporting != nil && item.tab == videoTab
		if progress {
			item.name, item.glyph = "Progress", "waveform"
		}
		b.SetText(item.name)
		if r.compact {
			b.SetIcon(nil)
		} else {
			b.SetIcon(icon(c, item.glyph))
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
	for i, item := range exportDestinations {
		if item.tab == thumbnailTab && !slices.Contains(r.exportPanel.details.Outputs, ".mp4") {
			continue
		}
		widths[i] = r.exportViews[i].Measure(c, guigui.Constraints{}).X
		total += widths[i] + gap
	}
	x := bar.Min.X + max(0, (bar.Dx()-total)/2)
	excess := max(0, total-bar.Dx())
	for i, w := range widths {
		if w == 0 {
			continue
		}
		if exportDestinations[i].tab == notesTab {
			d := x + (u/2-gap)/2
			l.LayoutWidget(&r.publicationDivider, image.Rect(d, bar.Min.Y+u/5, d+max(1, u/24), bar.Max.Y-u/5))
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

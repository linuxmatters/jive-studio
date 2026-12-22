package desktop

import (
	"image"

	"github.com/guigui-gui/guigui"
	bw "github.com/guigui-gui/guigui/basicwidget"
)

func (r *studio) buildToolbar(c *guigui.Context, a *guigui.ChildAdder, mod string) {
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
	a.AddWidget(&r.episode)
	a.AddWidget(&r.projectTip)
	if r.session == nil {
		label(&r.episode, "No project", subtle, 0.93, false)
	} else {
		label(&r.episode, r.session.Title, ink, 1.04, true)
		r.projectTip.SetText(r.session.Title)
	}
	r.episode.SetHorizontalAlign(bw.HorizontalAlignEnd)
	r.episode.SetEllipsisString("…")
	r.save.add(c, a, "save", "Save", "Save project  "+mod+"S", true, r.saveProject)
	if r.mode == editing || r.mode == arrangingMusic {
		r.undo.add(c, a, "undo", "", "Undo  "+mod+"Z", r.canRestore(r.editUndo), func() { r.history(false) })
		r.redo.add(c, a, "redo", "", "Redo  "+mod+"Shift+Z", r.canRestore(r.editRedo), func() { r.history(true) })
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
	end := bar.Dx() - margin
	if r.mode == editing || r.mode == arrangingMusic {
		history := 2*size + gap + margin
		// Centre playback and navigation together. Keep the full width of
		// both overlap actions even when they have the shorter idle labels.
		transport := 4*size + 3*gap + 2*step + 4*u
		limit := end - margin - 3*u - history - transport - mute - cut - 2*gap - save
		x = max(x, min(limit, (bar.Dx()-transport)/2-history))
		r.undo.place(l, box(x, size))
		r.redo.place(l, box(x+size+gap, size))
		x += history
		if r.mode == arrangingMusic {
			l.LayoutWidget(&r.title, box(x, 6*u))
			x += 6 * u
		} else {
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
			x += 2*step + 4*u
			r.mute.place(l, box(x, mute))
			r.cut.place(l, box(x+mute+gap, cut))
			x += mute + cut + 2*gap
			r.save.place(l, box(x, save))
			x += save
		}
	}
	if r.mode != editing {
		r.save.place(l, box(end-save, save))
		end -= save + margin
	}
	title := box(x+margin, max(0, end-x-margin))
	l.LayoutWidget(&r.episode, title)
	l.LayoutWidget(&r.projectTip, title)
}

func (r *studio) switchWorkspace(mode editorMode) {
	if mode == r.mode {
		return
	}
	switch r.mode {
	case editingShow:
		r.showPanel.video.stop()
	case arrangingMusic:
		r.musicPanel.chapter.CommitWithCurrentInputValue()
		r.stopMusicPreview()
		r.musicPanel.dragging = false
	case exportingMix:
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
	case editingShow:
		field = r.showPanel.focusedInput(c)
	case arrangingMusic:
		if c.IsFocusedOrHasFocusedDescendant(&r.musicPanel.chapter) {
			field = &r.musicPanel.chapter
		}
	case exportingMix:
		if c.IsFocusedOrHasFocusedDescendant(&r.exportPanel.folder) {
			field = &r.exportPanel.folder
		}
	}
	r.workspaceInput[r.mode] = field
}

func (r *studio) showMusic() { r.switchWorkspace(arrangingMusic) }

func (r *studio) closePanel() { r.switchWorkspace(editing) }

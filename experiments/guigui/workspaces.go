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
	r.save.add(c, a, "", "Save", "Save project  "+mod+"S", true, r.saveProject)
	if r.mode == editing || r.mode == arrangingMusic {
		r.undo.add(c, a, "undo", "", "Undo  "+mod+"Z", r.canRestore(r.editUndo), func() { r.history(false) })
		r.redo.add(c, a, "redo", "", "Redo  "+mod+"Shift+Z", r.canRestore(r.editRedo), func() { r.history(true) })
	}
}

func (r *studio) layoutToolbar(c *guigui.Context, l *guigui.ChildLayouter, bar image.Rectangle) {
	u, size := bw.UnitSize(c), bar.Dy()
	margin, gap, x := u/2, u/4, 2*u
	tabs, save, count := 17*u/2, 5*u/2, 4*u
	mute, cut := 9*u/2, 5*u
	if r.compact {
		margin, gap, x = u/3, u/6, u/3
		tabs, save, count = 8*u, 2*u, 2*u
		mute, cut = 15*u/4, 4*u
	}
	box := func(x, width int) image.Rectangle {
		return image.Rect(x, 0, x+width, size).Add(bar.Min)
	}
	l.LayoutWidget(&r.workspaces, box(x, tabs))
	x += tabs + margin
	end := bar.Dx() - margin - save
	r.save.place(l, box(end, save))
	if r.mode == editing || r.mode == arrangingMusic {
		history := 2*size + gap + margin
		// Centre playback and markers together. Keep the full width of
		// both overlap actions even when they have the shorter idle labels.
		transport := 6*size + 3*gap + count
		limit := end - 2*margin - 3*u - history - transport - mute - gap - cut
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
			for i := range r.steps {
				step := box(x+i*(size+count), size)
				l.LayoutWidget(&r.steps[i], step)
				l.LayoutWidget(&r.stepTips[i], step)
			}
			l.LayoutWidget(&r.markerCount, box(x+size, count))
			x += 2*size + count
			r.mute.place(l, box(x, mute))
			r.cut.place(l, box(x+mute+gap, cut))
			x += mute + gap + cut
		}
	}
	title := box(x+margin, end-x-2*margin)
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

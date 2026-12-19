package main

import (
	"fmt"
	"image"
	"image/color"

	"github.com/guigui-gui/guigui"
	bw "github.com/guigui-gui/guigui/basicwidget"
	"github.com/hajimehoshi/ebiten/v2"
	"github.com/hajimehoshi/ebiten/v2/vector"
)

type row struct {
	guigui.DefaultWidget
	name, stamp       bw.Text
	cue, action, next tool
	gap               tool
	overlap           bool
	strip             waveform
	bounds            image.Rectangle
	indices           []int
	current           int
}

type transcript struct {
	guigui.DefaultWidget
	*editor
	vertical   bool
	now        int
	rows       guigui.WidgetSlice[*row]
	speech     bw.Text
	textBounds image.Rectangle
	visible    image.Rectangle
}

func (p *transcript) Build(c *guigui.Context, a *guigui.ChildAdder) error {
	a.AddWidget(&p.speech)
	t := &p.speech
	t.SetEditable(true)
	t.SetSelectable(true)
	t.SetMultiline(true)
	t.SetWrapMode(bw.WrapModeNormal)
	t.SetSelectionVisibleWhenUnfocused(true)
	t.SetCaretBlinking(false)
	u := bw.UnitSize(c)
	t.SetFontSize(float64(u) * 0.67)
	t.SetLineHeight(float64(2 * u))
	var style bw.TextStyle
	style.SetColor(ink)
	t.SetBaseStyle(&style)
	if p.resetText || t.Value() != p.text {
		if t.Value() != p.text {
			t.ForceSetValue(p.text)
		}
		t.SetSelection(p.from, p.to)
		c.SetFocused(t, true)
		p.resetText = false
	}
	t.OnValueChanged(func(_ *guigui.Context, value string, _ bool) {
		a, b := t.Selection()
		p.correct(value, a, b)
	})
	// The application history includes both speech edits and typing.
	t.OnHandleButtonInput(func(*guigui.Context, *guigui.WidgetBounds) guigui.HandleInputResult {
		shift := ebiten.IsKeyPressed(ebiten.KeyShift)
		held := ebiten.IsKeyPressed
		paste := (held(ebiten.KeyControl) || held(ebiten.KeyMeta)) && held(ebiten.KeyV) || shift && held(ebiten.KeyInsert)
		history := commandKey() && (held(ebiten.KeyZ) || held(ebiten.KeyY))
		audioCut := commandKey() && shift && held(ebiten.KeyX)
		jump := transportModifier() && (held(ebiten.KeyArrowLeft) || held(ebiten.KeyArrowRight) || held(ebiten.KeyHome))
		if paste || history || audioCut || jump || held(ebiten.KeyEnter) || held(ebiten.KeyNumpadEnter) {
			return guigui.HandleInputByWidget(t)
		}
		return guigui.HandleInputResult{}
	})
	var styles bw.TextStyles
	selection, _, _, _ := p.selectedAudio()
	p.rows.SetLen(len(p.turns))
	for i, r := range p.rows.All() {
		turn := p.turns[i]
		if turn.Speaker >= 0 {
			a.AddWidget(&r.name)
			label(&r.name, names[turn.Speaker], voices[turn.Speaker], 1.1, true)
		} else {
			p.pauseTool(c, a, r, turn)
		}
		a.AddWidget(&r.stamp)
		stamp := clock(p.player.OutputTime(turn.start()))
		active := i == p.currentRow
		clr := subtle
		if active {
			clr = stampColour(turn)
		}
		label(&r.stamp, stamp, clr, 0.93, active)
		r.stamp.SetHorizontalAlign(bw.HorizontalAlignCenter)
		r.stamp.SetHotspotRanges([]bw.TextRange{{EndInBytes: len(stamp)}})
		r.stamp.OnHotspotDown(func(*guigui.Context, bw.TextRange) { p.seekStamp(i) })
		r.overlap = p.styleWords(&styles, i, selection)

		prevCount := len(r.indices)
		r.indices = r.indices[:0]
		for j, m := range p.markers {
			if m.row != i {
				continue
			}
			if !m.applied && (m.title == "Overlap" && !r.overlap || m.title == "Pause" && p.duration(m.edit) < m.End-m.Start) {
				continue
			}
			r.indices = append(r.indices, j)
		}
		if len(r.indices) > 0 {
			if len(r.indices) > prevCount {
				r.current = len(r.indices) - 1
			}
			p.markerTools(c, a, r)
		} else if turn.Speaker >= 0 && p.rowStart(i) == p.rowEnd(i) {
			r.cue.add(c, a, "play", "Play audio", "Play this turn without transcript text", true, func() {
				p.playFrom(turn.start())
			})
		}
		if p.vertical {
			a.AddWidget(&r.strip)
			r.strip.editor = p.editor
			r.strip.vertical = true
			r.strip.now = p.now
			r.strip.start = turn.start()
			if i == 0 {
				r.strip.start = 0
			}
			r.strip.end = p.length
			if i+1 < len(p.turns) {
				r.strip.end = p.turns[i+1].start()
			}
		}
	}
	t.SetOverrideStyles(&styles, false)
	return nil
}

func (p *transcript) styleWords(styles *bw.TextStyles, i int, selection edit) bool {
	turn := p.turns[i]
	overlap := false
	for j, w := range turn.Words {
		s := p.spans[i][j]
		if s.start == s.end {
			continue
		}

		if p.overlapping(i, w) {
			overlap = true
			styles.SetUnderlineInRange(s.start, s.end, true)
			styles.SetColorInRange(s.start, s.end, amber)
		}
		hit := p.audible(i, max(selection.Start, w.Start), min(selection.End, w.End))
		switch {
		case !p.audible(i, w.Start, w.End):
			cut := p.duration(edit{w.Start, w.End, turn.Speaker}) == 0
			styles.SetColorInRange(s.start, s.end, rgb(0x929baa))
			styles.SetStrikethroughInRange(s.start, s.end, cut)
			styles.SetItalicInRange(s.start, s.end, !cut)
		case hit && p.window.end > p.window.start:
			styles.SetBackgroundColorInRange(s.start, s.end, rgb(0x275794))
			styles.SetColorInRange(s.start, s.end, ink)
		case hit && (s.end <= p.from || s.start >= p.to):
			styles.SetBackgroundColorInRange(s.start, s.end, rgb(0x714029))
			styles.SetColorInRange(s.start, s.end, ink)
		case p.now >= w.Start && p.now < w.End && p.player.Playing() && p.audible(i, p.now, p.now+1) && (s.end <= p.from || s.start >= p.to || p.from == p.to):
			styles.SetBackgroundColorInRange(s.start, s.end, voices[turn.Speaker])
			styles.SetColorInRange(s.start, s.end, paper)
		}
	}
	return overlap
}

var amber = rgb(0xf4c983)

func stampColour(t turn) color.RGBA {
	if t.Speaker < 0 {
		return ink
	}
	return voices[t.Speaker]
}

func (p *transcript) pauseTool(c *guigui.Context, a *guigui.ChildAdder, r *row, t turn) {
	duration := p.player.OutputTime(t.end()) - p.player.OutputTime(t.start())
	text := fmt.Sprintf("Pause   %.1f s", float64(duration)/playbackRate)
	if duration < t.end()-t.start() {
		text = fmt.Sprintf("Pause   %.1f s → %.1f s", float64(t.end()-t.start())/playbackRate, float64(duration)/playbackRate)
	}
	r.gap.add(c, a, "", text, "Select this pause on all tracks", true, func() {
		p.selectTime(t.start(), t.end(), -1)
	})
	if p.window.start < t.end() && p.window.end > t.start() {
		r.gap.button.SetTintColor(rgb(0x86bbff))
	} else {
		r.gap.button.SetTintColor(nil)
	}
}

func (p *transcript) WriteStateKey(_ *guigui.Context, k *guigui.StateKeyWriter) {
	k.WriteInt(p.generation)
	k.WriteString(p.text)
	k.WriteBool(p.vertical)
	k.WriteInt(p.currentRow)
	k.WriteInt(p.from)
	k.WriteInt(p.to)
}

func (p *transcript) Draw(c *guigui.Context, b *guigui.WidgetBounds, dst *ebiten.Image) {
	u := bw.UnitSize(c)
	x := p.textBounds.Min.X - u/2
	// Keep the insertion point visible at the left edge and after a
	// preview, even when Guigui does not draw its own caret.
	if p.from == p.to {
		top, bottom, ok := p.speech.CaretPositionAtTextIndexInBytes(c, p.from)
		if ok {
			width := max(2, u/11)
			vector.FillRect(dst, float32(top.X-width), float32(top.Y), float32(width), float32(bottom.Y-top.Y), ink, false)
		}
	}
	for i, r := range p.rows.All() {
		box := r.bounds.Add(b.Bounds().Min)
		if i == p.currentRow {
			clr := stampColour(p.turns[i])
			left, top := p.textBounds.Min.X-11*u/2, box.Min.Y+u/2
			vector.FillRect(dst, float32(left), float32(top), float32(5*u/2), float32(u), color.NRGBA{clr.R, clr.G, clr.B, 40}, false)
			vector.FillRect(dst, float32(left), float32(top), float32(max(2, u/10)), float32(u), clr, false)
		}
		if p.turns[i].Speaker < 0 {
			left := p.textBounds.Min.X + 19*u/2
			vector.FillRect(dst, float32(left), float32(box.Min.Y+u), float32(max(0, p.textBounds.Max.X-left)), 1, line, false)
		}
		if !r.overlap {
			continue
		}
		top, bottom := box.Min.Y, box.Max.Y
		if i == 0 || !p.rows.At(i-1).overlap {
			top += u / 2
			vector.FillRect(dst, float32(x), float32(top), float32(u/4), 2, amber, false)
		}
		if i+1 == len(p.turns) || !p.rows.At(i+1).overlap {
			bottom -= u / 2
			vector.FillRect(dst, float32(x), float32(bottom-2), float32(u/4), 2, amber, false)
		}
		vector.FillRect(dst, float32(x), float32(top), 2, float32(bottom-top), amber, false)
	}
}

func (p *transcript) rowEnd(i int) int {
	if i+1 < len(p.turns) {
		return p.rowStart(i+1) - 1
	}
	return len(p.text)
}

func (p *transcript) markerTools(c *guigui.Context, a *guigui.ChildAdder, r *row) {
	r.current = min(r.current, len(r.indices)-1)
	i := r.indices[r.current]
	m := p.markers[i]
	title := m.title
	if title == "" {
		title = "Audio cut"
		if m.Speaker >= 0 {
			title = "Muted"
		}
	}
	if m.applied && m.Speaker >= 0 {
		title = "Muted " + names[m.Speaker]
	}
	glyph, tip := "play", "Play this passage in context"
	if p.previewing == &p.markers[i] {
		if p.player.Playing() {
			glyph, tip = "pause", "Pause this preview"
		} else {
			tip = "Resume this preview"
		}
	}
	r.cue.add(c, a, glyph, title, tip, true, func() { p.preview(&p.markers[i]) })
	if p.turns[m.row].Speaker < 0 {
		r.cue.button.SetText("")
	} else {
		r.cue.button.SetTintColor(voices[p.turns[m.row].Speaker])
	}
	glyph, action, description := "restore", "Restore", "Restore just this edit"
	if !m.applied {
		glyph, action, description = "cut", "Cut", "Cut across all tracks"
		if m.title == "Pause" {
			glyph, action, description = "cut", "Shorten", "Remove the middle of the pause"
		}
		if m.Speaker >= 0 {
			glyph, action, description = "mute", "Mute "+names[m.Speaker], "Silence this voice without removing time"
		}
	}
	r.action.add(c, a, glyph, action, description, true, func() { p.toggleMarker(i) })
	if len(r.indices) > 1 {
		r.next.add(c, a, "", fmt.Sprintf("%d/%d", r.current+1, len(r.indices)), "Next edit in this turn", true, func() {
			r.current = (r.current + 1) % len(r.indices)
		})
	}
}

func (p *transcript) textRect(c *guigui.Context, width int) image.Rectangle {
	u := bw.UnitSize(c)
	x := max(u, (width-41*u)/2)
	left := x + 11*u/2
	if p.vertical {
		left += 7 * u / 2
	}
	right := width - x - 10*u
	for _, r := range p.rows.All() {
		if len(r.indices) > 1 {
			right -= 2 * u
			break
		}
	}
	h := p.speech.Measure(c, guigui.FixedWidthConstraints(right-left)).Y
	return image.Rect(left, u/3, right, u/3+h)
}

func (p *transcript) Measure(c *guigui.Context, constraints guigui.Constraints) image.Point {
	width, _ := constraints.FixedWidth()
	return image.Pt(width, p.textRect(c, width).Max.Y+bw.UnitSize(c)/3)
}

func (p *transcript) Layout(c *guigui.Context, b *guigui.WidgetBounds, l *guigui.ChildLayouter) {
	u := bw.UnitSize(c)
	width := b.Bounds().Dx()
	x := max(u, (width-41*u)/2)
	right := width - x
	left := x
	if p.vertical {
		left += 7 * u / 2
	}
	tr := p.textRect(c, width)
	origin := b.Bounds().Min
	p.textBounds = tr.Add(origin)
	p.visible = b.VisibleBounds()
	l.LayoutWidget(&p.speech, p.textBounds)

	// Ask the same widget that draws the words how they wrapped.
	y := tr.Min.Y
	for i, r := range p.rows.All() {
		start, end := p.rowStart(i), p.rowEnd(i)
		boxes := p.speech.AppendBoundsOfTextRange(nil, c, p.textBounds, start, end)
		h := max(1, len(boxes)) * 2 * u
		r.bounds = image.Rect(x, y, right, y+h)
		place := func(x, w int) image.Rectangle {
			return image.Rect(x, y, x+w, y+2*u).Add(origin)
		}
		l.LayoutWidget(&r.stamp, place(left, 5*u/2))
		gap := p.turns[i].Speaker < 0
		if !gap {
			l.LayoutWidget(&r.name, place(left+3*u, 2*u))
		}
		if p.vertical {
			l.LayoutWidget(&r.strip, image.Rect(x, y, x+3*u, y+h).Add(origin))
		}
		box := func(x, w int) image.Rectangle {
			return image.Rect(x, y+2*u/5, x+w, y+8*u/5).Add(origin)
		}
		if gap {
			r.gap.place(l, box(tr.Min.X, 9*u))
		}
		if len(r.indices) > 0 {
			if gap {
				r.cue.place(l, box(right-6*u, 5*u/4))
			} else {
				r.cue.place(l, box(right-19*u/2, 19*u/4))
			}
			r.action.place(l, box(right-9*u/2, 9*u/2))
			if len(r.indices) > 1 {
				r.next.place(l, box(right-23*u/2, 7*u/4))
			}
		} else if !gap && p.rowStart(i) == p.rowEnd(i) {
			r.cue.place(l, box(right-4*u, 4*u))
		}
		y += h
	}
}

func (p *transcript) revealCaret(c *guigui.Context, panel *bw.Panel) {
	top, bottom, ok := p.speech.CaretPositionAtTextIndexInBytes(c, p.to)
	if !ok {
		return
	}
	y := top.Y - p.textBounds.Min.Y + bw.UnitSize(c)/3
	panel.EnsureRectangleVisible(image.Rect(0, y, 1, y+bottom.Y-top.Y))
}

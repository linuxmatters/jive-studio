package main

import (
	"image"
	"image/color"

	"github.com/guigui-gui/guigui"
	bw "github.com/guigui-gui/guigui/basicwidget"
	"github.com/hajimehoshi/ebiten/v2"
	"github.com/hajimehoshi/ebiten/v2/vector"
)

// A vertical strip covers one row, up to the start of the next turn.
// The horizontal overview always spans the edited conversation.
type waveform struct {
	guigui.DefaultWidget
	*editor
	vertical        bool
	start, end, now int
	rect            image.Rectangle
	hover           int // Pixel along the time axis, or -1 outside the waveform.
}

func (w *waveform) WriteStateKey(_ *guigui.Context, k *guigui.StateKeyWriter) {
	k.WriteBool(w.vertical)
	k.WriteInt(w.start)
	k.WriteInt(w.end)
	k.WriteInt(w.now)
	k.WriteInt(w.generation)
	k.WriteInt(w.from)
	k.WriteInt(w.to)
	k.WriteInt(w.window.start)
	k.WriteInt(w.window.end)
}

func (w *waveform) extent() (int, int) {
	if w.vertical {
		return w.player.OutputTime(w.start), w.player.OutputTime(w.end)
	}
	return 0, w.player.OutputTime(w.length)
}

func (w *waveform) Layout(_ *guigui.Context, b *guigui.WidgetBounds, _ *guigui.ChildLayouter) {
	w.rect = b.Bounds()
}

func (w *waveform) sample(cursor image.Point) (int, int) {
	p := cursor.Sub(w.rect.Min)
	size := w.rect.Size()
	if w.vertical {
		p.X, p.Y = p.Y, p.X
		size.X, size.Y = size.Y, size.X
	}
	start, end := w.extent()
	offset := max(0, min(p.X, size.X-1))
	out := start + (end-start)*offset/max(1, size.X-1)
	return w.player.SourceTime(out), 3 * p.Y / max(1, size.Y)
}

func (w *waveform) Tick(_ *guigui.Context, b *guigui.WidgetBounds) error {
	hover := -1
	if b.IsHitAtCursor() {
		p := image.Pt(ebiten.CursorPosition()).Sub(w.rect.Min)
		hover = p.X
		if w.vertical {
			hover = p.Y
		}
	}
	if hover != w.hover {
		w.hover = hover
		guigui.RequestRedraw(w)
	}
	return nil
}

func (w *waveform) Draw(c *guigui.Context, b *guigui.WidgetBounds, dst *ebiten.Image) {
	rect := b.Bounds()
	size, span := rect.Dx(), rect.Dy()
	if w.vertical {
		size, span = span, size
	}
	fill := func(x, y, width, height int, clr color.Color) {
		if w.vertical {
			x, y, width, height = y, x, height, width
		}
		vector.FillRect(dst, float32(rect.Min.X+x), float32(rect.Min.Y+y), float32(width), float32(height), clr, false)
	}
	start, end := w.extent()
	if start >= end {
		return
	}
	pos := func(sample int) int { return (w.player.OutputTime(sample) - start) * (size - 1) / (end - start) }
	u := bw.UnitSize(c)
	if a, row, _, _ := w.selectedAudio(); row >= 0 {
		x, z := max(0, pos(a.Start)), min(size, pos(a.End))
		if z > x {
			fill(x, 0, z-x, span, rgb(0x31435c))
		}
	}
	step := max(2, u/12)
	for i, peaks := range w.player.peaks {
		middle := (2*i + 1) * span / 6
		fill(0, middle, size, 1, line)
		for x := 0; x < size; x += step {
			from := (start + x*(end-start)/size) / peakBlock
			to := (start + min(size, x+step)*(end-start)/size + peakBlock - 1) / peakBlock
			peak := float32(0)
			for _, a := range peaks[from:to] {
				peak = max(peak, a)
			}
			if peak < 0.003 {
				continue
			}
			h := max(1, min(span/6-1, int(peak*float32(span)/3)))
			fill(x, middle-h, step-1, h*2, voices[i])
		}
	}
	if w.hover >= 0 {
		fill(w.hover, 0, 1, span, color.NRGBA{ink.R, ink.G, ink.B, 96})
	}
	if now := w.player.OutputTime(w.now); now >= start && (now < end || w.now == w.length && w.end == w.length) {
		fill(min(pos(w.now), size-2), 0, 2, span, ink)
	}
}

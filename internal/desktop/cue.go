package desktop

import (
	"fmt"
	"image"
	"image/color"
	"slices"

	"github.com/guigui-gui/guigui"
	bw "github.com/guigui-gui/guigui/basicwidget"
	"github.com/hajimehoshi/ebiten/v2"
	"github.com/hajimehoshi/ebiten/v2/vector"
	"github.com/linuxmatters/jive-studio/internal/locale"
	"github.com/linuxmatters/jive-studio/internal/media"
	"github.com/nicksnyder/go-i18n/v2/i18n"
)

// Order includes the surrounding speech. A profile shows just the clip.
// Both rulers use the start of the selected clip as zero.
type cueRuler struct {
	guigui.DefaultWidget
	ticks          guigui.WidgetSlice[*bw.Text]
	from, to, step int
}

func (r *cueRuler) build(a *guigui.ChildAdder, from, to, rate int) {
	a.AddWidget(r)
	r.from, r.to, r.step = from, to, rate
	for 10*r.step < to-from {
		r.step *= 2
	}
	r.ticks.SetLen((to / r.step) - (from / r.step) + 1)
	for i, t := range r.ticks.All() {
		second := (from/r.step + i) * r.step / rate
		if second == 0 {
			label(t, locale.Say(i18n.Message{ID: "clip-start", Other: "Clip start"}), theme.music.text, .94, false)
		} else {
			label(t, locale.Say(i18n.Message{
				ID:          "seconds-from-start",
				Description: "A distance on a time line, such as +2 s.",
				Other:       "{{.Seconds}} s",
			}, locale.With{"Seconds": fmt.Sprintf("%+d", second)}), theme.subtle, .94, false)
		}
		t.SetHorizontalAlign(bw.HorizontalAlignCenter)
	}
}

func (r *cueRuler) Build(c *guigui.Context, a *guigui.ChildAdder) error {
	c.SetPassthrough(r, true)
	for _, t := range r.ticks.All() {
		a.AddWidget(t)
	}
	return nil
}

func (r *cueRuler) Layout(c *guigui.Context, b *guigui.WidgetBounds, l *guigui.ChildLayouter) {
	rect := b.Bounds()
	rect.Max.Y -= bw.UnitSize(c) / 4
	// At the recording edges the first or last label need not be centred.
	// Reserve the space for Clip start before fitting adjacent seconds.
	position := func(frame int) int {
		return rect.Min.X + media.Frames(frame-r.from, r.to-r.from, rect.Dx()-1)
	}
	labelBox := func(t *bw.Text, frame int) image.Rectangle {
		width := t.Measure(c, guigui.Constraints{}).X
		x := max(rect.Min.X, min(position(frame)-width/2, rect.Max.X-width))
		return image.Rect(x, rect.Min.Y, x+width, rect.Max.Y)
	}
	zero := labelBox(r.ticks.At(-r.from/r.step), 0).Inset(-bw.UnitSize(c) / 4)
	last := rect.Min.X
	for i, t := range r.ticks.All() {
		frame := (r.from/r.step + i) * r.step
		box := labelBox(t, frame)
		if frame != 0 && (box.Min.X < last || box.Overlaps(zero)) {
			continue
		}
		l.LayoutWidget(t, box)
		last = box.Max.X + bw.UnitSize(c)/4
	}
}

// Keep the original native frame when clicking the handle without moving it.
func cueFrame(bed image.Rectangle, x, frames, saved int) int {
	width := max(1, bed.Dx()-1)
	x = min(width, max(0, x-bed.Min.X))
	if saved >= 0 && x == media.Frames(saved, frames, width) {
		return saved
	}
	return media.Frames(x, width, frames)
}

// Take the larger channel peak. Averaging the channels can hide a fade
// in a stereo clip whose channels have opposite polarity.
func clipPeaks(samples [][]float32) []float32 {
	if len(samples) == 0 {
		return nil
	}
	peaks := make([]float32, (len(samples[0])+peakBlock-1)/peakBlock)
	for _, channel := range samples {
		for i, v := range channel {
			peaks[i/peakBlock] = max(peaks[i/peakBlock], v, -v)
		}
	}
	return peaks
}

func drawClipWave(dst *ebiten.Image, wave image.Rectangle, peaks []float32, step int) {
	drawWave(dst, wave, peaks, step, theme.music.fill)
}

func drawWave(dst *ebiten.Image, wave image.Rectangle, peaks []float32, step int, colour color.Color) {
	if len(peaks) == 0 {
		return
	}
	mid := wave.Min.Y + wave.Dy()/2
	vector.FillRect(dst, float32(wave.Min.X), float32(mid), float32(wave.Dx()), 1, theme.line, false)
	for x := 0; x < wave.Dx(); x += step {
		from := x * len(peaks) / wave.Dx()
		to := min(x+step, wave.Dx()) * len(peaks) / wave.Dx()
		peak := slices.Max(peaks[from:max(from+1, to)])
		drawPeak(dst, wave.Min.X+x, mid, min(step-1, wave.Dx()-x), wave.Dy(), peak, colour)
	}
}

func drawPeak(dst *ebiten.Image, x, mid, width, height int, peak float32, colour color.Color) {
	h := min(height/2-1, int(peak*float32(height)/2))
	if h > 0 {
		vector.FillRect(dst, float32(x), float32(mid-h), float32(width), float32(2*h), colour, false)
	}
}

// The music starts at the pink mark and ends at the dotted line. Only
// material with an incoming voice has a blue handle and overlap.
func drawCue(dst *ebiten.Image, bed image.Rectangle, entry, frames, u int) {
	start, end, top := bed.Min.X, bed.Max.X-1, bed.Min.Y
	mark := func(x, width int, colour color.Color) {
		vector.FillRect(dst, float32(x), float32(top), float32(width), float32(bed.Dy()), colour, false)
		vector.FillRect(dst, float32(x-u/4), float32(top-u/4), float32(u/2), float32(u/4), colour, false)
	}
	mark(start, 1, theme.music.fill)
	for y := top; y < bed.Max.Y; y += u / 6 {
		vector.FillRect(dst, float32(end), float32(y), 1, float32(min(u/10, bed.Max.Y-y)), theme.subtle, false)
	}
	if entry >= 0 {
		x := start + media.Frames(entry, frames, end-start)
		vector.FillRect(dst, float32(x), float32(top), float32(end-x), float32(bed.Dy()), color.NRGBA{theme.sync.fill.R, theme.sync.fill.G, theme.sync.fill.B, 30}, false)
		mark(x, max(2, u/10), theme.sync.fill)
	}
}

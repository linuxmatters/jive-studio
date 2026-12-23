package desktop

import (
	"encoding/binary"
	"fmt"
	"math"
	"time"

	"github.com/guigui-gui/guigui"
	bw "github.com/guigui-gui/guigui/basicwidget"
	"github.com/hajimehoshi/ebiten/v2"
	"github.com/hajimehoshi/ebiten/v2/inpututil"
	"github.com/hajimehoshi/ebiten/v2/text/v2"
	"github.com/hajimehoshi/ebiten/v2/vector"
	"github.com/linuxmatters/jive-studio/internal/render"
)

type previewTimeline struct {
	guigui.DefaultWidget
	preview  *exportPreview
	chapters []render.Chapter
	bars     [80]float64
	drag     bool
	target   time.Duration
}

func (t *previewTimeline) chapter() int {
	for i, c := range t.chapters {
		if time.Duration(c.Start*float64(time.Second)) > t.preview.position {
			return i - 1
		}
	}
	return len(t.chapters) - 1
}

func (t *previewTimeline) WriteStateKey(_ *guigui.Context, k *guigui.StateKeyWriter) {
	k.WriteInt(t.chapter())
	k.WriteInt64(int64(t.preview.duration))
	k.WriteBool(t.preview.video)
	k.WriteBool(t.preview.playing)
}

func (t *previewTimeline) HandlePointingInput(c *guigui.Context, b *guigui.WidgetBounds) guigui.HandleInputResult {
	r := b.Bounds()
	x, y := ebiten.CursorPosition()
	if !t.drag && (t.preview.duration == 0 || !b.IsHitAtCursor() || y < r.Max.Y-2*bw.UnitSize(c) || !inpututil.IsMouseButtonJustPressed(ebiten.MouseButtonLeft)) {
		return guigui.HandleInputResult{}
	}
	width := max(1, r.Dx()-1)
	t.target = t.preview.duration * time.Duration(min(width, max(0, x-r.Min.X))) / time.Duration(width)
	t.drag = ebiten.IsMouseButtonPressed(ebiten.MouseButtonLeft)
	if !t.drag {
		t.preview.seek(t.target)
	}
	guigui.RequestRedraw(t)
	return guigui.HandleInputByWidget(t)
}

// Measure logarithmically spaced frequencies in a short window of the
// exact stereo stream being heard. Goertzel needs no history after a seek.
func (t *previewTimeline) spectrum(m mix, at time.Duration) {
	const size = 512
	var buf [size * 8]byte
	_, _ = m.ReadAt(buf[:], int64(at*playbackRate/time.Second)*8)
	var samples [size]float64
	for i := range samples {
		left := math.Float32frombits(binary.LittleEndian.Uint32(buf[8*i:]))
		right := math.Float32frombits(binary.LittleEndian.Uint32(buf[8*i+4:]))
		samples[i] = float64(left+right) * 0.25 * (1 - math.Cos(2*math.Pi*float64(i)/size))
	}
	for i, level := range t.bars {
		hz := 60 * math.Pow(150, float64(i)/float64(len(t.bars)-1))
		coefficient := 2 * math.Cos(2*math.Pi*hz/playbackRate)
		var a, b float64
		for _, s := range samples {
			a, b = s+coefficient*a-b, a
		}
		power := a*a + b*b - coefficient*a*b
		t.bars[i] = max(level*0.79, min(1, math.Log1p(power*2)/6))
	}
}

func (t *previewTimeline) Draw(c *guigui.Context, b *guigui.WidgetBounds, dst *ebiten.Image) {
	r, u := b.Bounds(), bw.UnitSize(c)
	x, w, y := r.Min.X, r.Dx(), r.Max.Y-3*u/2
	if !t.preview.video {
		mid := (r.Min.Y + y - u/2) / 2
		for i, value := range t.bars {
			clr := theme.sync.fill
			if i < len(t.bars)/2 {
				clr = theme.accent.fill
			}
			h := max(2, int(value*float64(mid-r.Min.Y)))
			left := x + w*i/len(t.bars)
			vector.FillRect(dst, float32(left), float32(mid-h), float32(max(2, w*2/(3*len(t.bars)))), float32(2*h), clr, false)
		}
	}
	if t.preview.duration == 0 {
		return
	}
	at := t.preview.position
	if t.drag {
		at = t.target
	}
	fraction := min(1, float64(at)/float64(t.preview.duration))
	h := float32(u) / 6
	vector.FillRect(dst, float32(x), float32(y)-h/2, float32(w), h, theme.line, false)
	vector.FillRect(dst, float32(x), float32(y)-h/2, float32(w)*float32(fraction), h, theme.accent.fill, false)
	for _, chapter := range t.chapters {
		if chapter.Start > 0 {
			left := x + int(float64(w)*chapter.Start/t.preview.duration.Seconds())
			vector.FillRect(dst, float32(left), float32(y)-h, 2, 2*h, theme.ink, false)
		}
	}
	thumb := max(h, min(float32(w)-h, float32(w)*float32(fraction)))
	vector.FillCircle(dst, float32(x)+thumb, float32(y), h, theme.ink, true)
	canvas := liveCanvas{c, dst, u}
	stamp := func(d time.Duration) string {
		s := int(d / time.Second)
		return fmt.Sprintf("%02d:%02d", s/60, s%60)
	}
	canvas.write(stamp(at), x, y+3*u/4, 1, theme.ink, text.AlignStart)
	canvas.write(stamp(t.preview.duration), r.Max.X, y+3*u/4, 1, theme.ink, text.AlignEnd)
}

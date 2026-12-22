package desktop

import (
	"fmt"
	"image"
	"image/color"
	"math"
	"slices"
	"time"

	"github.com/guigui-gui/guigui"
	bw "github.com/guigui-gui/guigui/basicwidget"
	"github.com/guigui-gui/guigui/basicwidget/basicwidgetdraw"
	"github.com/hajimehoshi/ebiten/v2"
	"github.com/hajimehoshi/ebiten/v2/text/v2"
	"github.com/hajimehoshi/ebiten/v2/vector"
	"github.com/linuxmatters/jive-studio/internal/media"
)

type liveExport struct {
	guigui.DefaultWidget
	progress         media.Progress
	last             time.Time
	elapsed          time.Duration
	speed            float64
	trace            []float64
	height, velocity [32]float64
	picture          *ebiten.Image
	uploaded         *image.RGBA
}

// The editor calls update even while the panel is closed. Only Draw uploads
// pictures. Neither the animation clock nor a redraw holds the job lock.
func (l *liveExport) update(p media.Progress) {
	now := time.Now()
	dt := now.Sub(l.last)
	if p.Started != l.progress.Started || p.Stage != l.progress.Stage {
		l.trace = l.trace[:0]
		l.speed = 0
		l.height, l.velocity = [32]float64{}, [32]float64{}
		l.progress = media.Progress{}
	} else if dt < 60*time.Millisecond && p.Position == l.progress.Position {
		return
	}
	l.last, l.elapsed = now, now.Sub(p.Started)
	if p.Position > 0 && l.elapsed > 0 {
		l.speed = float64(p.Position) / float64(l.elapsed)
		if p.Position != l.progress.Position {
			if len(l.trace) == 12 {
				copy(l.trace, l.trace[1:])
				l.trace = l.trace[:11]
			}
			l.trace = append(l.trace, l.speed)
		}
	}
	l.progress = p
	if p.Stage == "Rendering" {
		// Visualiser's critically damped return follows the newest measured
		// spectrum independently of both picture and encoder updates.
		const frequency = 15
		decay := math.Exp(-frequency * dt.Seconds())
		for i, level := range p.Bands {
			x := l.height[i] - level
			step := (l.velocity[i] + frequency*x) * dt.Seconds()
			l.height[i] = level + (x+step)*decay
			l.velocity[i] = (l.velocity[i] - frequency*step) * decay
		}
	}
	guigui.RequestRedraw(l)
}

func passClock(d time.Duration) string {
	// Short audio passes can finish before a whole second has elapsed.
	s := int(d / time.Second)
	if s >= 3600 {
		return fmt.Sprintf("%d:%02d:%02d", s/3600, s/60%60, s%60)
	}
	return fmt.Sprintf("%02d:%02d.%d", s/60, s%60, d%time.Second/(100*time.Millisecond))
}

func passSize(n int64) string {
	size := float64(n)
	for _, unit := range []string{"B", "kB", "MB", "GB"} {
		if size < 1000 {
			if unit == "B" {
				return fmt.Sprintf("%d B", n)
			}
			return fmt.Sprintf("%.1f %s", size, unit)
		}
		size /= 1000
	}
	return fmt.Sprintf("%.1f TB", size)
}

// Draw the changing measurements in the editor's own face without rebuilding
// the widget tree at animation speed.
type liveCanvas struct {
	ctx *guigui.Context
	dst *ebiten.Image
	u   int
}

func (c liveCanvas) write(value string, x, y int, scale float64, clr color.RGBA, align text.Align) {
	face := &text.GoTextFace{Source: bw.DefaultFaceSourceEntry().FaceSource, Size: float64(c.u) * scale / 2}
	face.SetFeature(text.MustParseTag("tnum"), 1)
	if scale > 1 {
		face.SetVariation(text.MustParseTag("wght"), 650)
	}
	var op text.DrawOptions
	op.PrimaryAlign, op.SecondaryAlign = align, text.AlignCenter
	op.GeoM.Translate(float64(x), float64(y))
	op.ColorScale.ScaleWithColor(clr)
	text.Draw(c.dst, value, face, &op)
}

func (l *liveExport) Draw(ctx *guigui.Context, b *guigui.WidgetBounds, dst *ebiten.Image) {
	u := bw.UnitSize(ctx)
	c := liveCanvas{ctx, dst, u}
	p := &l.progress
	r := b.Bounds()
	const precision = 100 * time.Millisecond
	elapsed := l.elapsed.Round(precision)
	total, left, speed := "--:--", "--:--", "--"
	if l.speed > 0 {
		speed = fmt.Sprintf("%.1f×", l.speed)
	}
	if fraction := p.Fraction(); fraction > 0 && l.elapsed >= 120*time.Millisecond {
		estimate := time.Duration(float64(l.elapsed) / fraction).Round(precision)
		total, left = passClock(estimate), passClock(estimate-elapsed)
	}
	stage, step, frames := p.Stage, "", ""
	size := "--"
	switch p.Stage {
	case "Analysing":
		stage, step, frames = "Analysing audio", "Pass 1 of 2", "Frames analysed"
	case "Rendering":
		stage, step, frames = "Rendering and encoding", p.Mode+"   ·   Pass 2 of 2", "Frames encoded"
		if p.Fallback {
			step = "Encoder fallback   ·   " + step
		}
		size = passSize(p.Bytes)
	case "Encoding":
		stage += " " + p.AudioCodec
		size = passSize(p.Bytes)
	}
	x, y := r.Min.X, r.Min.Y
	c.write(stage, x, y+u/2, 1.3, ink, text.AlignStart)
	if step != "" {
		c.write(step, r.Max.X, y+u/2, 1.05, rgb(0xffb559), text.AlignEnd)
	}
	l.bar(c, r, y+3*u/2)
	l.gauges(c, r, [4]string{passClock(elapsed) + " / " + total, speed, size, left})

	y += 5 * u
	if frames == "" {
		if p.Duration > 0 {
			l.audio(c, x, y)
		}
		return
	}
	if p.Frame > 0 || p.TotalFrames > 0 {
		count := fmt.Sprintf("%s   %d", frames, p.Frame)
		if p.TotalFrames > 0 {
			count += fmt.Sprintf(" / %d", p.TotalFrames)
		}
		c.write(count, x, y, 1.02, ink, text.AlignStart)
	}
	if p.Stage == "Rendering" {
		codecs := fmt.Sprintf("%s  ·  %s (%s)  ·  %s %g kHz",
			p.VideoCodec, p.Encoder, p.Device, p.AudioCodec, float64(p.Rate)/1000)
		c.write(codecs, r.Max.X, y, 1.02, ink, text.AlignEnd)
		r.Min.Y = y + u/2
		l.render(c, r)
	}
}

func blendLive(a, b color.RGBA, f float64) color.RGBA {
	mix := func(a, b uint8) uint8 { return uint8(float64(a)*(1-f) + float64(b)*f) }
	return color.RGBA{mix(a.R, b.R), mix(a.G, b.G), mix(a.B, b.B), 255}
}

func (l *liveExport) bar(c liveCanvas, r image.Rectangle, y int) {
	start, end := rgb(0x4b0082), rgb(0xe0e0e0)
	switch l.progress.Stage {
	case "Analysing", "Checking video encoders", "Rendering":
		start, end = rgb(0xdc143c), rgb(0xffd700)
	}
	w, h := r.Dx()-2*c.u, c.u/2
	x, top := r.Min.X, y-h/2
	vector.FillRect(c.dst, float32(x), float32(top), float32(w), float32(h), line, false)
	// Use the same measurement for the fill and percentage. The last packet
	// can still fail to flush. Only a saved file is complete.
	fraction := min(0.999, l.progress.Fraction())
	lo, hi := 0, int(float64(w)*fraction)
	if l.progress.TotalFrames == 0 && l.progress.Duration == 0 {
		// A moving highlight, never a fabricated fraction.
		lo = int(float64(w-w/6) * (1 - math.Cos(l.elapsed.Seconds()*4)) / 2)
		hi = lo + w/6
	} else {
		c.write(fmt.Sprintf("%d%%", int(100*fraction)), r.Max.X, y, 1.12, ink, text.AlignEnd)
	}
	// Reveal the gradient at its fixed position instead of stretching it.
	for i := lo; i < hi; i += 3 {
		clr := blendLive(start, end, float64(i)/float64(w))
		vector.FillRect(c.dst, float32(x+i), float32(top), float32(min(3, hi-i)), float32(h), clr, false)
	}
}

func (l *liveExport) gauges(c liveCanvas, r image.Rectangle, values [4]string) {
	u := c.u
	y, h, gap := r.Min.Y+2*u+u/6, 9*u/4, u/3
	edge := [...]int{0, 28, 58, 78, 100}
	for i, title := range []string{"Elapsed / total", "Speed", "File size", "Remaining"} {
		x := r.Min.X + (r.Dx()+gap)*edge[i]/100
		right := r.Min.X + (r.Dx()+gap)*edge[i+1]/100 - gap
		box := image.Rect(x, y, right, y+h)
		border := rgb(0x99622f)
		basicwidgetdraw.DrawRoundedRect(c.ctx, c.dst, box, chrome, u/5)
		basicwidgetdraw.DrawRoundedRectBorder(c.ctx, c.dst, box, border, border, u/5, 1, basicwidgetdraw.RoundedRectBorderTypeRegular)
		c.gaugeIcon(i, x+2*u/3, y+2*u/3)
		c.write(title, x+6*u/5, y+2*u/3, 1, ink, text.AlignStart)
		c.write(values[i], x+u/3, y+8*u/5, 1.16, rgb(0xffdc4d), text.AlignStart)
		if i == 1 && len(l.trace) > 0 {
			// Reserve four units for the digits and padding even on a fast mix.
			width := min(3*u, box.Dx()-4*u)
			low, high := slices.Min(l.trace), slices.Max(l.trace)
			for j, speed := range l.trace {
				v := 0.5
				if high > low {
					v = (speed - low) / (high - low)
				}
				height := max(2, int(v*float64(u)))
				n := len(l.trace) - j
				x0, x1 := right-u/3-n*width/12, right-u/3-(n-1)*width/12
				vector.FillRect(c.dst, float32(x0), float32(y+19*u/10-height), float32(x1-x0-1), float32(height), rgb(0xffd700), false)
			}
		}
	}
}

func (c liveCanvas) gaugeIcon(i, x, y int) {
	cx, cy, s := float32(x), float32(y), float32(c.u)/4
	clr := rgb(0xffb559)
	stroke := func(x1, y1, x2, y2 float32) {
		vector.StrokeLine(c.dst, cx+s*x1, cy+s*y1, cx+s*x2, cy+s*y2, s/4, clr, true)
	}
	switch i {
	case 0: // Clock
		vector.StrokeCircle(c.dst, cx, cy, s, s/4, clr, true)
		stroke(0, -0.7, 0, 0)
		stroke(0, 0, 0.5, 0.3)
	case 1: // Lightning
		var bolt vector.Path
		bolt.MoveTo(cx+s/3, cy-s*1.15)
		bolt.LineTo(cx-s*0.85, cy+s/5)
		bolt.LineTo(cx, cy+s/5)
		bolt.LineTo(cx-s/3, cy+s*1.15)
		bolt.LineTo(cx+s*0.85, cy-s/5)
		bolt.LineTo(cx, cy-s/5)
		bolt.Close()
		op := &vector.DrawPathOptions{AntiAlias: true}
		op.ColorScale.ScaleWithColor(clr)
		vector.FillPath(c.dst, &bolt, nil, op)
	case 2: // Drive
		vector.StrokeRect(c.dst, cx-s, cy-s*0.8, 2*s, 1.6*s, s/4, clr, true)
		stroke(-1, 0, 1, 0)
		stroke(0.35, 0.4, 0.7, 0.4)
	case 3: // Hourglass
		stroke(-0.85, -1, 0.85, -1)
		stroke(-0.85, 1, 0.85, 1)
		stroke(-0.75, -1, 0.75, 1)
		stroke(0.75, -1, -0.75, 1)
	}
}

func (l *liveExport) render(c liveCanvas, r image.Rectangle) {
	u := c.u
	spectrum := min(r.Dy()/6, 2*u)
	w := min(r.Dx(), (r.Dy()-spectrum-u/3)*16/9)
	x, y := r.Min.X+(r.Dx()-w)/2, r.Min.Y+spectrum
	// Normalise after smoothing, but let quiet tails decay to silence.
	peak := max(0.12, slices.Max(l.height[:]))
	stops := [...]color.RGBA{rgb(0xdc143c), rgb(0xff4500), rgb(0xff8c00), rgb(0xffd700)}
	// Match the picture's width. Low frequencies meet in the middle.
	for i, level := range l.height {
		v := max(0, level/peak)
		h := int(math.Round(v * float64(spectrum)))
		if h == 0 {
			continue
		}
		t := math.Sqrt(v) * 3
		k := min(2, int(t))
		clr := blendLive(stops[k], stops[k+1], t-float64(k))
		for _, j := range [2]int{31 - i, 32 + i} {
			left, right := x+j*w/64, x+(j+1)*w/64
			vector.FillRect(c.dst, float32(left), float32(y-h), float32(right-left-1), float32(h), clr, false)
		}
	}
	y += u / 3
	img := l.progress.Picture
	if img == nil {
		c.write("Waiting for the first frame", x+w/2, (y+r.Max.Y)/2, 1, subtle, text.AlignCenter)
		return
	}
	if l.picture == nil || l.picture.Bounds().Size() != img.Bounds().Size() {
		l.picture = ebiten.NewImage(img.Bounds().Dx(), img.Bounds().Dy())
	}
	if l.uploaded != img {
		l.picture.WritePixels(img.Pix)
		l.uploaded = img
	}
	var op ebiten.DrawImageOptions
	scale := float64(w) / float64(img.Bounds().Dx())
	op.GeoM.Scale(scale, scale)
	op.GeoM.Translate(float64(x), float64(y))
	op.Filter = ebiten.FilterLinear
	c.dst.DrawImage(l.picture, &op)
	vector.StrokeRect(c.dst, float32(x)+0.5, float32(y)+0.5, float32(w-1), float32(w*9/16-1), 1, line, false)
}

func (l *liveExport) audio(c liveCanvas, x, y int) {
	u := c.u
	p := &l.progress
	row := func(name, value string) {
		c.write(name, x, y, 1, subtle, text.AlignStart)
		c.write(value, x+4*u, y, 1.1, ink, text.AlignStart)
		y += 3 * u / 2
	}
	channels := "Mono"
	if p.Channels == 2 {
		channels = "Stereo"
	}
	format := func(codec string, rate int) string {
		return fmt.Sprintf("%s   ·   %g kHz   ·   %s", codec, float64(rate)/1000, channels)
	}
	if p.AudioCodec == "" {
		row("Master", format("24-bit PCM", p.Rate))
		return
	}
	input := "WAV (24-bit PCM)"
	if p.AudioCodec == "FLAC" || p.AudioCodec == "PCM" {
		input = "24-bit PCM mix"
	}
	row("Input", format(input, p.InputRate))
	row("Output", format(p.AudioCodec, p.Rate)+"   ·   "+p.Mode+"  "+p.Bitrate)
	row("Encoder", p.Encoder+"   ·   "+p.Device)
}

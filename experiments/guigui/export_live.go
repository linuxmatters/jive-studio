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
	fill, speed      float64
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
	shimmer := now.UnixMilli()/133 != l.last.UnixMilli()/133
	if p.Started != l.progress.Started || p.Stage != l.progress.Stage {
		l.trace = l.trace[:0]
		l.fill, l.speed = 0, 0
		l.height, l.velocity = [32]float64{}, [32]float64{}
		l.progress = media.Progress{}
	} else if dt < 60*time.Millisecond && !shimmer && p.Position == l.progress.Position {
		return
	}
	l.last, l.elapsed = now, now.Sub(p.Started)
	if p.Position > 0 && l.elapsed > 0 {
		l.speed = float64(p.Position) / float64(l.elapsed)
		if p.TotalFrames > 0 && p.Position != l.progress.Position {
			if len(l.trace) == 12 {
				copy(l.trace, l.trace[1:])
				l.trace = l.trace[:11]
			}
			l.trace = append(l.trace, l.speed)
		}
	}
	l.progress = p
	// The last packet can still fail to flush. Only a saved file is complete.
	target := min(0.999, p.Fraction())
	l.fill += (target - l.fill) * (1 - math.Exp(-dt.Seconds()*30))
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
	s := int(d.Round(time.Second) / time.Second)
	if s >= 3600 {
		return fmt.Sprintf("%d:%02d:%02d", s/3600, s/60%60, s%60)
	}
	return fmt.Sprintf("%02d:%02d", s/60, s%60)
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
	elapsed, total, left, speed := passClock(l.elapsed), "--:--", "--:--", "--"
	if l.speed > 0 {
		speed = fmt.Sprintf("%.1f×", l.speed)
	}
	if fraction := p.Fraction(); fraction > 0 && l.elapsed >= 120*time.Millisecond {
		estimate := time.Duration(float64(l.elapsed) / fraction)
		total, left = passClock(estimate), passClock(estimate-l.elapsed)
	}
	if p.Stage != "Analysing" && p.Stage != "Rendering" {
		l.audio(c, r, elapsed, left, speed)
		return
	}

	stage, step, frames := "Analysing audio", "Pass 1 of 2", "Frames analysed"
	if p.Stage == "Rendering" {
		stage, step, frames = "Rendering and encoding", "Pass 2 of 2", "Frames encoded"
	}
	x, y := r.Min.X, r.Min.Y
	c.write(stage, x, y+u/2, 1.3, ink, text.AlignStart)
	c.write(step, r.Max.X, y+u/2, 1.05, rgb(0xffb559), text.AlignEnd)
	l.bar(c, r, y+3*u/2, rgb(0xdc143c), rgb(0xffd700))
	size := "--"
	if p.Stage == "Rendering" {
		size = passSize(p.Bytes)
	}
	l.gauges(c, r, [4]string{elapsed + " / " + total, speed, size, left})

	y += 5 * u
	if p.Frame > 0 || p.TotalFrames > 0 {
		count := fmt.Sprintf("%s   %d", frames, p.Frame)
		if p.TotalFrames > 0 {
			count += fmt.Sprintf(" / %d", p.TotalFrames)
		}
		c.write(count, x, y, 1.02, ink, text.AlignStart)
	}
	if p.Stage == "Rendering" {
		codecs := fmt.Sprintf("%s   ·   %s (%s)   ·   %s %g kHz",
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

func (l *liveExport) bar(c liveCanvas, r image.Rectangle, y int, start, end color.RGBA) {
	w, h := r.Dx()-2*c.u, c.u/2
	x, top := r.Min.X, y-h/2
	vector.FillRect(c.dst, float32(x), float32(top), float32(w), float32(h), line, false)
	lo, hi := 0, int(float64(w)*l.fill)
	if l.progress.TotalFrames == 0 && l.progress.Duration == 0 {
		// A moving highlight, never a fabricated fraction.
		lo = int(float64(w-w/6) * (1 - math.Cos(l.elapsed.Seconds()*4)) / 2)
		hi = lo + w/6
	} else {
		percent := min(99, int(100*l.progress.Fraction()))
		c.write(fmt.Sprintf("%d%%", percent), r.Max.X, y, 1.12, ink, text.AlignEnd)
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
	edge := [...]int{0, 29, 55, 76, 100}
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
			low, high := slices.Min(l.trace), slices.Max(l.trace)
			for j, speed := range l.trace {
				v := 0.5
				if high > low {
					v = (speed - low) / (high - low)
				}
				height := max(2, int(v*float64(u)*0.65))
				x0 := right - u/3 - (12-j)*u/6
				vector.FillRect(c.dst, float32(x0), float32(y+19*u/10-height), float32(u/7), float32(height), rgb(0xffd700), false)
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
		c.paint(&bolt, clr, true)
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

func (l *liveExport) audio(c liveCanvas, r image.Rectangle, elapsed, left, speed string) {
	u := c.u
	p := &l.progress
	x, y := r.Min.X, r.Min.Y+u/2
	title := p.Stage
	if p.AudioCodec != "" {
		title += " " + p.AudioCodec
	}
	c.shimmer(x+u/2, y, int(l.last.UnixMilli()/133%4))
	c.write(title, x+u+u/4, y, 1.3, rgb(0x4dceff), text.AlignStart)
	l.bar(c, r, y+u, rgb(0x4b0082), rgb(0xe0e0e0))
	y += 5 * u / 2
	c.write("Elapsed", x, y, 1, subtle, text.AlignStart)
	c.write(elapsed, x, y+u, 1.35, ink, text.AlignStart)
	if p.Duration == 0 {
		return
	}
	c.segments(x+r.Dx()/6, y+3*u/4, r.Dx()/3, l.fill)
	c.write("Remaining", x+7*r.Dx()/12, y, 1, subtle, text.AlignStart)
	c.write(left, x+7*r.Dx()/12, y+u, 1.35, ink, text.AlignStart)
	c.gaugeIcon(1, x+4*r.Dx()/5, y)
	c.write("Speed", x+4*r.Dx()/5+u/2, y, 1, subtle, text.AlignStart)
	c.write(speed, x+4*r.Dx()/5-u/4, y+u, 1.35, ink, text.AlignStart)

	y += 5 * u / 2
	vector.FillRect(c.dst, float32(x), float32(y), float32(r.Dx()), 1, line, false)
	row := func(name, value string) {
		y += 3 * u / 2
		c.write(name, x, y, 1, subtle, text.AlignStart)
		c.write(value, x+4*u, y, 1.1, ink, text.AlignStart)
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

func (c liveCanvas) shimmer(x, y, step int) {
	cx, cy, s := float32(x), float32(y), float32(c.u)/2
	cyan := rgb(0x00ffff)
	if step == 0 {
		vector.FillCircle(c.dst, cx, cy, s/4, cyan, true)
		return
	}
	var path vector.Path
	points := 4
	if step == 3 {
		points = 8
	}
	path.MoveTo(cx, cy-s)
	for i := 1; i < 2*points; i++ {
		sin, cos := math.Sincos(math.Pi * float64(i) / float64(points))
		r := s
		if i%2 != 0 {
			r *= 0.35
		}
		path.LineTo(cx+r*float32(sin), cy-r*float32(cos))
	}
	path.Close()
	c.paint(&path, cyan, step != 2)
}

func (c liveCanvas) segments(x, y, width int, fill float64) {
	h := float32(c.u) / 2
	for i := range 8 {
		left, right := float32(x+i*width/8), float32(x+(i+1)*width/8)-h/3
		top := float32(y) - h/2
		var path vector.Path
		path.MoveTo(left+h/2, top)
		path.LineTo(right+h/2, top)
		path.LineTo(right, top+h)
		path.LineTo(left, top+h)
		path.Close()
		c.paint(&path, rgb(0x98a8bf), i < int(8*fill+0.5))
	}
}

func (c liveCanvas) paint(path *vector.Path, clr color.RGBA, fill bool) {
	op := &vector.DrawPathOptions{AntiAlias: true}
	op.ColorScale.ScaleWithColor(clr)
	if fill {
		vector.FillPath(c.dst, path, nil, op)
	} else {
		vector.StrokePath(c.dst, path, &vector.StrokeOptions{Width: float32(c.u) / 18}, op)
	}
}

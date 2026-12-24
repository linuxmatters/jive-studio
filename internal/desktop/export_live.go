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
	"github.com/linuxmatters/jive-studio/internal/locale"
	"github.com/linuxmatters/jive-studio/internal/media"
	"github.com/nicksnyder/go-i18n/v2/i18n"
)

type liveExport struct {
	guigui.DefaultWidget
	name             string // Of the file.
	progress         media.Progress
	last             time.Time
	elapsed          time.Duration
	speed            float64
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
		l.speed = 0
		l.height, l.velocity = [32]float64{}, [32]float64{}
		l.progress = media.Progress{}
	} else if dt < 60*time.Millisecond && p.Position == l.progress.Position {
		return
	}
	l.last, l.elapsed = now, now.Sub(p.Started)
	if p.Position > 0 && l.elapsed > 0 {
		l.speed = float64(p.Position) / float64(l.elapsed)
	}
	l.progress = p
	if p.Stage == media.Rendering {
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
			return locale.Decimal(size, 1) + " " + unit
		}
		size /= 1000
	}
	return locale.Decimal(size, 1) + " TB"
}

// Draw the changing measurements in the editor's own face without rebuilding
// the widget tree at animation speed.
type liveCanvas struct {
	ctx *guigui.Context
	dst *ebiten.Image
	u   int

	forms string // The language of the characters, when the interface uses other forms.
}

func (c liveCanvas) face(scale float64, bold bool) text.Face {
	sources := []*text.GoTextFaceSource{interfaceFace, bw.DefaultFaceSourceEntry().FaceSource}
	local := localFace(c.ctx)
	if load := cjkFaces[c.forms]; load != nil {
		local = load()
	}
	if local != nil {
		sources = append(sources, local)
	}
	faces := make([]text.Face, len(sources))
	for i, source := range sources {
		face := &text.GoTextFace{Source: source, Size: float64(c.u) * scale / 2}
		face.SetFeature(text.MustParseTag("tnum"), 1)
		switch {
		case bold:
			face.SetVariation(text.MustParseTag("wght"), 650)
		case source == local:
			face.SetVariation(text.MustParseTag("wght"), 400) // The font starts at its thinnest.
		}
		faces[i] = face
	}
	face, err := text.NewMultiFace(faces...)
	if err != nil {
		panic(err)
	}
	return face
}

func (c liveCanvas) width(value string) int { return c.measure(value, 1, false) }

func (c liveCanvas) measure(value string, scale float64, bold bool) int {
	width, _ := text.Measure(value, c.face(scale, bold), 0)
	return int(math.Ceil(width))
}

func (c liveCanvas) write(value string, x, y int, scale float64, clr color.RGBA, align text.Align) int {
	return c.put(value, x, y, scale, clr, scale > 1, align)
}

func (c liveCanvas) put(value string, x, y int, scale float64, clr color.RGBA, bold bool, align text.Align) int {
	face := c.face(scale, bold)
	var op text.DrawOptions
	op.PrimaryAlign, op.SecondaryAlign = align, text.AlignCenter
	op.GeoM.Translate(float64(x), float64(y))
	op.ColorScale.ScaleWithColor(clr)
	text.Draw(c.dst, value, face, &op)
	width, _ := text.Measure(value, face, 0)
	return int(math.Ceil(width))
}

func (l *liveExport) Draw(ctx *guigui.Context, b *guigui.WidgetBounds, dst *ebiten.Image) {
	u := bw.UnitSize(ctx)
	c := liveCanvas{ctx: ctx, dst: dst, u: u}
	p := &l.progress
	r := b.Bounds()
	const precision = 100 * time.Millisecond
	elapsed := l.elapsed.Round(precision)
	total, left, speed := "--:--", "--:--", "--"
	if l.speed > 0 {
		speed = locale.Decimal(l.speed, 1) + "×"
	}
	if fraction := p.Fraction(); fraction > 0 && l.elapsed >= 120*time.Millisecond {
		estimate := time.Duration(float64(l.elapsed) / fraction).Round(precision)
		total, left = passClock(estimate), passClock(estimate-elapsed)
	}
	var stage, step, frames string
	size := "--"
	switch p.Stage {
	case media.PreparingFile:
		stage = locale.Say(i18n.Message{
			ID:          "preparing-file",
			Description: "File is a kind of file, such as MP3.",
			Other:       "Preparing {{.File}}",
		}, locale.With{"File": l.name})
	case media.PreparingMaster:
		stage = locale.Say(i18n.Message{
			ID:          "preparing-master",
			Description: "The master is the finished sound from which Studio makes every file.",
			Other:       "Preparing master",
		})
	case media.Mixing:
		stage = locale.Say(i18n.Message{
			ID:          "mixing",
			Description: "Studio is joining the voices and the music.",
			Other:       "Mixing",
		})
	case media.CheckingEncoders:
		stage = locale.Say(i18n.Message{ID: "checking-video-encoders", Other: "Checking video encoders"})
	case media.Analysing:
		stage, step = locale.Say(i18n.Message{ID: "analysing-audio", Other: "Analysing audio"}), locale.Say(i18n.Message{ID: "pass-1-of-2", Other: "Pass 1 of 2"})
		frames = locale.Say(i18n.Message{
			ID:          "frames-analysed",
			Description: "Frames of a video.",
			Other:       "Frames analysed   {{.Frame}}",
		}, locale.With{"Frame": p.Frame})
		if p.TotalFrames > 0 {
			frames = locale.Say(i18n.Message{
				ID:          "frames-analysed-of",
				Description: "Frames of a video.",
				Other:       "Frames analysed   {{.Frame}} / {{.Total}}",
			}, locale.With{"Frame": p.Frame, "Total": p.TotalFrames})
		}
	case media.Rendering:
		stage, step = locale.Say(i18n.Message{ID: "rendering-and-encoding", Other: "Rendering and encoding"}), facts(p.Mode, locale.Say(i18n.Message{ID: "pass-2-of-2", Other: "Pass 2 of 2"}))
		frames = locale.Say(i18n.Message{
			ID:          "frames-encoded",
			Description: "Frames of a video.",
			Other:       "Frames encoded   {{.Frame}}",
		}, locale.With{"Frame": p.Frame})
		if p.TotalFrames > 0 {
			frames = locale.Say(i18n.Message{
				ID:          "frames-encoded-of",
				Description: "Frames of a video.",
				Other:       "Frames encoded   {{.Frame}} / {{.Total}}",
			}, locale.With{"Frame": p.Frame, "Total": p.TotalFrames})
		}
		size = passSize(p.Bytes)
	case media.Encoding:
		stage = locale.Say(i18n.Message{ID: "encoding", Other: "Encoding {{.Format}}"}, locale.With{"Format": p.AudioCodec})
		size = passSize(p.Bytes)
	}
	const between = "   ·   "
	x, y := r.Min.X, r.Min.Y
	c.write(stage, x, y+u/2, 1.3, theme.ink, text.AlignStart)
	if step != "" {
		if p.Fallback {
			step = between + step
		}
		width := c.write(step, r.Max.X, y+u/2, 1.05, theme.subtle, text.AlignEnd)
		if p.Fallback {
			c.write(locale.Say(i18n.Message{
				ID:          "encoder-fallback",
				Description: "The graphics card failed, so the processor encodes the video.",
				Other:       "Encoder fallback",
			}), r.Max.X-width, y+u/2, 1.05, theme.warning.text, text.AlignEnd)
		}
	}
	l.bar(c, r, y+3*u/2)
	c.gauges(r, [4]string{fmt.Sprintf("%s / %s", passClock(elapsed), total), speed, size, left})

	y += 5 * u
	if frames == "" { // Audio has no frames.
		if p.Duration > 0 {
			l.audio(c, x, y)
		}
		return
	}
	if p.Frame > 0 || p.TotalFrames > 0 {
		c.write(frames, x, y, 1.02, theme.ink, text.AlignStart)
	}
	if p.Stage == media.Rendering {
		codecs := fmt.Sprintf("%s  ·  %s (%s)  ·  %s %g kHz",
			p.VideoCodec, p.Encoder, p.Device, p.AudioCodec, float64(p.Rate)/1000)
		c.write(codecs, r.Max.X, y, 1.02, theme.ink, text.AlignEnd)
		r.Min.Y = y + u/2
		l.render(c, r)
	}
}

// Reveal the gradient at its fixed position instead of stretching it.
func fillGradient(dst *ebiten.Image, x, top, h float32, w, lo, hi int) {
	for i := lo; i < hi; i += 3 {
		vector.FillRect(dst, x+float32(i), top, float32(min(3, hi-i)), h, theme.gradient(float64(i)/float64(w)), false)
	}
}

func (l *liveExport) bar(c liveCanvas, r image.Rectangle, y int) {
	w, h := r.Dx()-2*c.u, c.u/2
	x, top := r.Min.X, y-h/2
	// Use the same measurement for the fill and percentage. The last packet
	// can still fail to flush. Only a saved file is complete.
	fraction := min(0.999, l.progress.Fraction())
	known := l.progress.TotalFrames != 0 || l.progress.Duration != 0
	c.progress(image.Rect(x, top, x+w, top+h), fraction, known, l.elapsed.Seconds())
	if known {
		c.write(fmt.Sprintf("%d%%", int(100*fraction)), r.Max.X, y, 1.12, theme.ink, text.AlignEnd)
	}
}

func (c liveCanvas) progress(r image.Rectangle, fraction float64, known bool, seconds float64) {
	w := r.Dx()
	lo, hi := 0, int(float64(w)*fraction)
	if !known {
		// A moving highlight, never a fabricated fraction.
		lo = int(float64(w-w/6) * (1 - math.Cos(seconds*4)) / 2)
		hi = lo + w/6
	}
	x, y, h := float32(r.Min.X), float32(r.Min.Y), float32(r.Dy())
	vector.FillRect(c.dst, x, y, float32(w), h, theme.line, false)
	fillGradient(c.dst, x, y, h, w, lo, hi)
}

func (c liveCanvas) gauges(r image.Rectangle, values [4]string) {
	u := c.u
	y, h, gap := r.Min.Y+2*u+u/6, 9*u/4, u/3
	edge := [...]int{0, 28, 52, 76, 100}
	for i, title := range []string{locale.Say(i18n.Message{ID: "elapsed-total", Other: "Elapsed / total"}), locale.Say(speedText), locale.Say(i18n.Message{ID: "file-size", Other: "File size"}), locale.Say(i18n.Message{ID: "remaining", Description: "The time that remains.", Other: "Remaining"})} {
		x := r.Min.X + (r.Dx()+gap)*edge[i]/100
		right := r.Min.X + (r.Dx()+gap)*edge[i+1]/100 - gap
		box := image.Rect(x, y, right, y+h)
		basicwidgetdraw.DrawRoundedRect(c.ctx, c.dst, box, theme.chrome, u/5)
		basicwidgetdraw.DrawRoundedRectBorder(c.ctx, c.dst, box, theme.line, theme.line, u/5, 1, basicwidgetdraw.RoundedRectBorderTypeRegular)
		c.gaugeIcon(i, x+2*u/3, y+2*u/3)
		c.write(title, x+6*u/5, y+2*u/3, 1, theme.ink, text.AlignStart)
		c.write(values[i], x+u/3, y+8*u/5, 1.16, theme.ink, text.AlignStart)
	}
}

func (c liveCanvas) gaugeIcon(i, x, y int) {
	cx, cy, s := float32(x), float32(y), float32(c.u)/4
	clr := theme.gradient(0)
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
	// Match the picture's width. Low frequencies meet in the middle.
	for i, level := range l.height {
		v := max(0, level/peak)
		h := int(math.Round(v * float64(spectrum)))
		if h == 0 {
			continue
		}
		clr := theme.gradient(math.Sqrt(v))
		for _, j := range [2]int{31 - i, 32 + i} {
			left, right := x+j*w/64, x+(j+1)*w/64
			vector.FillRect(c.dst, float32(left), float32(y-h), float32(right-left-1), float32(h), clr, false)
		}
	}
	y += u / 3
	img := l.progress.Picture
	if img == nil {
		c.write(locale.Say(i18n.Message{ID: "waiting-for-the-first-frame", Other: "Waiting for the first frame"}), x+w/2, (y+r.Max.Y)/2, 1, theme.subtle, text.AlignCenter)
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
	vector.StrokeRect(c.dst, float32(x)+0.5, float32(y)+0.5, float32(w-1), float32(w*9/16-1), 1, theme.line, false)
}

func (l *liveExport) audio(c liveCanvas, x, y int) {
	u := c.u
	p := &l.progress
	row := func(name, value string) {
		c.write(name, x, y, 1, theme.subtle, text.AlignStart)
		c.write(value, x+4*u, y, 1.1, theme.ink, text.AlignStart)
		y += 3 * u / 2
	}
	channels := locale.Say(monoText)
	if p.Channels == 2 {
		channels = locale.Say(stereoText)
	}
	format := func(codec string, rate int) string {
		return facts(codec, fmt.Sprintf("%g kHz", float64(rate)/1000), channels)
	}
	if p.AudioCodec == "" {
		row(locale.Say(i18n.Message{
			ID:          "master",
			Description: "The finished sound from which Studio makes every file.",
			Other:       "Master",
		}), format("24-bit PCM", p.Rate))
		return
	}
	input := "WAV (24-bit PCM)"
	if p.AudioCodec == "FLAC" || p.AudioCodec == "PCM" {
		input = locale.Say(i18n.Message{ID: "24-bit-pcm-mix", Other: "24-bit PCM mix"})
	}
	row(locale.Say(i18n.Message{
		ID:          "input",
		Description: "The sound that goes into the encoder.",
		Other:       "Input",
	}), format(input, p.InputRate))
	row(locale.Say(i18n.Message{
		ID:          "output",
		Description: "The sound in the finished file.",
		Other:       "Output",
	}), facts(format(p.AudioCodec, p.Rate), p.Mode+"  "+p.Bitrate))
	row(locale.Say(i18n.Message{ID: "encoder", Other: "Encoder"}), facts(p.Encoder, p.Device))
}

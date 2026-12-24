package desktop

import (
	"encoding/binary"
	"fmt"
	"image"
	"math"
	"strconv"
	"time"

	"github.com/guigui-gui/guigui"
	bw "github.com/guigui-gui/guigui/basicwidget"
	"github.com/hajimehoshi/ebiten/v2"
	"github.com/hajimehoshi/ebiten/v2/text/v2"
	"github.com/linuxmatters/jive-studio/internal/locale"
	"github.com/linuxmatters/jive-studio/internal/media"
	"github.com/linuxmatters/jive-studio/internal/render"
	"github.com/linuxmatters/jive-studio/internal/review"
	"github.com/linuxmatters/jive-studio/internal/video"
	"github.com/nicksnyder/go-i18n/v2/i18n"
)

// previewReel plays a few seconds around every join of an edit that has no
// current video, with a card for each one.
type previewReel struct {
	guigui.DefaultWidget
	preview        *exportPreview
	ring           focusRing
	joins          []render.Join
	waves          []joinWave
	cards          guigui.WidgetSlice[*control]
	play           control
	previous, next control
	earlier, later control
	chosen         int // Where to start when the preview is ready.
	at             int // The card that Build brought into view.
	first, inView  int
}

type joinWave struct{ voice, clip []float32 }

func (t *previewReel) bind(s *review.Session) {
	a, m := t.preview.arrangement, t.preview.root.player.mix
	t.joins, t.waves = render.Joins(s, a, playbackRate), nil
	t.chosen, t.at, t.first, t.ring = 0, 0, 0, focusRing{}
	voice := mix{tracks: m.tracks, parts: a.Parts, channels: 1}
	for _, j := range t.joins {
		from, to := media.Frames(j.From, video.FPS, playbackRate), min(a.Frames, media.Frames(j.To, video.FPS, playbackRate))
		pcm := make([]byte, 8*(to-from))
		n, _ := voice.ReadAt(pcm, int64(from)*8)
		speech, music := make([]float32, n/8), make([]float32, n/8)
		for i := range speech {
			speech[i] = math.Float32frombits(binary.LittleEndian.Uint32(pcm[8*i:]))
			if len(m.music) == len(a.Clips) {
				left, _ := render.AddMusic(0, a.Clips, m.music, from+i, 1)
				music[i] = float32(left)
			}
		}
		t.waves = append(t.waves, joinWave{clipPeaks([][]float32{speech}), clipPeaks([][]float32{music})})
	}
}

func (t *previewReel) length(i int) time.Duration {
	return time.Duration(t.joins[i].To-t.joins[i].From) * time.Second / video.FPS
}

func (t *previewReel) start(i int) time.Duration {
	var at time.Duration
	for j := range i {
		at += t.length(j)
	}
	return at
}

func (t *previewReel) current() int {
	if t.preview.clip == nil {
		return t.chosen
	}
	for i := range t.joins {
		if t.preview.position < t.start(i+1) {
			return i
		}
	}
	return len(t.joins) - 1
}

// ready takes the joins of the finished mix. Its sample rate can move one by a
// single picture.
func (t *previewReel) ready(joins []render.Join) {
	t.joins = joins
	if t.chosen = min(t.chosen, len(joins)-1); t.chosen > 0 {
		t.preview.seek(t.start(t.chosen))
	}
}

func (t *previewReel) show(i int) {
	if t.preview.clip == nil {
		t.chosen = i
	} else {
		t.preview.seek(t.start(i))
	}
}

func (t *previewReel) WriteStateKey(_ *guigui.Context, k *guigui.StateKeyWriter) {
	v := t.preview
	t.ring.writeStateKey(k)
	k.WriteBool(v.playing)
	k.WriteBool(v.loading != nil)
	k.WriteBool(v.clip != nil)
	k.WriteString(v.issue)
	k.WriteString(v.origin)
	k.WriteInt(t.current())
	k.WriteInt(t.first)
	k.WriteInt(t.inView)
}

func (t *previewReel) Tick(c *guigui.Context, b *guigui.WidgetBounds) error {
	if c.Passthrough(t) {
		return nil
	}
	t.ring.keys(c)
	if _, wheel := ebiten.Wheel(); wheel != 0 && b.IsHitAtCursor() {
		t.first -= int(math.Copysign(1, wheel))
		guigui.RequestRebuild()
	}
	return nil
}

func (t *previewReel) Build(_ *guigui.Context, a *guigui.ChildAdder) error {
	v, now := t.preview, t.current()
	t.ring.reset()
	if v.image.HasImage() {
		a.AddWidget(&v.image)
	}
	t.inView = max(1, min(t.inView, len(t.joins)))
	if now != t.at {
		t.at, t.first = now, max(now-t.inView+1, min(t.first, now))
	}
	t.first = max(0, min(t.first, len(t.joins)-t.inView))
	t.cards.SetLen(len(t.joins))
	for i := t.first; i < min(len(t.joins), t.first+t.inView); i++ {
		card := t.cards.At(i)
		card.act = func() {
			t.show(i)
			if !v.playing && v.loading == nil && v.press != nil {
				v.press()
			}
		}
		card.state = strconv.FormatBool(i == now)
		card.paint = func(c liveCanvas, r image.Rectangle, over bool) { t.paint(c, r, i, over) }
		t.ring.add(a, card)
	}
	t.previous.glyph, t.previous.act = "previous", nil
	if v.clip != nil && v.position-t.start(now) > time.Second {
		t.previous.act = func() { t.show(now) }
	} else if now > 0 {
		t.previous.act = func() { t.show(now - 1) }
	}
	t.next.glyph, t.next.act = "next", nil
	if now+1 < len(t.joins) {
		t.next.act = func() { t.show(now + 1) }
	}
	t.play.look, t.play.act = primary, v.press
	t.play.glyph, t.play.text = "play", locale.Say(playText)
	if v.loading != nil {
		t.play.glyph, t.play.text = "cancel", locale.Say(cancelText)
	} else if v.playing {
		t.play.glyph, t.play.text = "pause", locale.Say(pauseText)
	}
	t.ring.add(a, &t.previous)
	t.ring.add(a, &t.play)
	t.ring.add(a, &t.next)
	if len(t.joins) > t.inView {
		t.earlier.act, t.later.act = nil, nil
		t.earlier.paint, t.later.paint = pageArrow(&t.earlier, "‹"), pageArrow(&t.later, "›")
		if t.first > 0 {
			t.earlier.act = func() { t.first-- }
		}
		if t.first+t.inView < len(t.joins) {
			t.later.act = func() { t.first++ }
		}
		t.ring.add(a, &t.earlier)
		t.ring.add(a, &t.later)
	}
	return nil
}

// plan centres the picture over the cards.
func (t *previewReel) plan(b image.Rectangle, u int) (in, picture image.Rectangle) {
	in = b.Inset(u)
	height := max(0, min(in.Dx()*9/16, in.Dy()-33*u/4))
	if spare := in.Dx() - max(height*16/9, 24*u); spare > 0 {
		in.Min.X, in.Max.X = in.Min.X+spare/2, in.Max.X-spare/2
	}
	left, top := (in.Min.X+in.Max.X-height*16/9)/2, in.Min.Y+3*u/2
	return in, image.Rect(left, top, left+height*16/9, top+height)
}

func (t *previewReel) Layout(ctx *guigui.Context, b *guigui.WidgetBounds, l *guigui.ChildLayouter) {
	u := bw.UnitSize(ctx)
	in, picture := t.plan(b.Bounds(), u)
	l.LayoutWidget(&t.preview.image, picture)
	gap := u / 4
	if fit := max(1, min(len(t.joins), (in.Dx()+gap)/(21*u/5+gap))); fit != t.inView {
		t.inView = fit
		guigui.RequestRebuild()
	}
	width, y := (in.Dx()-(t.inView-1)*gap)/t.inView, picture.Max.Y+3*u/4
	// One or two cards do not need the whole width.
	width = min(width, 9*u)
	left := (in.Min.X + in.Max.X - t.inView*(width+gap) + gap) / 2
	for n := range min(t.inView, t.cards.Len()-t.first) {
		x := left + n*(width+gap)
		t.ring.place(l, t.cards.At(t.first+n), image.Rect(x, y, x+width, y+4*u))
	}
	y += 19 * u / 4
	x := (in.Min.X + in.Max.X) / 2
	half := wide(ctx, 7*u/2, &t.play) / 2
	t.ring.place(l, &t.play, image.Rect(x-half, y, x+half, y+5*u/4))
	t.ring.place(l, &t.previous, image.Rect(x-half-2*u, y, x-half-u/2, y+5*u/4))
	t.ring.place(l, &t.next, image.Rect(x+half+u/2, y, x+half+2*u, y+5*u/4))
	t.ring.place(l, &t.earlier, image.Rect(in.Min.X, y+u/8, in.Min.X+u, y+9*u/8))
	t.ring.place(l, &t.later, image.Rect(in.Max.X-u, y+u/8, in.Max.X, y+9*u/8))
}

func (t *previewReel) Draw(ctx *guigui.Context, b *guigui.WidgetBounds, dst *ebiten.Image) {
	v, c := t.preview, liveCanvas{ctx: ctx, dst: dst, u: bw.UnitSize(ctx)}
	in, picture := t.plan(b.Bounds(), c.u)
	c.put(locale.Say(previewText), in.Min.X, in.Min.Y+c.u/2, 1.5, theme.ink, true, text.AlignStart)
	status := t.about()
	if v.loading != nil {
		status = locale.Say(i18n.Message{
			ID:    "preparing-the-preview-of-this-edit",
			Other: "Preparing the preview of this edit…",
		})
	}
	c.put(status, in.Max.X, in.Min.Y+c.u/2, 1, theme.subtle, false, text.AlignEnd)
	if v.issue != "" {
		c.box(picture, theme.chrome, theme.line, 1)
		middle := picture.Min.Add(picture.Size().Div(2))
		c.note(v.issue, middle.X, middle.Y, picture.Dx()-2*c.u, theme.warning.text, text.AlignCenter)
	}
	t.ring.draw(c)
}

// The first text is for two joins, and the last one for each larger count.
var joinCounts = []i18n.Message{
	{
		ID:    "the-two-joins-of-this-edit",
		Other: "The two joins of this edit",
	},
	{
		ID:    "the-three-joins-of-this-edit",
		Other: "The three joins of this edit",
	},
	{
		ID:    "the-four-joins-of-this-edit",
		Other: "The four joins of this edit",
	},
	{
		ID:    "the-five-joins-of-this-edit",
		Other: "The five joins of this edit",
	},
	{
		ID:    "the-six-joins-of-this-edit",
		Other: "The six joins of this edit",
	},
	{
		ID:    "the-seven-joins-of-this-edit",
		Other: "The seven joins of this edit",
	},
	{
		ID:    "the-eight-joins-of-this-edit",
		Other: "The eight joins of this edit",
	},
	{
		ID:    "the-nine-joins-of-this-edit",
		Other: "The nine joins of this edit",
	},
	{
		ID:    "joins-of-this-edit",
		One:   "The {{.Count}} join of this edit",
		Other: "The {{.Count}} joins of this edit",
	},
}

func (t *previewReel) about() string {
	n := len(t.joins)
	if n == 0 {
		return t.preview.origin
	}
	what := locale.Say(i18n.Message{ID: "the-whole-of-this-edit", Other: "The whole of this edit"})
	switch {
	case n == 2 && t.joins[0].Edge && t.joins[1].Edge:
		what = locale.Say(i18n.Message{
			ID:    "the-start-and-the-end-of-this-edit",
			Other: "The start and the end of this edit",
		})
	case n > 1:
		what = locale.Say(joinCounts[min(n-2, len(joinCounts)-1)], locale.With{"Count": n})
	}
	seconds := int(t.start(n).Round(time.Second) / time.Second)
	return facts(t.preview.origin, what, fmt.Sprintf("%d:%02d", seconds/60, seconds%60))
}

func (t *previewReel) paint(c liveCanvas, r image.Rectangle, i int, over bool) {
	u, edge, ink := c.u, theme.line, theme.subtle
	if over {
		ink = theme.ink
	}
	now := i == t.current()
	if now {
		edge, ink = theme.accent.fill, theme.ink
	}
	c.box(r, theme.chrome, edge, 1)
	room := r.Dx() - u + u/8
	c.put(c.fit(t.joins[i].Name, 1, true, room), r.Min.X+u/2, r.Min.Y+3*u/5, 1, ink, true, text.AlignStart)
	title := c
	title.forms = projectForms
	title.put(title.fit(t.joins[i].Title, 0.88, false, room), r.Min.X+u/2, r.Min.Y+3*u/2, 0.88, theme.subtle, false, text.AlignStart)
	bed := image.Rect(r.Min.X+u/2, r.Min.Y+2*u, r.Max.X-u/2, r.Max.Y-u/4)
	drawWave(c.dst, bed, t.waves[i].voice, max(3, u/8), theme.sync.fill)
	drawWave(c.dst, bed, t.waves[i].clip, max(3, u/8), theme.music.fill)
	if now && t.preview.clip != nil {
		at := t.preview.position - t.start(i)
		x := bed.Min.X + min(bed.Dx()-2, int(float64(bed.Dx())*at.Seconds()/t.length(i).Seconds()))
		c.fill(image.Rect(x, bed.Min.Y-u/6, x+2, bed.Max.Y+u/6), theme.ink)
	}
}

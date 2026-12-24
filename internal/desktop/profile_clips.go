package desktop

import (
	"bytes"
	"context"
	"fmt"
	"image"
	"image/color"
	"math"
	"strconv"
	"strings"
	"time"

	"github.com/guigui-gui/guigui"
	bw "github.com/guigui-gui/guigui/basicwidget"
	"github.com/hajimehoshi/ebiten/v2"
	"github.com/hajimehoshi/ebiten/v2/audio"
	"github.com/hajimehoshi/ebiten/v2/inpututil"
	"github.com/hajimehoshi/ebiten/v2/text/v2"
	"github.com/linuxmatters/jive-studio/internal/locale"
	"github.com/linuxmatters/jive-studio/internal/media"
	"github.com/linuxmatters/jive-studio/internal/profile"
	"github.com/nicksnyder/go-i18n/v2/i18n"
)

// clipEditor shows every clip with its own waveform. It decodes each clip
// once for that, and then keeps only the samples of the playing one. The draft
// holds native-frame cues even when playback needs to resample the audio.
type clipEditor struct {
	settings      *profile.Settings
	chooser       *fileChooser
	message       *string
	views         map[string]clipView
	found         chan foundClip
	add, up, down control
	parts         guigui.WidgetSlice[*control] // partCount for each clip in view.
	beds          guigui.WidgetSlice[*cueBed]
	first, inView int
	role          string // The clip that the producer used last.
	player        *audio.Player
	playing       bool
	typing, kind  string // The clip and the part of it in the text field.
	input         bw.TextInput
	written       string
	focus         bool
}

type foundClip struct {
	role string
	view clipView
}

const (
	partPlay = iota
	partChoose
	partRemove
	partName
	partEntry
	partCount
)

const (
	typeName  = "name"
	typeEntry = "entry"
)

func (w *clipEditor) find(ctx context.Context) {
	w.views, w.found, w.role = make(map[string]clipView), make(chan foundClip, len(w.settings.Music)), "intro"
	tracks := make(map[string]profile.Track)
	for role, track := range w.settings.Music {
		if track.Audio != nil {
			tracks[role] = track
		}
	}
	found := w.found
	go func() {
		for role, track := range tracks {
			found <- foundClip{role, viewClip(ctx, "", track)}
		}
	}()
}

func (w *clipEditor) tick(c *guigui.Context) {
	if w.focus {
		c.SetFocused(&w.input, true)
		w.input.SelectAll()
		w.focus = false
	}
	select {
	case f := <-w.found:
		if _, replaced := w.views[f.role]; !replaced && w.settings.Music[f.role].Audio != nil {
			w.views[f.role] = f.view
			if f.view.err != nil {
				*w.message = locale.Say(i18n.Message{ID: "clip-unreadable", Other: "{{.Name}}: Studio cannot read this clip."}, locale.With{"Name": w.settings.ClipName(f.role)})
			}
		}
		guigui.RequestRebuild()
	default:
	}
	if w.playing && !w.player.IsPlaying() {
		w.stop()
		guigui.RequestRebuild()
	}
	if w.player != nil {
		for _, bed := range w.beds.All() {
			guigui.RequestRedraw(bed)
		}
	}
}

// stop ends the playback and drops the samples.
func (w *clipEditor) stop() {
	if w.player != nil {
		w.player.PauseAndStopReading()
	}
	w.player, w.playing = nil, false
}

func (w *clipEditor) play(role string) {
	switch {
	case w.playing && w.role == role:
		w.player.PauseAndStopReading()
		w.playing = false
		return
	case w.player == nil || w.role != role:
		w.stop()
		player, err := clipPlayer(w.settings.Music[role])
		if err != nil {
			*w.message = err.Error()
			return
		}
		w.role, w.player = role, player
	}
	w.player.Play()
	w.playing = true
}

func (w *clipEditor) choose(role string) {
	w.stop()
	w.chooser.file(locale.Say(i18n.Message{
		ID:          "choose-clip-named",
		Description: "The title of a file chooser. Name is a clip, such as Intro.",
		Other:       "Choose {{.Name}}",
	}, locale.With{"Name": w.settings.ClipName(role)}), "", w.message, func(path string) {
		data, err := profile.ReadAsset(path)
		if err != nil {
			*w.message = err.Error()
			return
		}
		track := w.settings.Music[role]
		if !bytes.Equal(track.Audio, data) {
			track = profile.Track{Audio: data, Name: track.Name}
		}
		view := viewClip(context.Background(), "", track)
		if view.err != nil {
			*w.message = locale.Say(i18n.Message{
				ID:    "clip-too-large",
				Other: "{{.Name}}: choose a readable FLAC or PCM WAV file up to 16 MiB.",
			}, locale.With{"Name": w.settings.ClipName(role)})
			return
		}
		if _, known := w.settings.Music[role]; !known {
			w.first = len(clipRoles(*w.settings)) // Show the end, where a new bumper is.
		}
		w.settings.Music[role], w.views[role], w.role, *w.message = track, view, role, ""
	})
}

func (w *clipEditor) remove(role string) {
	w.stop()
	w.stopTyping()
	delete(w.settings.Music, role)
	delete(w.views, role)
	w.role = "intro"
}

// entry is where the voice starts, or the end of the clip until the producer
// chooses. The outro has none.
func (w *clipEditor) entry(role string) int {
	if role == "outro" {
		return -1
	}
	if cue := w.settings.Music[role].Cue; cue != nil {
		return *cue
	}
	return w.views[role].frames
}

func (w *clipEditor) setEntry(role string, frame int) {
	track := w.settings.Music[role]
	track.Cue = &frame
	w.settings.Music[role], w.role = track, role
}

func (w *clipEditor) edit(role, kind string) {
	if !w.commit() {
		return
	}
	w.typing, w.kind, w.role, w.focus = role, kind, role, true
	if kind == typeName {
		w.written = w.settings.ClipName(role)
	} else {
		w.written = fmt.Sprintf("%.6f", float64(w.entry(role))/float64(w.views[role].rate)) // Exact for each frame.
	}
	w.input.ForceSetValue(w.written)
}

func (w *clipEditor) stopTyping() bool {
	typing := w.typing != ""
	w.typing, *w.message = "", ""
	return typing
}

// commit takes the text field into the draft. It reports false and keeps the
// field when the text is not a time in the clip.
func (w *clipEditor) commit() bool {
	role := w.typing
	if role == "" {
		return true
	}
	track, value := w.settings.Music[role], strings.TrimSpace(w.written)
	if w.kind == typeName {
		track.Name = value
		if value == profile.UsualName(role) {
			track.Name = "" // The usual name follows the place of the bumper.
		}
	} else {
		view := w.views[role]
		seconds, err := strconv.ParseFloat(strings.Replace(strings.TrimSuffix(value, "s"), ",", ".", 1), 64)
		frame := int(math.Round(seconds * float64(view.rate)))
		if err != nil || frame < 0 || frame > view.frames {
			*w.message = locale.Say(i18n.Message{ID: "enter-a-time", Other: "Enter a time from 0 to {{.Seconds}} seconds."}, locale.With{"Seconds": locale.Decimal(float64(view.frames)/float64(view.rate), 3)})
			return false
		}
		if frame != w.entry(role) {
			track.Cue = &frame
		}
	}
	w.settings.Music[role] = track
	w.stopTyping()
	return true
}

func (w *clipEditor) build(ring *focusRing, a *guigui.ChildAdder) {
	roles := clipRoles(*w.settings)
	w.inView = max(1, min(w.inView, len(roles)))
	w.first = max(0, min(w.first, len(roles)-w.inView))
	w.parts.SetLen(partCount * len(roles))
	w.beds.SetLen(len(roles))
	if len(roles) > w.inView {
		w.up.act, w.down.act = nil, nil
		w.up.paint, w.down.paint = pageArrow(&w.up, "‹"), pageArrow(&w.down, "›")
		if w.first > 0 {
			w.up.act = func() { w.first-- }
		}
		if w.first+w.inView < len(roles) {
			w.down.act = func() { w.first++ }
		}
		ring.add(a, &w.up)
		ring.add(a, &w.down)
	}
	w.add.text, w.add.act = locale.Say(i18n.Message{
		ID:          "add-bumper",
		Description: "A bumper is a short piece of music between two segments.",
		Other:       "+ Add bumper",
	}), func() { w.choose(w.settings.NewBumper()) }
	ring.add(a, &w.add)
	for i := w.first; i < w.first+w.inView; i++ {
		w.buildClip(ring, a, i, roles[i])
	}
}

func (w *clipEditor) part(i, part int) *control { return w.parts.At(i*partCount + part) }

func (w *clipEditor) buildClip(ring *focusRing, a *guigui.ChildAdder, i int, role string) {
	choose := w.part(i, partChoose)
	choose.glyph, choose.text, choose.act = "folder", "", func() { w.choose(role) }
	if w.settings.Music[role].Audio == nil {
		choose.text = locale.Say(i18n.Message{ID: "choose-a-file", Other: "Choose a file…"})
		ring.add(a, choose)
		return
	}
	field := func(kind string, shown *control) {
		if w.typing != role || w.kind != kind {
			ring.add(a, shown)
			return
		}
		ring.field(a, &w.input)
		w.input.SetVerticalAlign(bw.VerticalAlignMiddle)
		w.input.OnValueChanged(func(_ *guigui.Context, value string, committed bool) {
			if w.typing != role || w.kind != kind {
				return
			}
			w.written = value
			if committed {
				w.commit()
			}
		})
	}
	if profile.BumperNumber(role) != 0 {
		name := w.part(i, partName)
		name.act = func() { w.edit(role, typeName) }
		name.paint = func(c liveCanvas, r image.Rectangle, over bool) {
			c.editable(r, over)
			c.put(c.fit(w.settings.ClipName(role), 1.15, true, r.Dx()-c.u/3), r.Min.X+c.u/4, (r.Min.Y+r.Max.Y)/2, 1.15, theme.ink, true, text.AlignStart)
		}
		field(typeName, name)
	}
	play, remove := w.part(i, partPlay), w.part(i, partRemove)
	play.glyph, play.act = "play", func() { w.play(role) }
	if w.playing && w.role == role {
		play.glyph = "pause"
	}
	remove.glyph, remove.act = "remove", func() { w.remove(role) }
	ring.add(a, play)
	ring.add(a, choose)
	ring.add(a, remove)
	bed := w.beds.At(i)
	bed.clips, bed.role = w, role
	a.AddWidget(bed)
	if role == "outro" || w.views[role].frames == 0 {
		return
	}
	entry := w.part(i, partEntry)
	entry.act = func() { w.edit(role, typeEntry) }
	entry.paint = func(c liveCanvas, r image.Rectangle, over bool) {
		c.editable(r, over)
		value, ink := locale.Say(notSetText), theme.subtle
		if frame := bed.shown(); w.settings.Music[role].Cue != nil || bed.dragging {
			value, ink = locale.Say(i18n.Message{ID: "seconds", Description: "Seconds.", Other: "{{.Seconds}} s"}, locale.With{"Seconds": locale.Decimal(float64(frame)/float64(w.views[role].rate), 3)}), theme.ink
		}
		c.put(value, r.Max.X-c.u/4, (r.Min.Y+r.Max.Y)/2, 1.25, ink, true, text.AlignEnd)
	}
	field(typeEntry, entry)
}

// editable shows that a value opens a text field.
func (c liveCanvas) editable(r image.Rectangle, over bool) {
	if over {
		c.box(r.Inset(1), theme.raised, theme.line, 1)
	}
}

func (w *clipEditor) cards(v editorPlan, u int) (top, lane int) {
	top = v.in.Min.Y + 9*u/4
	return top, (v.foot - top - u/2) / max(1, w.inView)
}

func (w *clipEditor) layout(c *guigui.Context, ring *focusRing, v editorPlan, l *guigui.ChildLayouter) {
	u := bw.UnitSize(c)
	in, roles := v.in, clipRoles(*w.settings)
	add := in.Max.X - wide(c, 5*u, &w.add)
	ring.place(l, &w.add, image.Rect(add, in.Min.Y, in.Max.X, in.Min.Y+5*u/4))
	ring.place(l, &w.up, image.Rect(add-5*u/2, in.Min.Y+u/8, add-3*u/2, in.Min.Y+9*u/8))
	ring.place(l, &w.down, image.Rect(add-3*u/2, in.Min.Y+u/8, add-u/2, in.Min.Y+9*u/8))
	top, lane := w.cards(v, u)
	if fit := min(len(roles), (v.foot-u/2-top)/(7*u/2)); fit != w.inView && fit > 0 {
		w.inView = fit
		guigui.RequestRebuild()
	}
	for n := range min(w.inView, w.parts.Len()/partCount-w.first) {
		i := w.first + n
		role := roles[i]
		r := image.Rect(in.Min.X, top+n*lane, in.Max.X, top+(n+1)*lane-u/2)
		middle := (r.Min.Y + r.Max.Y) / 2
		if w.settings.Music[role].Audio == nil {
			x := (r.Min.X + r.Max.X) / 2
			half := wide(c, 6*u, w.part(i, partChoose)) / 2
			ring.place(l, w.part(i, partChoose), image.Rect(x-half, middle-5*u/8, x+half, middle+5*u/8))
			continue
		}
		for k := range 3 {
			x := r.Min.X + 3*u/4 + k*3*u/2
			ring.place(l, w.part(i, partPlay+k), image.Rect(x, middle, x+5*u/4, middle+5*u/4))
		}
		field := func(kind string, shown *control, r image.Rectangle) {
			if w.typing == role && w.kind == kind {
				ring.place(l, &w.input, r)
			} else {
				ring.place(l, shown, r)
			}
		}
		field(typeName, w.part(i, partName), image.Rect(r.Min.X+u/2, middle-5*u/4, r.Min.X+23*u/4, middle-u/8))
		field(typeEntry, w.part(i, partEntry), image.Rect(r.Max.X-9*u/2, middle-u/8, r.Max.X-u/2, middle+u))
		bed := image.Rect(r.Min.X+6*u, r.Min.Y+u/2, r.Max.X-5*u, r.Max.Y-u/4)
		l.LayoutWidget(w.beds.At(i), bed.Inset(-u/4))
	}
}

func (w *clipEditor) draw(c liveCanvas, v editorPlan) {
	u, roles := c.u, clipRoles(*w.settings)
	top, lane := w.cards(v, u)
	for n, role := range roles[w.first:min(len(roles), w.first+w.inView)] {
		r, edge := image.Rect(v.in.Min.X, top+n*lane, v.in.Max.X, top+(n+1)*lane-u/2), theme.line
		if role == w.role {
			edge = theme.music.fill
		}
		c.box(r, theme.chrome, edge, 1)
		middle := (r.Min.Y + r.Max.Y) / 2
		empty := w.settings.Music[role].Audio == nil
		if profile.BumperNumber(role) == 0 {
			y := middle - 3*u/5
			if empty {
				y = middle
			}
			c.put(w.settings.ClipName(role), r.Min.X+3*u/4, y, 1.15, theme.ink, true, text.AlignStart)
		}
		aside := func(value string, y int, clr color.RGBA) {
			lines := c.lines(value, 0.95, 17*u/4, 2)
			for i, line := range lines {
				c.put(line, r.Max.X-3*u/4, y+(2*i-len(lines)+1)*3*u/8, 0.95, clr, false, text.AlignEnd)
			}
		}
		switch {
		case empty:
			aside(locale.Say(i18n.Message{ID: "flac-or-wav", Other: "FLAC or WAV"}), middle, theme.subtle)
		case role == "outro":
			aside(locale.Say(i18n.Message{ID: "ends-the-show", Other: "Ends the show"}), middle, theme.subtle)
		default:
			aside(locale.Say(i18n.Message{
				ID:          "voice-starts",
				Description: "The time in the music at which the voice starts.",
				Other:       "Voice starts",
			}), middle-3*u/5, theme.sync.text)
		}
	}
}

// A cueBed is the waveform of one clip, with a handle for the voice entry.
type cueBed struct {
	guigui.DefaultWidget
	clips    *clipEditor
	role     string
	dragging bool
	at       int
}

func (b *cueBed) shown() int {
	if b.dragging {
		return b.at
	}
	return b.clips.entry(b.role)
}

func (b *cueBed) wave(ctx *guigui.Context, r *guigui.WidgetBounds) image.Rectangle {
	return r.Bounds().Inset(bw.UnitSize(ctx) / 4)
}

func (b *cueBed) canDrag() bool { return b.role != "outro" && b.clips.views[b.role].frames > 0 }

func (b *cueBed) CursorShape(_ *guigui.Context, r *guigui.WidgetBounds) (ebiten.CursorShapeType, bool) {
	return ebiten.CursorShapeEWResize, b.canDrag() && (b.dragging || r.IsHitAtCursor())
}

func (b *cueBed) HandlePointingInput(c *guigui.Context, r *guigui.WidgetBounds) guigui.HandleInputResult {
	if !b.dragging && (!b.canDrag() || !inpututil.IsMouseButtonJustPressed(ebiten.MouseButtonLeft) || !r.IsHitAtCursor()) {
		return guigui.HandleInputResult{}
	}
	w := b.clips
	if !b.dragging {
		w.stop()
		if !w.commit() {
			w.stopTyping() // The handle gives a better answer.
		}
	}
	if b.dragging && inpututil.IsMouseButtonJustReleased(ebiten.MouseButtonLeft) {
		w.setEntry(b.role, b.at)
		b.dragging = false
	} else {
		x, _ := ebiten.CursorPosition()
		b.at = cueFrame(b.wave(c, r), x, w.views[b.role].frames, w.entry(b.role))
		b.dragging = ebiten.IsMouseButtonPressed(ebiten.MouseButtonLeft)
	}
	return guigui.HandleInputByWidget(b)
}

func (b *cueBed) Draw(ctx *guigui.Context, r *guigui.WidgetBounds, dst *ebiten.Image) {
	w, u, wave := b.clips, bw.UnitSize(ctx), b.wave(ctx, r)
	c, view := liveCanvas{ctx: ctx, dst: dst, u: u}, w.views[b.role]
	c.fill(wave, theme.paper)
	if view.frames == 0 {
		return
	}
	drawClipWave(dst, wave, view.peaks, max(3, u/8))
	if b.role != "outro" {
		drawCue(dst, wave, b.shown(), view.frames, u)
	}
	if w.player != nil && w.role == b.role {
		x := wave.Min.X + media.Frames(int(w.player.Position())*view.rate/int(time.Second), view.frames, wave.Dx()-1)
		c.fill(image.Rect(min(x, wave.Max.X-2), wave.Min.Y, min(x, wave.Max.X-2)+2, wave.Max.Y), theme.ink)
	}
}

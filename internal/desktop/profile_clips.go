package desktop

import (
	"bytes"
	"context"
	"encoding/binary"
	"fmt"
	"image"
	"math"
	"time"

	"github.com/guigui-gui/guigui"
	bw "github.com/guigui-gui/guigui/basicwidget"
	"github.com/hajimehoshi/ebiten/v2"
	"github.com/hajimehoshi/ebiten/v2/audio"
	"github.com/hajimehoshi/ebiten/v2/inpututil"
	"github.com/hajimehoshi/ebiten/v2/vector"
	"github.com/linuxmatters/jive-studio/internal/media"
	"github.com/linuxmatters/jive-studio/internal/profile"
)

// Keep only the selected clip decoded. The draft holds native-frame cues
// even when playback needs to resample the audio.
type profileClipEditor struct {
	guigui.DefaultWidget
	settings                               *profile.Settings
	chooser                                *fileChooser
	message                                *string
	role                                   string
	list                                   bw.List[string]
	add, choose, remove, rewind, play, end tool
	title, detail, entry, seconds          bw.Text
	name                                   bw.TextInput
	frame                                  bw.NumberInput
	ruler                                  cueRuler
	wave                                   image.Rectangle
	peaks                                  []float32
	player                                 *audio.Player
	frames, rate, generation               int
	playing, dragging                      bool
	dragAt                                 int
}

func (w *profileClipEditor) pause() {
	if w.player != nil {
		w.player.PauseAndStopReading()
	}
	w.playing = false
}

func (w *profileClipEditor) load(role string, track profile.Track) bool {
	var peaks []float32
	var player *audio.Player
	var frames, rate int
	if track.Audio != nil {
		samples, hz, err := track.Decode(context.Background())
		if err != nil {
			*w.message = w.settings.ClipName(role) + ": choose a readable FLAC or PCM WAV file up to 16 MiB."
			return false
		}
		frames, rate = len(samples[0]), hz
		peaks = clipPeaks(samples)
		// A mono track goes to both speakers. Stream the resampling so
		// even a low-rate file needs only its native number of frames.
		pcm := make([]byte, frames*8)
		for i, left := range samples[0] {
			binary.LittleEndian.PutUint32(pcm[i*8:], math.Float32bits(left))
			binary.LittleEndian.PutUint32(pcm[i*8+4:], math.Float32bits(samples[len(samples)-1][i]))
		}
		ctx := audio.CurrentContext()
		if ctx == nil {
			ctx = audio.NewContext(playbackRate) // No project open yet.
		}
		player, err = ctx.NewPlayerF32(audio.ResampleReaderF32(bytes.NewReader(pcm), int64(len(pcm)), rate, playbackRate))
		if err != nil {
			*w.message = err.Error()
			return false
		}
	}
	w.pause()
	w.role, w.player, w.peaks, w.rate, w.frames = role, player, peaks, rate, frames
	w.generation++
	w.dragging, *w.message = false, ""
	return true
}

func (w *profileClipEditor) chooseClip(role string) {
	w.pause()
	w.chooser.file("Choose "+w.settings.ClipName(role), "", w.message, func(path string) {
		data, err := profile.ReadAsset(path)
		if err != nil {
			*w.message = err.Error()
			return
		}
		track := w.settings.Music[role]
		if !bytes.Equal(track.Audio, data) {
			track = profile.Track{Audio: data, Name: track.Name}
		}
		if w.load(role, track) {
			w.settings.Music[role] = track
		}
	})
}

func (w *profileClipEditor) voiceEntry() int {
	if w.dragging {
		return w.dragAt
	}
	return w.savedEntry()
}

func (w *profileClipEditor) savedEntry() int {
	if w.role == "outro" {
		return -1
	}
	if cue := w.settings.Music[w.role].Cue; cue != nil {
		return *cue
	}
	return w.frames
}

func (w *profileClipEditor) setEntry(frame int) {
	track := w.settings.Music[w.role]
	track.Cue = &frame
	w.settings.Music[w.role] = track
}

func (w *profileClipEditor) Build(c *guigui.Context, a *guigui.ChildAdder) error {
	s := w.settings
	if w.role == "" {
		w.load("intro", s.Music["intro"])
	}
	a.AddWidget(&w.list)
	items := []bw.ListItem[string]{{Text: "Intro", Value: "intro"}}
	for _, role := range s.Bumpers() {
		items = append(items, bw.ListItem[string]{Text: s.ClipName(role), Value: role})
	}
	w.list.SetItems(append(items, bw.ListItem[string]{Text: "Outro", Value: "outro"}))
	w.list.SetStyle(bw.ListStyleSidebar)
	w.list.SetItemHeight(3 * bw.UnitSize(c) / 2)
	if i := w.list.IndexByValue(w.role); w.list.SelectedItemIndex() != i {
		w.list.SelectItemByIndex(i)
		w.list.EnsureItemVisibleByIndex(i)
	}
	w.list.OnItemSelected(func(_ *guigui.Context, i int) {
		if item, ok := w.list.ItemByIndex(i); ok && item.Value != w.role {
			w.load(item.Value, s.Music[item.Value])
		}
	})
	w.add.add(c, a, "", "+ Add bumper", "Choose a FLAC or WAV file", true, func() { w.chooseClip(s.NewBumper()) })
	role := w.role
	a.AddWidget(&w.detail)
	if w.player == nil {
		w.choose.add(c, a, "folder", "Choose "+role+"…", "Choose a FLAC or WAV file", true, func() { w.chooseClip(role) })
		label(&w.detail, "FLAC or WAV up to 16 MiB", theme.subtle, 1, false)
		w.detail.SetHorizontalAlign(bw.HorizontalAlignCenter)
		return nil
	}
	glyph, action := "play", "Play clip"
	if w.playing {
		glyph, action = "pause", "Pause"
	} else if w.player.Position() > 0 {
		action = "Resume"
	}
	w.rewind.add(c, a, "previous", "", "Return to clip start", true, func() {
		if err := w.player.Rewind(); err != nil {
			*w.message = err.Error()
		}
		guigui.RequestRedraw(w)
	})
	w.play.add(c, a, glyph, action, "Listen to this clip", true, func() {
		if w.playing {
			w.pause()
		} else {
			w.player.Play()
			w.playing = true
		}
	})
	a.AddWidget(&w.title)
	if profile.BumperNumber(role) != 0 {
		label(&w.title, "Name", theme.ink, 1, true)
		a.AddWidget(&w.name)
		w.name.SetVerticalAlign(bw.VerticalAlignMiddle)
		w.name.SetPlaceholder(s.ClipName(role))
		w.name.SetValue(s.Music[role].Name)
		w.name.OnValueChanged(func(_ *guigui.Context, name string, _ bool) {
			track := s.Music[role]
			track.Name = name
			s.Music[role] = track
		})
	} else {
		label(&w.title, s.ClipName(role), theme.ink, 1, true)
	}
	label(&w.detail, fmt.Sprintf("%.3f s", float64(w.frames)/float64(w.rate)), theme.subtle, 1, false)
	w.detail.SetHorizontalAlign(bw.HorizontalAlignEnd)
	w.choose.add(c, a, "folder", "Replace…", "Replace the audio and reset voice entry", true, func() { w.chooseClip(role) })
	w.remove.add(c, a, "remove", "", "Remove "+s.ClipName(role)+" from this draft", true, func() {
		next := role
		if profile.BumperNumber(role) != 0 {
			prev, _ := w.list.ItemByIndex(w.list.IndexByValue(role) - 1)
			next = prev.Value
		}
		delete(s.Music, role)
		w.load(next, s.Music[next])
	})
	w.ruler.build(a, 0, w.frames, w.rate)
	if role != "outro" {
		a.AddWidget(&w.entry)
		a.AddWidget(&w.seconds)
		a.AddWidget(&w.frame)
		frame := w.voiceEntry()
		label(&w.entry, "Voice entry point", theme.sync.text, 1, true)
		label(&w.seconds, fmt.Sprintf("%.6f s   ·   Frame", float64(frame)/float64(w.rate)), theme.ink, 1, false)
		w.frame.SetMinimumValue(0)
		w.frame.SetMaximumValue(w.frames)
		w.frame.SetValue(frame)
		w.frame.OnValueChanged(func(_ *guigui.Context, v int, _ bool) { w.setEntry(v) })
		end := "Start voice at clip end"
		if s.Music[role].Cue == nil && !w.dragging {
			end = "Confirm clip end"
			label(&w.entry, "Voice entry point   ·   Automatic", theme.sync.text, 1, true)
		}
		w.end.add(c, a, "restore", end, "Set the default entry for new assignments", true, func() { w.setEntry(w.frames) })
	}
	return nil
}

func (w *profileClipEditor) Layout(c *guigui.Context, b *guigui.WidgetBounds, l *guigui.ChildLayouter) {
	u := bw.UnitSize(c)
	rect := b.Bounds()
	h, row := rect.Dy(), 5*u/4
	box := func(x, y, width, height int) image.Rectangle {
		return image.Rect(x, y, x+width, y+height).Add(rect.Min)
	}
	l.LayoutWidget(&w.list, box(0, 0, 7*u, h-7*u/4))
	w.add.place(l, box(0, h-row, 7*u, row))
	rect.Min.X += 8 * u
	width := rect.Dx()
	if w.player == nil {
		w.choose.place(l, box((width-7*u)/2, h/2-row, 7*u, row))
		l.LayoutWidget(&w.detail, box(0, h/2, width, row))
		return
	}
	w.rewind.place(l, box(0, 0, 3*u/2, row))
	w.play.place(l, box(7*u/4, 0, 4*u, row))
	l.LayoutWidget(&w.title, box(25*u/4, 0, 2*u, row))
	if profile.BumperNumber(w.role) != 0 {
		l.LayoutWidget(&w.name, box(33*u/4, 0, width-18*u, row))
	}
	l.LayoutWidget(&w.detail, box(width-19*u/2, 0, 3*u, row))
	w.choose.place(l, box(width-6*u, 0, 17*u/4, row))
	w.remove.place(l, box(width-3*u/2, 0, 3*u/2, row))
	bottom := h
	if w.role != "outro" {
		bottom -= 9 * u / 4
		l.LayoutWidget(&w.entry, box(0, bottom, width-9*u, u))
		l.LayoutWidget(&w.seconds, box(0, h-row, 7*u, row))
		l.LayoutWidget(&w.frame, box(7*u, h-row, 5*u, row))
		w.end.place(l, box(width-8*u, h-7*u/4, 8*u, row))
	}
	ticks := bw.LineHeight(c) + u/3
	w.wave = box(u/4, 2*u, width-u/2, bottom-2*u-ticks)
	l.LayoutWidget(&w.ruler, box(u/4, bottom-ticks, width-u/2, ticks))
}

func (w *profileClipEditor) overWave(c *guigui.Context, b *guigui.WidgetBounds) bool {
	return w.player != nil && w.role != "outro" && b.IsHitAtCursor() && image.Pt(ebiten.CursorPosition()).In(w.wave.Inset(-bw.UnitSize(c)/4))
}

func (w *profileClipEditor) CursorShape(c *guigui.Context, b *guigui.WidgetBounds) (ebiten.CursorShapeType, bool) {
	return ebiten.CursorShapeEWResize, w.dragging || w.overWave(c, b)
}

func (w *profileClipEditor) HandlePointingInput(c *guigui.Context, b *guigui.WidgetBounds) guigui.HandleInputResult {
	if !w.dragging {
		if !inpututil.IsMouseButtonJustPressed(ebiten.MouseButtonLeft) || !w.overWave(c, b) {
			return guigui.HandleInputResult{}
		}
		w.pause()
		c.SetFocused(&w.list, true)
	}
	if w.dragging && inpututil.IsMouseButtonJustReleased(ebiten.MouseButtonLeft) {
		w.setEntry(w.dragAt)
		w.dragging = false
	} else {
		x, _ := ebiten.CursorPosition()
		w.dragAt = cueFrame(w.wave, x, w.frames, w.savedEntry())
		w.dragging = ebiten.IsMouseButtonPressed(ebiten.MouseButtonLeft)
	}
	return guigui.HandleInputByWidget(w)
}

func (w *profileClipEditor) WriteStateKey(_ *guigui.Context, k *guigui.StateKeyWriter) {
	k.WriteInt(w.generation)
	k.WriteInt(w.voiceEntry())
	k.WriteBool(w.playing)
}

func (w *profileClipEditor) Tick(_ *guigui.Context, _ *guigui.WidgetBounds) error {
	if w.playing {
		if !w.player.IsPlaying() {
			w.playing = false
			if err := w.player.Rewind(); err != nil {
				*w.message = err.Error()
			}
		}
		guigui.RequestRedraw(w)
	}
	return nil
}

func (w *profileClipEditor) Draw(c *guigui.Context, _ *guigui.WidgetBounds, dst *ebiten.Image) {
	if w.player == nil {
		return
	}
	u := bw.UnitSize(c)
	step := max(2, u/10)
	r := w.wave
	vector.FillRect(dst, float32(r.Min.X), float32(r.Min.Y), float32(r.Dx()), float32(r.Dy()), theme.paper, false)
	drawClipWave(dst, r, w.peaks, step)
	drawCue(dst, r, w.voiceEntry(), w.frames, u)
	if pos := w.player.Position(); pos > 0 {
		x := min(r.Max.X-step, r.Min.X+media.Frames(int(pos)*w.rate/int(time.Second), w.frames, r.Dx()-1))
		vector.FillRect(dst, float32(x), float32(r.Min.Y), float32(step), float32(r.Dy()), theme.ink, false)
	}
}

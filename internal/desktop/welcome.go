package desktop

import (
	"image"
	"math"

	"github.com/guigui-gui/guigui"
	bw "github.com/guigui-gui/guigui/basicwidget"
	"github.com/guigui-gui/guigui/basicwidget/basicwidgetdraw"
	"github.com/hajimehoshi/ebiten/v2"
	"github.com/hajimehoshi/ebiten/v2/text/v2"
	"github.com/linuxmatters/jive-studio/internal/locale"
	"github.com/nicksnyder/go-i18n/v2/i18n"
)

// welcome fills the window until a project is open. It also stays behind the
// card that shows the progress of an import.
type welcome struct {
	guigui.DefaultWidget
	root            *importer
	ring            focusRing
	begin, resume   control
	profiles, model control
	help, quit      control
	language        languagePicker
	ticks           int
}

func (w *welcome) Tick(c *guigui.Context, _ *guigui.WidgetBounds) error {
	// An idle window in the background must stay quiet.
	if ebiten.IsFocused() {
		w.ticks++
		if w.ticks%2 == 0 {
			guigui.RequestRedraw(w)
		}
	}
	if w.root.front() {
		w.ring.keys(c)
	}
	return nil
}

func (w *welcome) WriteStateKey(_ *guigui.Context, k *guigui.StateKeyWriter) {
	k.WriteBool(w.root.pending != nil)
	k.WriteString(w.root.message)
	k.WriteBool(w.language.menu.IsOpen())
	w.ring.writeStateKey(k)
}

func (w *welcome) Build(_ *guigui.Context, a *guigui.ChildAdder) error {
	v := w.root
	w.ring.reset()
	w.help.glyph, w.help.act = "help", v.toggleHelp
	w.quit.act = v.leaving.request
	w.quit.paint = func(c liveCanvas, r image.Rectangle, over bool) {
		surface := theme.end.wash
		if over {
			surface = blend(surface, theme.end.fill, 0.25)
		}
		c.box(r, surface, blend(theme.line, theme.end.fill, 0.4), 1)
		c.glyph("quit", r.Min.Add(r.Size().Div(2)), 4*c.u/5, theme.end.text)
	}
	w.language.build(v, a)
	if v.pending != nil {
		a.AddWidget(&w.language.button)
		a.AddWidget(&w.help)
		a.AddWidget(&w.quit)
		return nil
	}
	w.begin.act = func() { v.project.show(nil) }
	w.begin.paint = welcomeCard("microphone", locale.Say(newProjectText), locale.Say(i18n.Message{
		ID:          "welcome-new-project",
		Description: "Two short lines on a card.",
		Other:       "Start from your recordings, one\nFLAC or WAV for each presenter.",
	}), func() tone { return theme.accent })
	w.resume.act = v.chooseProject
	w.resume.paint = welcomeCard("folder", locale.Say(openProjectText), locale.Say(i18n.Message{
		ID:          "welcome-open-project",
		Description: "Two short lines on a card.",
		Other:       "Carry on with a .jive project\nthat you saved earlier.",
	}), func() tone { return theme.sync })
	w.profiles.glyph, w.profiles.text = "cover", locale.Say(profilesTitle)
	w.profiles.act = func() { v.profiles.open(nil) }
	w.model.glyph, w.model.text = "waveform", locale.Say(modelsTitle)
	w.model.act = v.showModels
	for _, button := range []*control{&w.begin, &w.resume, &w.profiles, &w.model, &w.language.button, &w.help, &w.quit} {
		w.ring.add(a, button)
	}
	return nil
}

func welcomeCard(glyph, title, about string, colour func() tone) func(liveCanvas, image.Rectangle, bool) {
	return func(c liveCanvas, r image.Rectangle, over bool) {
		u, tone, strength := c.u, colour(), 0.55
		if over {
			strength = 1
		}
		c.box(r, theme.chrome, blend(theme.line, tone.fill, strength), 1)
		icon := image.Rect(u, u, 3*u, 3*u).Add(r.Min)
		basicwidgetdraw.DrawRoundedRect(c.ctx, c.dst, icon, tone.wash, u/2)
		c.glyph(glyph, icon.Min.Add(image.Pt(u, u)), 5*u/4, tone.fill)
		c.put(title, r.Min.X+15*u/4, r.Min.Y+2*u, 1.55, theme.ink, true, text.AlignStart)
		for i, line := range c.lines(about, 1.05, r.Dx()-2*u, 2) {
			c.put(line, r.Min.X+u, r.Min.Y+(17+4*i)*u/4, 1.05, theme.subtle, false, text.AlignStart)
		}
	}
}

// arrange returns the middle of the window and the top of the two parts.
func (w *welcome) arrange(r image.Rectangle, u int) (middle, title, cards int) {
	title = r.Min.Y + max(u, (r.Dy()-20*u)/2)
	return (r.Min.X + r.Max.X) / 2, title, title + 8*u
}

func (w *welcome) Layout(c *guigui.Context, b *guigui.WidgetBounds, l *guigui.ChildLayouter) {
	help, quit := w.root.corner(c, b.Bounds())
	w.ring.place(l, &w.help, help)
	w.ring.place(l, &w.quit, quit)
	u := bw.UnitSize(c)
	language := w.language.room(c, image.Rect(help.Min.X-10*u, help.Min.Y, help.Min.X-u/4, help.Max.Y))
	w.language.place(l, language)
	w.ring.mark(&w.language.button, language)
	if w.root.pending != nil {
		return
	}
	x, _, y := w.arrange(b.Bounds(), u)
	w.ring.place(l, &w.begin, image.Rect(x-27*u/2, y, x-u/2, y+7*u))
	w.ring.place(l, &w.resume, image.Rect(x+u/2, y, x+27*u/2, y+7*u))
	y += 7*u + 9*u/4
	half := wide(c, wide(c, 31*u/4, &w.profiles), &w.model)
	w.ring.place(l, &w.profiles, image.Rect(x-u/4-half, y, x-u/4, y+5*u/4))
	w.ring.place(l, &w.model, image.Rect(x+u/4, y, x+u/4+half, y+5*u/4))
}

func (w *welcome) Draw(ctx *guigui.Context, b *guigui.WidgetBounds, dst *ebiten.Image) {
	r, u := b.Bounds(), bw.UnitSize(ctx)
	c := liveCanvas{ctx: ctx, dst: dst, u: u}
	c.fill(r, theme.paper)
	w.backdrop(c, r)
	if w.root.pending != nil {
		return
	}
	x, y, cards := w.arrange(r, u)
	drawStudioIcon(dst, image.Pt(x, y+2*u), 4*u)
	c.put("Jive Studio", x, y+5*u, 2.6, theme.ink, true, text.AlignCenter)
	version := locale.Say(i18n.Message{ID: "version", Other: "Version {{.Version}}"}, locale.With{"Version": w.root.version})
	if w.root.version == "dev" {
		version = locale.Say(i18n.Message{ID: "development-version", Other: "Development version"})
	}
	c.put(version, x, y+13*u/2, 1, theme.subtle, false, text.AlignCenter)
	if w.root.message == "" {
		c.put(locale.Say(i18n.Message{
			ID:    "or-drop-recordings-or-a-project-anywhere-in",
			Other: "or drop recordings or a project anywhere in this window",
		}), x, cards+8*u, 1.05, theme.subtle, false, text.AlignCenter)
	} else {
		c.note(w.root.message, x, cards+8*u, 27*u, theme.warning.text, text.AlignCenter)
	}
	w.ring.draw(c)
}

// The backdrop is a slow waveform for each of three presenters. It fades
// towards the middle, where the text is.
func (w *welcome) backdrop(c liveCanvas, r image.Rectangle) {
	step, height := c.u/5, r.Dy()/5
	for i := range 3 {
		middle := r.Min.Y + r.Dy()*(i+1)/4 + height/3
		moved := float64(w.ticks) / 60 * float64(i+1)
		first := int(moved)
		shift := int((moved - float64(first)) * float64(step))
		for n := 0; n*step-shift < r.Dx(); n++ {
			x := n*step - shift
			away := math.Abs(2*float64(x)/float64(r.Dx()) - 1)
			strength := 0.55 * max(0, min(1, (away-0.5)*2.4))
			if strength == 0 {
				continue
			}
			h := max(2, int(murmur(n+first, i+1)*float64(height)))
			c.fill(image.Rect(r.Min.X+x, middle-h/2, r.Min.X+x+step-2, middle-h/2+h), blend(theme.paper, theme.presenter(i).fill, strength))
		}
	}
}

// murmur looks like speech: phrases with pauses, different for each voice.
func murmur(i, voice int) float64 {
	x, s := float64(i), float64(voice)
	phrase := math.Sin(x/17+s*2.1) + 0.7*math.Sin(x/7.3+s*5) + 0.4*math.Sin(x/41+s)
	if phrase < -0.15 {
		return 0.03
	}
	noise := math.Abs(math.Sin(x*12.9898+s*78.233) * 43758.5453)
	noise -= math.Floor(noise)
	return min(1, (0.25+0.5*noise)*(0.5+0.35*phrase))
}

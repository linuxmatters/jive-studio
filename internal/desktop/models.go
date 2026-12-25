package desktop

import (
	"context"
	"errors"
	"image"
	"image/color"
	"net/url"
	"os"
	"path/filepath"
	"slices"
	"sync/atomic"
	"time"

	"github.com/guigui-gui/guigui"
	bw "github.com/guigui-gui/guigui/basicwidget"
	"github.com/hajimehoshi/ebiten/v2"
	"github.com/hajimehoshi/ebiten/v2/inpututil"
	"github.com/hajimehoshi/ebiten/v2/text/v2"
	"github.com/linuxmatters/jive-studio/internal/locale"
	"github.com/linuxmatters/jive-studio/internal/review"
	"github.com/linuxmatters/jive-studio/internal/transcription"
	"github.com/nicksnyder/go-i18n/v2/i18n"
)

var modelsTitle = i18n.Message{ID: "transcription-models", Other: "Transcription models"}

// modelPanel is the screen that compares the two models. It is a popup that
// fills the window, so the project behind it keeps its place.
type modelPanel struct {
	guigui.DefaultWidget
	root          *importer
	popup         bw.Popup
	ring          focusRing
	ctx           context.Context
	dir, active   string
	status, retry string // What failed, and for which model.
	confirm       string // The model that the producer may remove.
	damaged       string // A model file that failed verification.
	language      string // For new projects.
	prepared      []string
	cards         [2]modelCard
	done          control
	pending       <-chan string
	cancel        context.CancelFunc
	current       transcription.Model
	received      atomic.Int64
	started       time.Time
	ticks         int
}

type modelCard struct {
	model         transcription.Model
	installed     bool
	act, other    control
	name, heading string
	advice        string
	wrong         []int // The wrong words among 100, at places that look like speech.
	speed         float64
}

func modelName(id string) string {
	switch id {
	case "cohere":
		return "Cohere Transcribe 2"
	case "nano":
		return "Cohere Transcribe 2 Nano"
	}
	return id
}

var languageNames = map[string]i18n.Message{
	"ar": {ID: "arabic", Description: "A language.", Other: "Arabic"},
	"de": {ID: "german", Description: "A language.", Other: "German"},
	"el": {ID: "greek", Description: "A language.", Other: "Greek"},
	"en": {ID: "english", Description: "A language.", Other: "English"},
	"es": {ID: "spanish", Description: "A language.", Other: "Spanish"},
	"fr": {ID: "french", Description: "A language.", Other: "French"},
	"it": {ID: "italian", Description: "A language.", Other: "Italian"},
	"ja": {ID: "japanese", Description: "A language.", Other: "Japanese"},
	"ko": {ID: "korean", Description: "A language.", Other: "Korean"},
	"nl": {ID: "dutch", Description: "A language.", Other: "Dutch"},
	"pl": {ID: "polish", Description: "A language.", Other: "Polish"},
	"pt": {ID: "portuguese", Description: "A language.", Other: "Portuguese"},
	"vi": {ID: "vietnamese", Description: "A language.", Other: "Vietnamese"},
	"zh": {ID: "chinese", Description: "A language.", Other: "Chinese"},
}

func languageName(code string) string {
	if name, ok := languageNames[code]; ok {
		return locale.Say(name)
	}
	return code
}

// findModels looks at the models on this computer again.
func (v *importer) findModels() error {
	dir, err := transcription.ModelDir()
	if err != nil {
		return err
	}
	v.catalogue.ctx, v.catalogue.dir = v.ctx, dir
	if v.catalogue.pending == nil {
		v.catalogue.refresh()
	}
	return nil
}

func (v *importer) showModels() {
	p := &v.catalogue
	if p.pending == nil {
		p.status, p.retry = "", ""
	}
	if err := v.findModels(); err != nil {
		if v.child.session != nil {
			v.child.notice = err.Error()
		} else {
			v.message = err.Error()
		}
		return
	}
	p.confirm, p.prepared, p.language = "", nil, newLanguage()
	if v.project.open {
		p.language = v.project.language
	}
	if v.child.session != nil {
		v.child.player.Pause()
		v.child.endPreview()
		tracks := v.child.session.Tracks
		if prep := tracks[0].Preparation; prep.Model != "" {
			scope := i18n.Message{
				ID:    "model-this-project",
				Other: "This project: {{.Model}}",
			}
			if slices.ContainsFunc(tracks, func(t review.Track) bool { return t.Preparation != prep }) {
				scope = i18n.Message{
					ID:    "model-first-microphone",
					Other: "First recording: {{.Model}}",
				}
			}
			p.prepared = []string{locale.Say(scope, locale.With{"Model": modelName(prep.Model)}), languageName(prep.Language), prep.Runtime, prep.Device}
		}
	}
	p.ring = focusRing{}
	p.popup.SetOpen(true)
}

// A modelState describes the transcription model to New project.
type modelState struct {
	glyph        string
	colour       color.RGBA
	text, action string
	act          func()
	note         string // What failed, beside the action that tries again.
	done         float64
}

func (p *modelPanel) state() modelState {
	name := modelName(p.current.ID)
	switch {
	case p.pending != nil:
		s := modelState{glyph: "download", colour: theme.accent.fill, text: locale.Say(i18n.Message{
			ID:          "checking-model-name",
			Description: "Studio checks the file of a transcription model.",
			Other:       "Checking {{.Model}}",
		}, locale.With{"Model": name}), action: locale.Say(cancelText), act: p.cancel}
		if n := p.received.Load(); n > 0 {
			s.text = locale.Say(sizeOfSizeText, locale.With{"Size": fileSize(n), "Total": fileSize(p.current.Bytes)})
			s.done = float64(n) / float64(p.current.Bytes)
		}
		return s
	case p.active != "":
		return modelState{glyph: "check", colour: theme.accent.fill, text: locale.Say(i18n.Message{ID: "model-ready", Other: "{{.Model}} is ready"}, locale.With{"Model": modelName(p.active)})}
	}
	m := transcription.DesktopModels[0]
	s := modelState{glyph: "waveform", colour: theme.subtle, text: locale.Say(i18n.Message{ID: "studio-needs-a-model", Other: "Studio needs a model"}), action: locale.Say(i18n.Message{
		ID:          "download-size",
		Description: "A button. Size is a file size.",
		Other:       "Download {{.Size}}",
	}, locale.With{"Size": fileSize(m.Bytes)}), note: p.status}
	for i := range p.cards {
		if r := &p.cards[i]; r.installed && r.model.ID != p.damaged {
			m, s.text, s.action = r.model, modelName(r.model.ID), locale.Say(i18n.Message{ID: "use-this-model", Other: "Use this model"})
			break
		}
	}
	if p.status != "" {
		s.action = locale.Say(tryAgainText)
	}
	s.act = func() { p.choose(m) }
	return s
}

func fileSize(n int64) string {
	if n < 1e9 {
		return locale.Say(i18n.Message{ID: "megabytes", Other: "{{.Size}} MB"}, locale.With{"Size": n / 1e6})
	}
	return locale.Say(i18n.Message{ID: "gigabytes", Other: "{{.Size}} GB"}, locale.With{"Size": locale.Decimal(float64(n)/1e9, 2)})
}

func (p *modelPanel) writeProgress(k *guigui.StateKeyWriter) {
	k.WriteBool(p.pending != nil)
	k.WriteInt64(p.received.Load() / 1e6)
	k.WriteString(p.status)
	k.WriteString(p.active)
}

func (p *modelPanel) refresh() {
	p.active = transcription.Selected(p.dir).ID
	// Only the two pinned files in Studio's own directory can be removed.
	// Never follow a link or interpret the saved choice as a path.
	for i, m := range transcription.DesktopModels {
		info, err := os.Lstat(filepath.Join(p.dir, m.File))
		installed := err == nil && info.Mode().IsRegular()
		p.cards[i].model, p.cards[i].installed = m, installed
		if p.active != m.ID {
			continue
		}
		if !installed {
			p.active = ""
		} else if info.Size() != m.Bytes || p.damaged == m.ID {
			p.active, p.retry, p.damaged = "", m.ID, m.ID
			p.status = locale.Say(i18n.Message{
				ID:    "model-damaged",
				Other: "The file of {{.Model}} is damaged. Try again to replace it.",
			}, locale.With{"Model": modelName(m.ID)})
		}
	}
}

func (p *modelPanel) choose(m transcription.Model) {
	ctx, cancel := context.WithCancel(p.ctx)
	done := make(chan string, 1)
	p.pending, p.cancel, p.current = done, cancel, m
	damaged := p.damaged == m.ID
	p.damaged = ""
	p.received.Store(0)
	p.started = time.Now()
	p.status, p.retry, p.confirm = "", "", ""
	go func() {
		err := transcription.CheckRuntime(ctx)
		if err == nil && damaged {
			err = os.Remove(filepath.Join(p.dir, m.File))
		}
		if err == nil {
			err = m.Select(ctx, p.dir, p)
		}
		switch {
		case err == nil, errors.Is(err, context.Canceled):
			done <- ""
		default:
			if _, ok := errors.AsType[*url.Error](err); ok {
				done <- locale.Say(i18n.Message{
					ID:    "could-not-reach-the-model-source-check-your",
					Other: "Could not reach the model source. Check your connection and try again.",
				})
				return
			}
			done <- locale.Say(i18n.Message{ID: "model-not-used", Other: "Could not use model: {{.Error}}"}, locale.With{"Error": err})
		}
	}()
}

func (p *modelPanel) Write(data []byte) (int, error) {
	p.received.Add(int64(len(data)))
	return len(data), nil
}

func (p *modelPanel) HandleButtonInput(*guigui.Context, *guigui.WidgetBounds) guigui.HandleInputResult {
	if inpututil.IsKeyJustPressed(ebiten.KeyEscape) {
		if p.confirm != "" {
			p.confirm = ""
		} else {
			p.popup.SetOpen(false)
		}
		return guigui.HandleInputByWidget(p)
	}
	return guigui.AbortHandlingInputByWidget(p)
}

// poll takes the result of a download. The producer can leave the screen that
// started it.
func (p *modelPanel) poll() {
	select {
	case status := <-p.pending:
		p.pending = nil
		p.cancel()
		p.received.Store(0)
		p.refresh()
		if status != "" {
			p.status, p.retry = status, p.current.ID
		}
		guigui.RequestRebuild()
	default:
	}
}

func (p *modelPanel) Tick(c *guigui.Context, _ *guigui.WidgetBounds) error {
	if p.pending != nil {
		p.ticks++
		if p.ticks%2 == 0 {
			guigui.RequestRedraw(p)
		}
	}
	if !p.root.leaving.popup.IsOpen() && !p.root.help.popup.IsOpen() {
		p.ring.keys(c)
	}
	return nil
}

func (p *modelPanel) WriteStateKey(_ *guigui.Context, k *guigui.StateKeyWriter) {
	p.writeProgress(k)
	k.WriteString(p.retry)
	k.WriteString(p.confirm)
	k.WriteString(p.language)
	for i := range p.cards {
		k.WriteBool(p.cards[i].installed)
	}
	p.ring.writeStateKey(k)
}

func (p *modelPanel) Build(c *guigui.Context, a *guigui.ChildAdder) error {
	if !p.ring.shown {
		c.SetFocused(p, true)
	}
	p.ring.reset()
	p.done.text, p.done.act = locale.Say(doneText), func() { p.popup.SetOpen(false) }
	p.ring.add(a, &p.done)
	// The publisher's average English word error rates are 4.39% and 5.22%, and
	// its speeds are 8,700 and 20,000 times real time. The sources are
	// https://cohere.com/blog/transcribe-2 and the two model cards.
	large, nano := &p.cards[0], &p.cards[1]
	large.name, large.heading, large.advice = "Transcribe 2", locale.Say(i18n.Message{ID: "most-accurate", Other: "Most accurate"}), locale.Say(i18n.Message{
		ID:    "best-for-noisy-rooms-and-accented-speech",
		Other: "Best for noisy rooms and accented speech.",
	})
	large.wrong, large.speed = []int{13, 38, 61, 86}, 1
	nano.name, nano.heading, nano.advice = "Transcribe 2 Nano", locale.Say(i18n.Message{ID: "smallest-and-fastest", Other: "Smallest and fastest"}), locale.Say(i18n.Message{
		ID:    "less-accurate-best-for-laptops-with-less-memory",
		Other: "Less accurate. Best for laptops with less memory.",
	})
	nano.wrong, nano.speed = []int{9, 27, 48, 66, 89}, 2.3
	for i := range p.cards {
		p.actions(&p.cards[i])
		p.ring.add(a, &p.cards[i].act)
		if p.cards[i].other.text != "" {
			p.ring.add(a, &p.cards[i].other)
		}
	}
	return nil
}

// actions gives a card its main button, and Remove when it has a file.
func (p *modelPanel) actions(r *modelCard) {
	m := r.model
	r.act.look, r.other.look = plain, plain
	r.act.glyph, r.act.text, r.act.act = "download", locale.Say(i18n.Message{ID: "download-and-use", Other: "Download and use"}), func() { p.choose(m) }
	r.other.glyph, r.other.text, r.other.act = "", "", nil
	if r.installed {
		r.other.glyph, r.other.text = "remove", locale.Say(i18n.Message{
			ID:          "remove-model-ask",
			Description: "A button that asks before it deletes the file of a transcription model.",
			Other:       "Remove…",
		})
		r.other.act = func() { p.confirm, p.status, p.retry = m.ID, "", "" }
	}
	switch {
	case p.busy(r):
		r.act.glyph, r.act.text, r.act.act = "", locale.Say(cancelText), p.cancel
		r.other.text = ""
		return
	case p.confirm == m.ID:
		r.act.glyph, r.act.text, r.act.act = "remove", locale.Say(i18n.Message{
			ID:          "remove-model",
			Description: "A button that deletes the file of a transcription model.",
			Other:       "Remove",
		}), func() { p.remove(m) }
		r.other.glyph, r.other.text, r.other.act = "", locale.Say(keepText), func() { p.confirm, p.status = "", "" }
	case r.installed && p.active == m.ID:
		r.act.glyph, r.act.text, r.act.act = r.other.glyph, r.other.text, r.other.act
		r.other.text = ""
	case p.retry == m.ID:
		r.act.glyph, r.act.text = "redo", locale.Say(tryAgainText)
	case r.installed:
		r.act.glyph, r.act.text = "check", locale.Say(i18n.Message{
			ID:          "use-model",
			Description: "A button. Transcribe with this model.",
			Other:       "Use",
		})
	case p.active == "" && r == &p.cards[0]:
		r.act.look = primary
	}
	if p.pending != nil {
		r.act.act, r.other.act = nil, nil
	}
}

func (p *modelPanel) remove(m transcription.Model) {
	p.confirm, p.status, p.retry = "", "", ""
	if err := os.Remove(filepath.Join(p.dir, m.File)); err != nil {
		p.status, p.confirm = locale.Say(i18n.Message{ID: "model-not-removed", Other: "Could not remove the model: {{.Error}}"}, locale.With{"Error": err}), m.ID
		return
	}
	p.refresh()
}

func (p *modelPanel) busy(r *modelCard) bool { return p.pending != nil && p.current.ID == r.model.ID }

type modelPlan struct {
	page, languages image.Rectangle
	cards           [2]image.Rectangle
	inside          int
	tight           bool // No room for the advice.
}

func (p *modelPanel) plan(b image.Rectangle, u int) modelPlan {
	r := page(b, u, 40)
	v := modelPlan{page: r, inside: u, tight: r.Dy() < 20*u}
	y, languages := r.Min.Y+3*u, 11*u/2
	if v.tight {
		y, v.inside, languages = y-u/2, 3*u/4, 5*u-u/6
	}
	w, h := (r.Dx()-u)/2, min(r.Max.Y-y-languages-u/2, 27*u/2)
	for i := range v.cards {
		x := r.Min.X + i*(w+u)
		v.cards[i] = image.Rect(x, y, x+w, y+h)
	}
	y += h + 5*u/4
	if v.tight {
		y -= u / 4
	}
	v.languages = image.Rect(r.Min.X, y, r.Max.X, r.Max.Y)
	return v
}

func (p *modelPanel) Layout(c *guigui.Context, b *guigui.WidgetBounds, l *guigui.ChildLayouter) {
	u := bw.UnitSize(c)
	v := p.plan(within(b.Bounds(), u), u)
	p.ring.place(l, &p.done, image.Rect(v.page.Max.X-wide(c, 4*u, &p.done), v.page.Min.Y, v.page.Max.X, v.page.Min.Y+5*u/4))
	for i := range p.cards {
		r, in := &p.cards[i], v.cards[i].Inset(v.inside)
		in.Min.Y = in.Max.Y - 5*u/4
		act, other := in, in
		switch {
		case p.busy(r):
			act.Min.X = act.Max.X - wide(c, 4*u, &r.act)
		case p.confirm == r.model.ID:
			act.Max.X = in.Min.X + wide(c, 5*u, &r.act)
			other.Min.X = act.Max.X + u/2
			other.Max.X = other.Min.X + wide(c, 4*u, &r.other)
		case r.other.text != "":
			other.Min.X = other.Max.X - wide(c, 5*u, &r.other)
			act.Max.X = other.Min.X - u/2
		case r.installed && p.active == r.model.ID:
			act.Max.X = act.Min.X + wide(c, 5*u, &r.act)
		}
		p.ring.place(l, &r.act, act)
		p.ring.place(l, &r.other, other)
	}
}

func (p *modelPanel) Draw(ctx *guigui.Context, b *guigui.WidgetBounds, dst *ebiten.Image) {
	u := bw.UnitSize(ctx)
	c, v := liveCanvas{ctx: ctx, dst: dst, u: u}, p.plan(within(b.Bounds(), u), u)
	c.fill(b.Bounds(), theme.paper)
	c.header(v.page, locale.Say(modelsTitle), locale.Say(i18n.Message{
		ID:    "turns-speech-into-words-on-this-computer-nothing",
		Other: "Turns speech into words on this computer. Nothing is uploaded.",
	}))
	for i := range p.cards {
		p.drawCard(c, v, i)
	}
	p.drawLanguages(c, v.languages)
	p.ring.draw(c)
}

func (p *modelPanel) drawCard(c liveCanvas, v modelPlan, i int) {
	u, r, card, tone := c.u, &p.cards[i], v.cards[i], theme.presenter(2-2*i)
	active := p.active == r.model.ID
	edge, width := theme.line, 1
	if active {
		edge, width = theme.accent.fill, 2
	}
	c.box(card, theme.chrome, edge, width)
	in := card.Inset(v.inside)
	y := in.Min.Y + u/2
	c.put(r.name, in.Min.X, y, 1.55, theme.ink, true, text.AlignStart)
	c.put(locale.Say(i18n.Message{
		ID:          "model-publisher",
		Description: "The company that made the model.",
		Other:       "by {{.Publisher}}",
	}, locale.With{"Publisher": r.model.Publisher}), in.Min.X+c.measure(r.name, 1.55, true)+u/2, y+u/12, 1, theme.subtle, false, text.AlignStart)
	if active {
		c.put(locale.Say(i18n.Message{
			ID:          "model-in-use",
			Description: "Studio transcribes with this model.",
			Other:       "In use",
		}), in.Max.X, y, 1.05, theme.accent.text, true, text.AlignEnd)
		c.glyph("check", image.Pt(in.Max.X-5*u/2, y), 3*u/4, theme.accent.fill)
	}
	y += 5 * u / 4
	if v.tight {
		y -= u / 6
	}
	c.put(r.heading, in.Min.X, y, 1.1, tone.text, true, text.AlignStart)
	if !v.tight {
		y += u
		c.put(r.advice, in.Min.X, y, 1, theme.subtle, false, text.AlignStart)
	} else if i == 1 {
		c.put(locale.Say(i18n.Message{ID: "less-accurate", Other: "Less accurate"}), in.Max.X, y, 1, theme.subtle, false, text.AlignEnd)
	}

	bottom := in.Max.Y - 5*u/4
	space := (bottom - y - u/2) / 3
	row := func(j int, name, value string) image.Rectangle {
		middle := y + space*j + space/2 + u/3
		c.put(name, in.Min.X, middle-u/3, 1, theme.ink, false, text.AlignStart)
		c.put(value, in.Max.X, middle-u/3, 1, theme.ink, true, text.AlignEnd)
		return image.Rect(in.Min.X, middle+u/4, in.Max.X, middle+u/2)
	}
	ticks := row(0, locale.Say(i18n.Message{ID: "accuracy", Other: "Accuracy"}), locale.Say(i18n.Message{
		ID:          "model-words-wrong",
		Description: "The accuracy of a transcription model.",
		One:         "About {{.Count}} word wrong in 100",
		Other:       "About {{.Count}} words wrong in 100",
	}, locale.With{"Count": len(r.wrong)}))
	for k := range 100 {
		clr, top := blend(theme.chrome, tone.fill, 0.75), ticks.Min.Y
		if slices.Contains(r.wrong, k) {
			clr, top = theme.end.fill, top-u/5
		}
		c.fill(image.Rect(ticks.Min.X+k*ticks.Dx()/100, top, ticks.Min.X+(k+1)*ticks.Dx()/100-2, ticks.Max.Y+u/12), clr)
	}
	c.bar(row(1, locale.Say(speedText), locale.Decimal(r.speed, -1)+"×"), r.speed/2.3, tone.fill)
	switch {
	case p.confirm == r.model.ID && p.status == "":
		c.note(locale.Say(i18n.Message{
			ID:    "remove-this-model-file-recordings-transcripts-and-edits",
			Other: "Remove this model file? Recordings, transcripts and edits stay on this computer.",
		}), in.Min.X, bottom-space/2-u/4, in.Dx(), theme.warning.text, text.AlignStart)
	case p.confirm == r.model.ID || p.retry == r.model.ID:
		c.note(p.status, in.Min.X, bottom-space/2-u/4, in.Dx(), theme.warning.text, text.AlignStart)
	default:
		c.bar(row(2, locale.Say(i18n.Message{
			ID:          "download",
			Description: "A noun. The size of a download.",
			Other:       "Download",
		}), fileSize(r.model.Bytes)), float64(r.model.Bytes)/float64(p.cards[0].model.Bytes), tone.fill)
	}
	if p.busy(r) {
		in.Min.Y, in.Max.X = bottom, in.Max.X-5*u
		p.drawDownload(c, in)
	}
}

func (p *modelPanel) drawDownload(c liveCanvas, r image.Rectangle) {
	u, n, total := c.u, p.received.Load(), p.current.Bytes
	bar := image.Rect(r.Min.X, r.Min.Y+3*u/4, r.Max.X, r.Max.Y)
	if n == 0 || n >= total {
		c.put(locale.Say(checkingTheModelText), r.Min.X, r.Min.Y+u/6, 0.98, theme.ink, false, text.AlignStart)
		c.progress(bar, 0, false, float64(p.ticks)/60)
		return
	}
	c.put(locale.Say(sizeOfSizeText, locale.With{"Size": fileSize(n), "Total": fileSize(total)}), r.Min.X, r.Min.Y+u/6, 0.98, theme.ink, false, text.AlignStart)
	c.progress(bar, float64(n)/float64(total), true, 0)
	// The first seconds say little about the speed.
	if spent := time.Since(p.started); spent > 3*time.Second {
		left := time.Duration(float64(spent) * float64(total-n) / float64(n))
		c.put(locale.Say(i18n.Message{
			ID:          "about-time-left",
			Description: "The time until the work is done.",
			Other:       "About {{.Time}} left",
		}, locale.With{"Time": hours(left.Milliseconds())}), r.Max.X, r.Min.Y+u/6, 0.98, theme.subtle, false, text.AlignEnd)
	}
}

// languageColumns gives the columns of the languages the same width, unless a
// name needs more. It makes the names smaller when they need the whole width.
func languageColumns(c liveCanvas, codes []string, room int) (starts [7]int, scale float64) {
	n := len(starts)
	for scale = 1; ; scale -= 0.02 {
		even, x := true, 0
		for i := range starts {
			widest := 0
			for j := i; j < len(codes); j += n {
				widest = max(widest, c.measure(languageName(codes[j]), scale, true))
			}
			even = even && 4*c.u/3+widest+c.u/8 <= room/n
			starts[i] = x
			x += 4*c.u/3 + widest + c.u/2
		}
		if even || x <= room || scale < 0.7 {
			for i := range starts {
				if even {
					starts[i] = i * (room / n)
				} else {
					starts[i] += i * max(0, room-x) / n
				}
			}
			return starts, scale
		}
	}
}

func (p *modelPanel) drawLanguages(c liveCanvas, r image.Rectangle) {
	u, codes := c.u, offered()
	count := locale.Say(i18n.Message{ID: "languages", One: "{{.Count}} language", Other: "{{.Count}} languages"}, locale.With{"Count": len(codes)})
	c.put(count, r.Min.X, r.Min.Y, 1.2, theme.ink, true, text.AlignStart)
	x := r.Min.X + c.measure(count, 1.2, true) + 3*u/4
	same := locale.Say(i18n.Message{
		ID:    "both-models-understand-the-same-languages",
		Other: "Both models understand the same languages.",
	})
	c.put(same, x, r.Min.Y+u/12, 1, theme.subtle, false, text.AlignStart)
	// Say as much about the project as the line has room for.
	x += c.measure(same, 1, false) + u
	for n := len(p.prepared); n > 0; n-- {
		if about := facts(p.prepared[:n]...); c.measure(about, 1, false) <= r.Max.X-x {
			c.put(about, r.Max.X, r.Min.Y+u/12, 1, theme.subtle, false, text.AlignEnd)
			break
		}
	}
	starts, scale := languageColumns(c, codes, r.Dx())
	for i, code := range codes {
		x, y := r.Min.X+3+starts[i%len(starts)], r.Min.Y+3*u/2+i/len(starts)*(3*u/2)
		chosen := code == p.language
		if chosen {
			h := 3 * u / 4
			c.fill(image.Rect(x, y-h/2, x+4*h/3, y-h/2+h).Inset(-3), theme.sync.fill)
		}
		c.flag(code, x, y)
		c.put(languageName(code), x+4*u/3, y, scale, theme.ink, chosen, text.AlignStart)
	}
	c.put(locale.Say(i18n.Message{
		ID:    "model-sources",
		Other: "Accuracy and speed: Cohere, December 2026. English benchmark average. Apache 2.0 licence.",
	}), r.Min.X, r.Max.Y-u/3, 0.9, theme.subtle, false, text.AlignStart)
	c.put(locale.Say(i18n.Message{ID: "model-converted-by", Other: "Converted by huggingface.co/cstr"}), r.Max.X, r.Max.Y-u/3, 0.9, theme.subtle, false, text.AlignEnd)
}

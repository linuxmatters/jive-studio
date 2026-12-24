package desktop

import (
	"context"
	"errors"
	"fmt"
	"image"
	"image/color"
	"net/url"
	"os"
	"path/filepath"
	"slices"
	"strings"
	"sync/atomic"

	"github.com/guigui-gui/guigui"
	bw "github.com/guigui-gui/guigui/basicwidget"
	"github.com/hajimehoshi/ebiten/v2"
	"github.com/hajimehoshi/ebiten/v2/inpututil"
	"github.com/linuxmatters/jive-studio/internal/transcription"
)

const modelsTitle = "Transcription models"

type modelPanel struct {
	guigui.DefaultWidget
	popup                               bw.Popup
	ctx                                 context.Context
	dir, active, status, retry, confirm string
	prepared, device, details           string
	damaged                             string // A model file that failed verification.
	rows                                [2]modelRow
	title, intro, language, project     bw.Text
	projectTip                          bw.TooltipArea
	done                                bw.Button
	pending                             <-chan string
	cancel                              context.CancelFunc
	current                             transcription.Model
	received                            atomic.Int64
}

type modelRow struct {
	model                                      transcription.Model
	installed                                  bool
	group, name, size, recommendation, summary bw.Text
	features, source, trial, results           bw.Text
	active                                     bw.Text
	divider                                    bw.Divider
	choose, remove, details                    bw.Button
	progress                                   bw.ProgressBar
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

var languageNames = map[string]string{
	"ar": "Arabic", "de": "German", "el": "Greek", "en": "English", "es": "Spanish",
	"fr": "French", "it": "Italian", "ja": "Japanese", "ko": "Korean", "nl": "Dutch",
	"pl": "Polish", "pt": "Portuguese", "vi": "Vietnamese", "zh": "Chinese",
}

func languageName(code string) string {
	if name, ok := languageNames[code]; ok {
		return name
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
	p.confirm, p.prepared, p.details = "", "", ""
	if v.child.session != nil {
		v.child.player.Pause()
		v.child.endPreview()
		tracks := v.child.session.Tracks
		if prep := tracks[0].Preparation; prep.Model != "" {
			scope := "This project"
			for _, t := range tracks[1:] {
				if t.Preparation != prep {
					scope = "First microphone"
					break
				}
			}
			p.prepared = fmt.Sprintf("%s: %s   ·   %s   ·   %s", scope, modelName(prep.Model), languageName(prep.Language), prep.Runtime)
			p.device = prep.Device
		}
	}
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
		s := modelState{glyph: "download", colour: theme.accent.fill, text: "Checking " + name, action: "Cancel", act: p.cancel}
		if n := p.received.Load(); n > 0 {
			s.text = fileSize(n) + " of " + fileSize(p.current.Bytes)
			s.done = float64(n) / float64(p.current.Bytes)
		}
		return s
	case p.active != "":
		return modelState{glyph: "check", colour: theme.accent.fill, text: modelName(p.active) + " is ready"}
	}
	m := transcription.DesktopModels[0]
	s := modelState{glyph: "waveform", colour: theme.subtle, text: "Studio needs a model", action: "Download " + fileSize(m.Bytes), note: p.status}
	for i := range p.rows {
		if r := &p.rows[i]; r.installed && r.model.ID != p.damaged {
			m, s.text, s.action = r.model, modelName(r.model.ID), "Use this model"
		}
	}
	if p.status != "" {
		s.action = "Try again"
	}
	s.act = func() { p.choose(m) }
	return s
}

func fileSize(n int64) string {
	if n < 1e9 {
		return fmt.Sprintf("%d MB", n/1e6)
	}
	return fmt.Sprintf("%.2f GB", float64(n)/1e9)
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
		p.rows[i].model, p.rows[i].installed = m, installed
		if p.active != m.ID {
			continue
		}
		if !installed {
			p.active = ""
		} else if info.Size() != m.Bytes || p.damaged == m.ID {
			p.active, p.retry, p.damaged = "", m.ID, m.ID
			p.status = "The file of " + modelName(m.ID) + " is damaged. Try again to replace it."
		}
	}
	if !p.rows[0].installed && p.rows[1].installed {
		p.rows[0].model, p.rows[1].model = p.rows[1].model, p.rows[0].model
		p.rows[0].installed, p.rows[1].installed = true, false
	}
}

func (p *modelPanel) choose(m transcription.Model) {
	ctx, cancel := context.WithCancel(p.ctx)
	done := make(chan string, 1)
	p.pending, p.cancel, p.current = done, cancel, m
	damaged := p.damaged == m.ID
	p.damaged = ""
	p.received.Store(0)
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
				done <- "Could not reach the model source. Check your connection and retry."
				return
			}
			done <- "Could not use model: " + err.Error()
		}
	}()
}

func (p *modelPanel) Write(data []byte) (int, error) {
	p.received.Add(int64(len(data)))
	return len(data), nil
}

func (p *modelPanel) HandleButtonInput(*guigui.Context, *guigui.WidgetBounds) guigui.HandleInputResult {
	if inpututil.IsKeyJustPressed(ebiten.KeyEscape) {
		switch {
		case p.pending != nil:
			p.cancel()
		case p.confirm != "":
			p.confirm = ""
		case p.details != "":
			p.details = ""
		default:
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

func (p *modelPanel) WriteStateKey(_ *guigui.Context, k *guigui.StateKeyWriter) {
	p.writeProgress(k)
}

func (p *modelPanel) Build(c *guigui.Context, a *guigui.ChildAdder) error {
	c.SetFocused(p, true)
	a.AddWidget(&p.title)
	a.AddWidget(&p.language)
	a.AddWidget(&p.intro)
	a.AddWidget(&p.done)
	label(&p.title, modelsTitle, theme.ink, 1.45, true)
	label(&p.language, "Import language: English", theme.subtle, 1, false)
	p.language.SetHorizontalAlign(bw.HorizontalAlignEnd)
	intro := "Choose a model for new recordings. Saved projects and transcripts stay unchanged."
	label(&p.intro, intro, theme.ink, 1, false)
	if p.prepared != "" {
		a.AddWidget(&p.project)
		a.AddWidget(&p.projectTip)
		label(&p.project, p.prepared, theme.subtle, 0.95, false)
		p.project.SetEllipsisString("…")
		p.projectTip.SetText(p.device)
	}
	p.done.SetText("Done")
	p.done.OnDown(func(*guigui.Context) { p.popup.SetOpen(false) })
	c.SetEnabled(&p.done, p.pending == nil)
	for i := range p.rows {
		r := &p.rows[i]
		a.AddWidget(&r.divider)
		if i == 0 || r.installed != p.rows[i-1].installed {
			a.AddWidget(&r.group)
			group := "Available"
			if r.installed {
				group = "Installed"
			}
			label(&r.group, group, theme.accent.text, 1, true)
		}
		p.buildRow(c, a, r)
	}
	return nil
}

func (p *modelPanel) buildRow(c *guigui.Context, a *guigui.ChildAdder, r *modelRow) {
	m := r.model
	a.AddWidget(&r.name)
	a.AddWidget(&r.size)
	a.AddWidget(&r.recommendation)
	a.AddWidget(&r.summary)
	r.summary.SetEllipsisString("…")
	a.AddWidget(&r.details)
	label(&r.name, modelName(m.ID), theme.ink, 1.08, true)
	if m.ID == "nano" {
		label(&r.size, fmt.Sprintf("%d MB", m.Bytes/1e6), theme.ink, 1, false)
		label(&r.recommendation, "Smaller and faster", theme.subtle, 1, true)
		label(&r.summary, "Nano has a smaller download. It prepared the trial recordings faster and used less memory.", theme.subtle, 1, false)
	} else {
		label(&r.size, fmt.Sprintf("%.2f GB", float64(m.Bytes)/1e9), theme.ink, 1, false)
		label(&r.recommendation, "Recommended", theme.accent.text, 1, true)
		label(&r.summary, "Only 2B found the count-in on all three trial tracks, giving us a shared cue for sync.", theme.subtle, 1, false)
	}

	r.details.SetIcon(icon(c, "details", nil))
	r.details.SetText("Details")
	r.details.OnDown(func(*guigui.Context) {
		if p.details == m.ID {
			p.details = ""
		} else {
			p.details = m.ID
		}
	})
	if p.details == m.ID {
		r.details.SetText("Less")
		r.buildDetails(a)
	}
	p.buildActions(c, a, r)
}

func (p *modelPanel) buildActions(c *guigui.Context, a *guigui.ChildAdder, r *modelRow) {
	m := r.model
	if r.installed {
		a.AddWidget(&r.remove)
		r.remove.SetIcon(icon(c, "remove", nil))
		r.remove.SetText("Remove")
		c.SetEnabled(&r.remove, p.pending == nil)
		r.remove.OnDown(func(*guigui.Context) {
			if p.confirm != m.ID {
				p.confirm = m.ID
				if p.retry == "" {
					p.status = ""
				}
				return
			}
			p.confirm, p.status, p.retry = "", "", ""
			if err := os.Remove(filepath.Join(p.dir, m.File)); err != nil {
				p.status, p.confirm = "Could not remove model: "+err.Error(), m.ID
				return
			}
			p.refresh()
		})
	}
	if r.installed && m.ID == p.active && p.confirm != m.ID {
		a.AddWidget(&r.active)
		label(&r.active, "Active", theme.accent.text, 1, true)
		r.active.SetHorizontalAlign(bw.HorizontalAlignCenter)
		return
	}
	a.AddWidget(&r.choose)
	action, glyph := "Download and use", "download"
	busy := p.pending != nil && p.current.ID == m.ID
	r.choose.OnDown(func(*guigui.Context) { p.choose(m) })
	c.SetEnabled(&r.choose, busy || p.pending == nil)
	var tint color.Color
	switch {
	case p.confirm == m.ID:
		action, glyph = "Keep", "cancel"
		message := "Remove this model file? Recordings, transcripts and edits will stay on this computer."
		if p.status != "" && p.retry == "" {
			message = p.status
		}
		label(&r.summary, message, theme.warning.text, 1, false)
		r.choose.OnDown(func(*guigui.Context) { p.confirm = "" })
	case busy:
		action, glyph = "Cancel", "cancel"
		r.choose.OnDown(func(*guigui.Context) { p.cancel() })
		label(&r.summary, "Verifying model…", theme.accent.text, 1, true)
		if !r.installed {
			n := p.received.Load()
			a.AddWidget(&r.progress)
			r.progress.SetMinimumValue(0)
			r.progress.SetMaximumValueInt64(m.Bytes)
			r.progress.SetValueInt64(n)
			status := fmt.Sprintf("Downloading and verifying   ·   %d / %d MB   ·   %d%%", n/1e6, m.Bytes/1e6, n*100/m.Bytes)
			label(&r.summary, status, theme.accent.text, 1, true)
		}
	case p.retry == m.ID:
		action, glyph = "Retry", "redo"
		label(&r.summary, p.status, theme.warning.text, 1, false)
	case r.installed:
		action, glyph = "Use", "check"
	case !r.installed && m.ID == "cohere" && p.active != "nano":
		tint = theme.accent.fill
	}
	r.choose.SetTintColor(tint)
	r.choose.SetIcon(icon(c, glyph, tint))
	r.choose.SetText(action)
}

func (r *modelRow) buildDetails(a *guigui.ChildAdder) {
	a.AddWidget(&r.features)
	a.AddWidget(&r.source)
	a.AddWidget(&r.trial)
	a.AddWidget(&r.results)
	m := r.model
	languages := make([]string, len(m.Languages))
	for i, code := range m.Languages {
		languages[i] = languageName(code)
	}
	slices.Sort(languages)
	r.features.SetMultiline(true)
	r.features.SetWrapMode(bw.WrapModeNormal)
	label(&r.features, "Local transcription with word timings. "+m.Publisher+" lists these languages: "+strings.Join(languages, ", ")+".", theme.ink, 1, false)
	label(&r.source, "Q8_0 conversion: "+m.Source+"   ·   "+m.Licence, theme.subtle, 0.95, false)
	label(&r.trial, "Studio trials on English recordings, not a test of this computer", theme.accent.text, 1, true)
	replaced, missing, first, second, cpu, gpu := 4, 2, 205, 387, 292, 84
	if m.ID == "nano" {
		replaced, missing, first, second, cpu, gpu = 2, 4, 214, 373, 88, 43
	}
	results := fmt.Sprintf("Linux Matters 98, three tracks: %d s on a Ryzen AI Max+ 395, %d s on a Radeon 8060S.\n"+
		"Episode 98 listening pilot, 119 words: %d substitutions, %d omissions and 1 extra word.\n"+
		"HCRC Map Task: both word edges within 100 ms of human labels for %d/233 and %d/459 words.\n"+
		"The timing lead changed between samples. These small trials do not establish an accuracy ranking.",
		cpu, gpu, replaced, missing, first, second)
	r.results.SetMultiline(true)
	label(&r.results, results, theme.ink, 1, false)
}

func (p *modelPanel) Measure(c *guigui.Context, _ guigui.Constraints) image.Point {
	u := bw.UnitSize(c)
	h := 23 * u / 2
	if p.prepared != "" {
		h += u
	}
	if p.details != "" {
		h += 15 * u / 2
	}
	return image.Pt(30*u, h)
}

func (p *modelPanel) Layout(c *guigui.Context, b *guigui.WidgetBounds, l *guigui.ChildLayouter) {
	u := bw.UnitSize(c)
	area := b.Bounds().Inset(3 * u / 4)
	w := area.Dx()
	rect := func(x, y, end, height int) image.Rectangle {
		return image.Rect(x, y, end, y+height).Add(area.Min)
	}
	l.LayoutWidget(&p.title, rect(0, 0, 12*u, 5*u/4))
	l.LayoutWidget(&p.language, rect(12*u, 0, w-4*u, 5*u/4))
	l.LayoutWidget(&p.done, rect(w-13*u/4, 0, w, 5*u/4))
	l.LayoutWidget(&p.intro, rect(0, 3*u/2, w, u))
	y := 11 * u / 4
	if p.prepared != "" {
		l.LayoutWidget(&p.project, rect(0, y-u/4, w, u))
		l.LayoutWidget(&p.projectTip, rect(0, y-u/4, w, u))
		y += u
	}
	for i := range p.rows {
		r := &p.rows[i]
		lineStart := 0
		if i == 0 || r.installed != p.rows[i-1].installed {
			l.LayoutWidget(&r.group, rect(0, y, 4*u, u))
			lineStart = 3 * u
		}
		l.LayoutWidget(&r.divider, rect(lineStart, y, w, u))
		y += 5 * u / 4
		h := 5 * u / 4
		l.LayoutWidget(&r.name, rect(0, y, 33*u/4, h))
		l.LayoutWidget(&r.size, rect(17*u/2, y, 11*u, h))
		l.LayoutWidget(&r.recommendation, rect(23*u/2, y, 17*u, h))
		l.LayoutWidget(&r.details, rect(w-11*u, y, w-15*u/2, h))
		if r.installed {
			choose, remove := rect(w-29*u/4, y, w-4*u, h), rect(w-15*u/4, y, w, h)
			if p.confirm == r.model.ID {
				choose, remove = remove, choose
			}
			if p.active == r.model.ID && p.confirm != r.model.ID {
				l.LayoutWidget(&r.active, choose)
			} else {
				l.LayoutWidget(&r.choose, choose)
			}
			l.LayoutWidget(&r.remove, remove)
		} else {
			l.LayoutWidget(&r.choose, rect(w-29*u/4, y, w, h))
		}
		y += h
		end := w
		if p.pending != nil && p.current.ID == r.model.ID && !r.installed {
			end = w - 13*u
			l.LayoutWidget(&r.progress, rect(end, y, w, u))
		}
		l.LayoutWidget(&r.summary, rect(0, y, end, u))
		y += 5 * u / 4
		if p.details == r.model.ID {
			l.LayoutWidget(&r.features, rect(0, y, w, 9*u/4))
			l.LayoutWidget(&r.source, rect(0, y+9*u/4, w, u))
			l.LayoutWidget(&r.trial, rect(0, y+7*u/2, w, u))
			l.LayoutWidget(&r.results, rect(0, y+9*u/2, w, 3*u))
			y += 15 * u / 2
		}
	}
}

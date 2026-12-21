package desktop

import (
	"context"
	"errors"
	"fmt"
	"image"
	"net/url"
	"os"
	"path/filepath"
	"strings"
	"sync/atomic"

	"github.com/guigui-gui/guigui"
	bw "github.com/guigui-gui/guigui/basicwidget"
	"github.com/hajimehoshi/ebiten/v2"
	"github.com/hajimehoshi/ebiten/v2/inpututil"
	"github.com/linuxmatters/jive-studio/internal/transcription"
)

type modelPanel struct {
	guigui.DefaultWidget
	open                                bool
	ctx                                 context.Context
	dir, active, status, retry, confirm string
	prepared                            string
	resume                              func()
	rows                                [2]struct {
		model                        transcription.Model
		installed                    bool
		group, name, results, source bw.Text
		choose, remove               bw.Button
	}
	title, intro, limits, languages, message bw.Text
	done                                     bw.Button
	pending                                  <-chan string
	cancel                                   context.CancelFunc
	current                                  transcription.Model
	received                                 atomic.Int64
}

func (v *importer) showModels() {
	p := &v.catalogue
	root, err := studioRoot()
	if err != nil {
		if v.child != nil {
			v.child.notice = err.Error()
		} else {
			v.message = err.Error()
		}
		return
	}
	p.open, p.ctx, p.dir = true, v.ctx, filepath.Join(root, "models")
	p.status, p.retry, p.confirm, p.prepared = "", "", "", ""
	if v.child != nil {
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
			name := prep.Model
			switch prep.Model {
			case "cohere":
				name = "Cohere Transcribe 2 2B"
			case "nano":
				name = "Cohere Transcribe 2 Nano"
			}
			p.prepared = fmt.Sprintf("%s: %s    ·    %s    ·    %s\n%s", scope, name, prep.Runtime, prep.Language, prep.Device)
		}
	}
	p.refresh()
}

func (p *modelPanel) refresh() {
	p.active = transcription.Selected(p.dir).ID
	// Only the two pinned files in Studio's own directory can be removed.
	// Never follow a link or interpret the saved choice as a path.
	for i, m := range transcription.DesktopModels {
		info, err := os.Lstat(filepath.Join(p.dir, m.File))
		installed := err == nil && info.Mode().IsRegular()
		p.rows[i].model, p.rows[i].installed = m, installed
		if installed && p.active == m.ID && (info.Size() != m.Bytes || p.resume != nil) {
			p.active = ""
			p.status = "Studio could not verify the selected file. Remove it and download it again, or use the other model."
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
	p.received.Store(0)
	p.status, p.retry, p.confirm = "", "", ""
	go func() {
		err := transcription.CheckRuntime()
		if err == nil {
			err = m.Select(ctx, p.dir, p)
		}
		switch {
		case err == nil:
			done <- ""
		case errors.Is(err, context.Canceled):
			done <- "Cancelled. Your previous choice has not changed."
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

func (p *modelPanel) Tick(*guigui.Context, *guigui.WidgetBounds) error {
	if inpututil.IsKeyJustPressed(ebiten.KeyEscape) {
		if p.pending != nil {
			p.cancel()
		} else {
			p.open = false
		}
	}
	select {
	case status := <-p.pending:
		p.pending = nil
		p.cancel()
		p.refresh()
		if status != "" {
			p.status, p.retry = status, p.current.ID
		} else if p.resume != nil {
			p.open = false
			p.resume()
		}
	default:
	}
	return nil
}

func (p *modelPanel) WriteStateKey(_ *guigui.Context, k *guigui.StateKeyWriter) {
	k.WriteBool(p.pending != nil)
	k.WriteInt64(p.received.Load() / 1e6)
	k.WriteString(p.status)
}

func (p *modelPanel) Build(c *guigui.Context, a *guigui.ChildAdder) error {
	a.AddWidget(&p.title)
	a.AddWidget(&p.intro)
	a.AddWidget(&p.done)
	a.AddWidget(&p.limits)
	a.AddWidget(&p.languages)
	a.AddWidget(&p.message)
	label(&p.title, "Models", ink, 1.45, true)
	intro := "Choose a model for new recordings. Saved projects and prepared transcripts do not change."
	if p.resume != nil {
		intro = "Choose one model to prepare these recordings. Studio will check the download, then start automatically."
	}
	label(&p.intro, intro, ink, 1, false)
	p.done.SetText("Done")
	p.done.OnDown(func(*guigui.Context) { p.open = false })
	c.SetEnabled(&p.done, p.pending == nil)
	label(&p.limits, "Small English samples, not an accuracy ranking. The timing lead changed between samples.", subtle, 1, false)
	label(&p.languages, "Both models advertise: "+strings.Join(transcription.DesktopModels[0].Languages, ", ")+"     ·     Studio uses and tests English only.", subtle, 1, false)
	p.message.SetMultiline(true)
	p.message.SetWrapMode(bw.WrapModeAnywhere)
	if p.status != "" {
		label(&p.message, p.status, amber, 1, false)
	} else {
		label(&p.message, p.prepared, ink, 1, false)
	}
	for i := range p.rows {
		r := &p.rows[i]
		m := r.model
		if i == 0 || r.installed != p.rows[i-1].installed {
			a.AddWidget(&r.group)
			group := "Available"
			if r.installed {
				group = "Installed"
			}
			label(&r.group, group, voices[0], 1, true)
		}
		a.AddWidget(&r.name)
		a.AddWidget(&r.results)
		a.AddWidget(&r.source)
		a.AddWidget(&r.choose)
		title := fmt.Sprintf("Cohere Transcribe 2 2B    ·    Recommended    ·    %.2f GB", float64(m.Bytes)/1e9)
		replaced, missing, first, second, cpu, gpu := 4, 2, 205, 387, 292, 84
		if m.ID == "nano" {
			title = fmt.Sprintf("Cohere Transcribe 2 Nano    ·    Smaller and faster    ·    %d MB", m.Bytes/1e6)
			replaced, missing, first, second, cpu, gpu = 2, 4, 214, 373, 88, 43
		}
		results := fmt.Sprintf("Wording: %d substitutions, %d omissions and 1 extra word in 119 words.\n"+
			"Timing: both edges within 100 ms for %d/233 and %d/459 words.\n"+
			"Episode 98: %d s on Ryzen AI Max+ 395, %d s on Radeon 8060S.", replaced, missing, first, second, cpu, gpu)
		label(&r.name, title, ink, 1.15, true)
		r.results.SetMultiline(true)
		label(&r.results, results, ink, 1, false)
		label(&r.source, "Q8_0 conversion: "+m.Source+"    ·    "+m.Licence, subtle, 0.93, false)
		text := "Download and use"
		active := r.installed && m.ID == p.active
		if r.installed {
			a.AddWidget(&r.remove)
			text = "Use model"
			if active {
				text = "Active"
			}
			r.remove.SetText("Remove")
			if p.confirm == m.ID {
				r.remove.SetText("Confirm removal")
			}
			r.remove.OnDown(func(*guigui.Context) {
				if p.confirm != m.ID {
					p.confirm = m.ID
					p.status = "Remove only the model file? You can download it again. Recordings and edits stay on this computer."
					return
				}
				p.confirm, p.status = "", ""
				if err := os.Remove(filepath.Join(p.dir, m.File)); err != nil {
					p.status = err.Error()
				}
				p.refresh()
			})
			c.SetEnabled(&r.remove, p.pending == nil)
		}
		if p.retry == m.ID {
			text = "Retry"
		}
		if p.pending != nil && p.current.ID == m.ID {
			text = "Cancel"
			r.choose.OnDown(func(*guigui.Context) { p.cancel() })
			c.SetEnabled(&r.choose, true)
			status := "Checking model…"
			if !r.installed {
				n := p.received.Load()
				status = fmt.Sprintf("Downloading and checking   ·   %d / %d MB   ·   %d%%", n/1e6, m.Bytes/1e6, n*100/m.Bytes)
			}
			label(&p.message, status, voices[0], 1, true)
		} else {
			r.choose.OnDown(func(*guigui.Context) { p.choose(m) })
			c.SetEnabled(&r.choose, p.pending == nil && !active)
		}
		r.choose.SetText(text)
	}
	return nil
}

func (p *modelPanel) Layout(c *guigui.Context, b *guigui.WidgetBounds, l *guigui.ChildLayouter) {
	u := bw.UnitSize(c)
	bounds := b.Bounds()
	left := max(u, (bounds.Dx()-33*u)/2)
	right := bounds.Dx() - left
	rect := func(x, y, end, height int) image.Rectangle {
		return image.Rect(x, y, end, y+height).Add(bounds.Min)
	}
	top := max(u/2, (bounds.Dy()-19*u)/2)
	l.LayoutWidget(&p.title, rect(left, top, right-4*u, 5*u/4))
	l.LayoutWidget(&p.done, rect(right-4*u, top, right, 5*u/4))
	l.LayoutWidget(&p.intro, rect(left, top+3*u/2, right, u))
	y := top + 3*u
	for i := range p.rows {
		r := &p.rows[i]
		if i == 0 || r.installed != p.rows[i-1].installed {
			l.LayoutWidget(&r.group, rect(left, y, right, u))
		}
		y += u
		x := right - 6*u
		l.LayoutWidget(&r.name, rect(left, y, x, u))
		l.LayoutWidget(&r.results, rect(left, y+u, x, 5*u/2))
		l.LayoutWidget(&r.source, rect(left, y+7*u/2, right, u))
		l.LayoutWidget(&r.choose, rect(x, y, right, 5*u/4))
		if r.installed {
			l.LayoutWidget(&r.remove, rect(x, y+3*u/2, right, 5*u/4))
		}
		y += 5 * u
	}
	l.LayoutWidget(&p.limits, rect(left, y, right, u))
	l.LayoutWidget(&p.languages, rect(left, y+u, right, u))
	l.LayoutWidget(&p.message, rect(left, y+2*u, right, 2*u))
}

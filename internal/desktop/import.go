package desktop

import (
	"context"
	"errors"
	"image"
	"io/fs"
	"math"
	"path/filepath"
	"strings"
	"sync/atomic"

	"github.com/guigui-gui/guigui"
	bw "github.com/guigui-gui/guigui/basicwidget"
	"github.com/hajimehoshi/ebiten/v2"
	"github.com/hajimehoshi/ebiten/v2/inpututil"
	"github.com/hajimehoshi/ebiten/v2/vector"
	"github.com/linuxmatters/jive-studio/internal/review"
	"github.com/linuxmatters/jive-studio/internal/transcription"
)

type importResult struct {
	paths  []string
	editor editor
	err    error
}

type importer struct {
	guigui.DefaultWidget
	ctx        context.Context
	dark       <-chan bool // The Linux desktop's preference. Nil elsewhere.
	pending    <-chan importResult
	cancel     context.CancelFunc
	progress   atomic.Pointer[review.Progress]
	paths      []string
	message    string
	ticks      int
	child      studio
	opening    openingPanel
	catalogue  modelPanel
	profiles   profilePanel
	quit       tool
	help       helpPanel
	helpButton tool
	leaving    quitPanel
}

type openingPanel struct {
	guigui.DefaultWidget
	root                                 *importer
	popup                                bw.Popup
	heading, detail                      bw.Text
	project, retry, models, showProfiles bw.Button
	focus                                *bw.Button
	divider                              bw.Divider
	cancel                               bw.Button
	live                                 preparing
}

func newImport(ctx context.Context, paths []string) *importer {
	v := &importer{ctx: ctx}
	v.profiles.chooser, v.profiles.root = &v.child.chooser, &v.child
	v.opening.root = v
	v.leaving.root = v
	v.opening.popup.SetOpen(true)
	if len(paths) != 0 {
		v.open(paths, nil)
	}
	return v
}

func droppedPaths(files fs.FS) ([]string, error) {
	entries, err := fs.ReadDir(files, ".")
	if err != nil {
		return nil, err
	}
	paths := make([]string, len(entries))
	for i, entry := range entries {
		file, ok := entry.(ebiten.AbsPather)
		if !ok || !entry.Type().IsRegular() {
			return nil, errors.New("select individual recordings from one folder")
		}
		paths[i] = file.AbsPath()
	}
	return paths, nil
}

func (v *importer) chooseProject() {
	v.child.chooser.file("Open project", "", &v.message, func(path string) {
		if !strings.EqualFold(filepath.Ext(path), ".jive") {
			v.message = "Choose a .jive project or drop recordings into Studio."
			return
		}
		v.open([]string{path}, nil)
	})
}

func (v *importer) open(paths []string, files fs.FS) {
	done := make(chan importResult, 1)
	ctx, cancel := context.WithCancel(v.ctx)
	v.cancel, v.opening.live = cancel, preparing{}
	v.catalogue.resume = nil
	v.pending, v.paths, v.message = done, nil, "Checking recordings"
	v.progress.Store(nil)
	// Preparation must not wait for the next UI tick, even when minimised.
	go func() {
		r := importResult{paths: paths}
		if files != nil {
			r.paths, r.err = droppedPaths(files)
		}
		if r.err == nil {
			r.editor, r.err = prepareEditor(ctx, r.paths, func(p review.Progress) { v.progress.Store(&p) })
		}
		done <- r
	}()
}

// A project that failed to open has nothing to prepare again.
func (v *importer) canRetry() bool { return len(v.paths) > 0 && !isProject(v.paths) }

// After cancelling preparation, let it clean up before the process exits.
func (v *importer) wait() {
	if v.catalogue.pending != nil {
		<-v.catalogue.pending
	}
	if v.pending != nil {
		<-v.pending
	}
	if v.child.session != nil {
		v.child.showPanel.video.stop()
		v.child.exportPanel.preview.stop()
		v.child.exportPanel.preview.workers.Wait()
		if v.child.exporting != nil {
			<-v.child.exporting
			v.child.exportPanel.rememberMP3()
		}
	}
}

func (v *importer) Tick(c *guigui.Context, _ *guigui.WidgetBounds) error {
	if v.leaving.done {
		return ebiten.Termination
	}
	select {
	case dark := <-v.dark:
		mode := ebiten.ColorModeLight
		if dark {
			mode = ebiten.ColorModeDark
		}
		c.SetPreferredColorMode(mode)
	default:
	}
	if ch := &v.child.chooser; ch.pending != nil {
		select {
		case apply := <-ch.pending:
			ch.pending = nil
			apply()
		default:
		}
		return nil
	}
	if v.catalogue.popup.IsOpen() || v.profiles.popup.IsOpen() || v.leaving.popup.IsOpen() {
		return nil
	}
	if inpututil.IsKeyJustPressed(ebiten.KeyF1) || v.help.popup.IsOpen() && inpututil.IsKeyJustPressed(ebiten.KeyEscape) {
		v.toggleHelp()
	}
	if commandKey() && inpututil.IsKeyJustPressed(ebiten.KeyQ) && !v.child.points.blocked() {
		v.help.popup.SetOpen(false)
		v.leaving.request()
		return nil
	}
	if v.child.session != nil {
		return nil
	}
	if v.pending == nil {
		if files := ebiten.DroppedFiles(); files != nil {
			v.open(nil, files)
		} else if commandKey() && inpututil.IsKeyJustPressed(ebiten.KeyO) {
			v.chooseProject()
		} else if v.canRetry() && inpututil.IsKeyJustPressed(ebiten.KeyEnter) {
			v.open(v.paths, nil)
		}
		return nil
	}
	select {
	case r := <-v.pending:
		v.pending = nil
		v.cancel()
		v.help.popup.SetOpen(false) // The card explains the screen that is about to change.
		if r.err != nil {
			v.paths, v.message = r.paths, "Could not open recordings: "+r.err.Error()
			if isProject(r.paths) {
				v.message = "Could not open project: " + r.err.Error()
			}
			if errors.Is(r.err, context.Canceled) {
				v.message = "Preparation cancelled."
			}
			if errors.Is(r.err, transcription.ErrModelRequired) {
				v.message = transcription.ErrModelRequired.Error()
				v.catalogue.resume = func() { v.open(v.paths, nil) }
				v.showModels()
			}
			if e, ok := errors.AsType[*fs.PathError](r.err); ok {
				v.message = "Could not open " + filepath.Base(e.Path) + ": " + e.Err.Error()
			}
			return nil
		}
		v.opening.popup.SetOpen(false)
		v.child.editor = r.editor
		v.child.showModels = v.showModels
		v.child.showPanel.profiles = &v.profiles
		v.child.initPublication()
		v.child.openTranscript()
		if names := r.editor.session.Clipped; len(names) != 0 {
			v.child.notice = "Peaks above full scale are now clipped in " + strings.Join(names, " and ")
		}
	default:
		if p := v.progress.Load(); p != nil {
			v.message = p.Stage
			v.opening.live.update(*p)
		}
		v.ticks++
		if v.ticks%2 == 0 {
			guigui.RequestRedraw(&v.opening)
		}
	}
	return nil
}

func (v *importer) WriteStateKey(_ *guigui.Context, k *guigui.StateKeyWriter) {
	k.WriteBool(v.child.chooser.pending != nil)
	k.WriteBool(v.child.session != nil)
	k.WriteBool(v.opening.popup.IsOpen())
	k.WriteBool(v.catalogue.popup.IsOpen())
	k.WriteBool(v.profiles.popup.IsOpen())
	k.WriteBool(v.leaving.popup.IsOpen())
	k.WriteBool(v.help.popup.IsOpen())
	k.WriteBool(v.pending != nil)
	k.WriteString(v.message)
	k.WriteInt(len(v.paths))
	k.WriteInt(len(v.opening.live.now.Tracks))
	k.WriteString(v.opening.live.now.Language)
}

func (v *importer) Build(c *guigui.Context, a *guigui.ChildAdder) error {
	usePalette(c.ColorMode())
	code := v.opening.live.now.Language
	if s := v.child.session; s != nil {
		code = s.Language()
	}
	useLanguage(c, code)
	c.SetPassthrough(v, v.child.chooser.pending != nil)
	covered := v.catalogue.popup.IsOpen() || v.profiles.popup.IsOpen() || v.leaving.popup.IsOpen()
	open := covered || v.help.popup.IsOpen()
	// Build the project first. Its focus handler must be registered
	// when Models takes focus, or the text input session keeps typing.
	a.AddWidget(&v.child)
	c.SetEnabled(&v.child, v.child.session != nil)
	c.SetPassthrough(&v.child, open || v.opening.popup.IsOpen())
	v.buildQuit(c, a)
	if p := &v.opening; p.popup.IsOpen() {
		a.AddWidget(&p.popup)
		p.popup.SetContent(p)
		p.popup.SetTintColor(theme.chrome)
		p.popup.SetAnimated(false)
		p.popup.SetModal(false) // Quit stays available.
		c.SetVisible(&p.popup, !covered)
		c.SetPassthrough(p, open)
	}
	v.buildHelp(c, a)
	if v.profiles.popup.IsOpen() {
		p := &v.profiles
		a.AddWidget(&p.popup)
		p.popup.SetContent(p)
		p.popup.SetBackgroundDark(true)
		p.popup.SetTintColor(theme.chrome)
		p.popup.OnClose(func(c *guigui.Context, _ bw.PopupCloseReason) {
			if v.child.session != nil {
				c.SetFocused(&v.child.showPanel.pick.button, true)
			} else {
				v.opening.focus = &v.opening.showProfiles
			}
		})
	}
	if v.catalogue.popup.IsOpen() {
		p := &v.catalogue
		a.AddWidget(&p.popup)
		p.popup.SetContent(p)
		p.popup.SetBackgroundDark(true)
		p.popup.SetTintColor(theme.chrome)
		p.popup.OnClose(func(c *guigui.Context, _ bw.PopupCloseReason) {
			if v.child.session != nil {
				c.SetFocused(&v.child.showPanel.models.button, true)
			} else if v.pending == nil {
				v.opening.focus = &v.opening.models
			}
		})
	}
	return nil
}

// The card fades out after the editor opens, so keep its content until then.
func (p *openingPanel) busy() bool { return p.root.pending != nil || p.root.child.session != nil }

// The card shows the recordings when Studio must transcribe them.
func (p *openingPanel) preparing() bool {
	return p.busy() && len(p.live.now.Tracks) != 0
}

func (p *openingPanel) Build(c *guigui.Context, a *guigui.ChildAdder) error {
	v := p.root
	a.AddWidget(&p.heading)
	if !p.preparing() {
		a.AddWidget(&p.detail)
	}
	title, detail, colour := "Jive Studio", v.message, theme.subtle
	if p.busy() {
		title = "Preparing review"
		if p.preparing() {
			a.AddWidget(&p.cancel)
			p.cancel.SetText("Cancel")
			p.cancel.OnDown(func(*guigui.Context) { v.cancel() })
		}
	} else {
		a.AddWidget(&p.project)
		p.project.SetText("Open project…")
		p.project.SetIcon(icon(c, "folder", theme.accent.fill))
		p.project.SetTintColor(theme.accent.fill)
		p.project.OnDown(func(*guigui.Context) { v.chooseProject() })
		a.AddWidget(&p.divider)
		a.AddWidget(&p.showProfiles)
		p.showProfiles.SetText(profilesTitle + "…")
		p.showProfiles.SetIcon(icon(c, "microphone", nil))
		p.showProfiles.OnDown(func(*guigui.Context) { v.profiles.open(nil) })
		a.AddWidget(&p.models)
		p.models.SetText(modelsTitle + "…")
		p.models.SetIcon(icon(c, "waveform", nil))
		p.models.OnDown(func(*guigui.Context) { v.showModels() })
		// OnClose runs while this popup is hidden. Only visible buttons can take focus.
		if p.focus != nil {
			c.SetFocused(p.focus, true)
			p.focus = nil
		}
		if detail == "" {
			detail = "Drop a .jive project or one FLAC or WAV per presenter."
		} else {
			colour = theme.warning.text
		}
		if v.canRetry() {
			a.AddWidget(&p.retry)
			p.retry.SetText("Try again")
			p.retry.OnDown(func(*guigui.Context) { v.open(v.paths, nil) })
		}
	}
	label(&p.heading, title, theme.ink, 1.5, true)
	label(&p.detail, detail, colour, 1, false)
	p.heading.SetHorizontalAlign(bw.HorizontalAlignCenter)
	p.detail.SetHorizontalAlign(bw.HorizontalAlignCenter)
	p.detail.SetMultiline(true)
	p.detail.SetWrapMode(bw.WrapModeNormal)
	return nil
}

func (v *importer) Layout(c *guigui.Context, b *guigui.WidgetBounds, l *guigui.ChildLayouter) {
	if v.profiles.popup.IsOpen() {
		size := v.profiles.Measure(c, guigui.Constraints{})
		size.X, size.Y = min(size.X, b.Bounds().Dx()-32), min(size.Y, b.Bounds().Dy()-32)
		at := b.Bounds().Min.Add(b.Bounds().Size().Sub(size).Div(2))
		l.LayoutWidget(&v.profiles.popup, image.Rectangle{Min: at, Max: at.Add(size)})
	}
	if v.catalogue.popup.IsOpen() {
		size := v.catalogue.Measure(c, guigui.Constraints{})
		at := b.Bounds().Min.Add(b.Bounds().Size().Sub(size).Div(2))
		l.LayoutWidget(&v.catalogue.popup, image.Rectangle{Min: at, Max: at.Add(size)})
	}
	l.LayoutWidget(&v.child, b.Bounds())
	bar := toolbarBounds(c, b.Bounds())
	width, gap, margin := endTools(c, v.child.compact)
	bar.Max.X -= margin
	bar.Min.X = bar.Max.X - width
	v.quit.place(l, bar)
	v.helpButton.place(l, bar.Sub(image.Pt(width+gap, 0)))
	if v.help.popup.IsOpen() {
		size := v.help.Measure(c, guigui.Constraints{})
		at := image.Pt(bar.Max.X-size.X, bar.Max.Y+bw.UnitSize(c)/2)
		l.LayoutWidget(&v.help.popup, image.Rectangle{Min: at, Max: at.Add(size)})
	}
	if v.leaving.popup.IsOpen() {
		size := v.leaving.Measure(c, guigui.Constraints{})
		at := b.Bounds().Min.Add(b.Bounds().Size().Sub(size).Div(2))
		l.LayoutWidget(&v.leaving.popup, image.Rectangle{Min: at, Max: at.Add(size)})
	}
	if p := &v.opening; p.popup.IsOpen() {
		size := p.Measure(c, guigui.Constraints{})
		at := b.Bounds().Min.Add(b.Bounds().Size().Sub(size).Div(2))
		l.LayoutWidget(&p.popup, image.Rectangle{Min: at, Max: at.Add(size)})
	}
}

func (p *openingPanel) Measure(c *guigui.Context, _ guigui.Constraints) image.Point {
	u := bw.UnitSize(c)
	if p.preparing() {
		return image.Pt(28*u, 23*u/4+p.live.height(u))
	}
	w := 18 * u
	height := min(6*u, p.detail.Measure(c, guigui.FixedWidthConstraints(w-2*u)).Y)
	h := 6*u + height
	if !p.busy() {
		h += 5 * u
	}
	return image.Pt(w, h)
}

func (p *openingPanel) Layout(c *guigui.Context, b *guigui.WidgetBounds, l *guigui.ChildLayouter) {
	u, w, h := bw.UnitSize(c), b.Bounds().Dx(), b.Bounds().Dy()
	mid := b.Bounds().Min.Add(image.Pt(w/2, 0))
	if p.preparing() {
		l.LayoutWidget(&p.heading, image.Rect(-w/2, u, w/2, 5*u/2).Add(mid))
		l.LayoutWidget(&p.cancel, image.Rect(-2*u, h-5*u/2, 2*u, h-u).Add(mid))
		return
	}
	l.LayoutWidget(&p.heading, image.Rect(-w/2, 3*u, w/2, 9*u/2).Add(mid))
	end := h - u
	if !p.busy() {
		end -= 5 * u
		x := -7 * u / 2
		if p.root.canRetry() {
			x -= 9 * u / 4
			l.LayoutWidget(&p.retry, image.Rect(x+15*u/2, end+u/2, x+23*u/2, end+2*u).Add(mid))
		}
		l.LayoutWidget(&p.project, image.Rect(x, end+u/2, x+7*u, end+2*u).Add(mid))
		l.LayoutWidget(&p.divider, image.Rect(-w/2+u, h-3*u, w/2-u, h-3*u+1).Add(mid))
		profiles := p.showProfiles.Measure(c, guigui.Constraints{}).X
		models := p.models.Measure(c, guigui.Constraints{}).X
		x = -(profiles + u/2 + models) / 2
		l.LayoutWidget(&p.showProfiles, image.Rect(x, h-9*u/4, x+profiles, h-u).Add(mid))
		x += profiles + u/2
		l.LayoutWidget(&p.models, image.Rect(x, h-9*u/4, x+models, h-u).Add(mid))
	}
	l.LayoutWidget(&p.detail, image.Rect(-w/2+u, 9*u/2, w/2-u, end).Add(mid))
}

func (p *openingPanel) Draw(c *guigui.Context, b *guigui.WidgetBounds, dst *ebiten.Image) {
	u := bw.UnitSize(c)
	mid := b.Bounds().Min.Add(image.Pt(b.Bounds().Dx()/2, 7*u/4))
	if !p.busy() {
		drawStudioIcon(dst, mid, 9*u/4)
		return
	}
	if p.preparing() {
		r := b.Bounds().Inset(u)
		r.Min.Y += 7 * u / 4
		p.live.draw(liveCanvas{c, dst, u}, r, p.root.ticks)
		return
	}
	for i, h := range []int{4, 8, 12, 7, 4} {
		height := h*u/6 + int(float64(u)*math.Sin(float64(p.root.ticks)/10-float64(i))/2)
		x, y := mid.X+(i-2)*2*u/5-u/8, mid.Y-height/2
		vector.FillRect(dst, float32(x), float32(y), float32(u/4), float32(height), theme.accent.fill, false)
	}
}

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
	"github.com/linuxmatters/jive-studio/internal/locale"
	"github.com/linuxmatters/jive-studio/internal/review"
	"github.com/linuxmatters/jive-studio/internal/transcription"
	"github.com/nicksnyder/go-i18n/v2/i18n"
)

type importResult struct {
	editor editor
	err    error
}

type importer struct {
	guigui.DefaultWidget
	ctx        context.Context
	version    string
	paths      []string    // From the command line.
	dark       <-chan bool // The Linux desktop's preference. Nil elsewhere.
	pending    <-chan importResult
	cancel     context.CancelFunc
	progress   atomic.Pointer[review.Progress]
	chosen     string // The profile for the project that Studio creates.
	message    string
	ticks      int
	child      studio
	welcome    welcome
	project    newProject
	opening    openingPanel
	catalogue  modelPanel
	profiles   profilePanel
	looks      profileLooks
	quit       tool
	help       helpPanel
	helpButton tool
	speaks     interfaceLanguage
	leaving    quitPanel
	covered    bool // At the last tick, so that Esc closes only one thing.
}

// openingPanel is the card that shows the progress of opening or importing.
type openingPanel struct {
	guigui.DefaultWidget
	root            *importer
	popup           bw.Popup
	heading, detail bw.Text
	cancel          bw.Button
	live            preparing
}

func newImport(ctx context.Context, version string, paths []string) *importer {
	v := &importer{ctx: ctx, version: version, paths: paths}
	v.profiles.chooser, v.profiles.root, v.profiles.app = &v.child.chooser, &v.child, v
	v.welcome.root, v.project.root, v.opening.root, v.leaving.root, v.catalogue.root, v.help.root = v, v, v, v, v, v
	return v
}

// receive takes the files from the command line or from a drop.
func (v *importer) receive(paths []string) {
	switch {
	case isProject(paths):
		v.openProject(paths[0])
	case len(paths) != 0:
		v.project.show(paths)
	}
}

// takeDrop sends dropped files to the screen behind the models or the profiles.
func (v *importer) takeDrop() {
	files := ebiten.DroppedFiles()
	if files == nil {
		return
	}
	v.catalogue.popup.SetOpen(false)
	v.profiles.popup.SetOpen(false)
	if paths, err := droppedPaths(files); err != nil {
		*v.notice() = locale.Say(i18n.Message{ID: "files-not-taken", Other: "Could not take these files: {{.Error}}"}, locale.With{"Error": err})
	} else {
		v.receive(paths)
	}
	guigui.RequestRebuild()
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
			return nil, locale.Error(i18n.Message{
				ID:    "select-individual-recordings-from-one-folder",
				Other: "select individual recordings from one folder",
			})
		}
		paths[i] = file.AbsPath()
	}
	return paths, nil
}

func (v *importer) chooseProject() {
	v.child.chooser.file(locale.Say(openProjectText), "", v.notice(), func(path string) {
		if !strings.EqualFold(filepath.Ext(path), ".jive") {
			*v.notice() = locale.Say(i18n.Message{
				ID:    "choose-a-jive-project-or-start-a-new",
				Other: "Choose a .jive project, or start a new project from recordings.",
			})
			return
		}
		v.openProject(path)
	})
}

// notice is the message of the screen in view.
func (v *importer) notice() *string {
	if v.project.open {
		return &v.project.message
	}
	return &v.message
}

func (v *importer) openProject(path string) {
	v.prepare(locale.Say(i18n.Message{ID: "opening-project", Other: "Opening project"}), func(ctx context.Context, _ func(review.Progress)) (editor, error) {
		return openProject(ctx, path)
	})
}

func (v *importer) create(in review.Import, profileID string) {
	v.chosen = profileID
	v.prepare(locale.Say(checkingRecordingsText), func(ctx context.Context, progress func(review.Progress)) (editor, error) {
		return createProject(ctx, in, profileID, progress)
	})
}

func (v *importer) prepare(stage string, work func(context.Context, func(review.Progress)) (editor, error)) {
	done := make(chan importResult, 1)
	ctx, cancel := context.WithCancel(v.ctx)
	v.cancel, v.opening.live = cancel, preparing{}
	v.pending, v.message, v.project.message = done, stage, ""
	v.progress.Store(nil)
	v.opening.popup.SetOpen(true)
	// Preparation must not wait for the next UI tick, even when minimised.
	go func() {
		e, err := work(ctx, func(p review.Progress) { v.progress.Store(&p) })
		done <- importResult{e, err}
	}()
}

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
	v.catalogue.poll()
	v.looks.poll()
	defer func() { v.covered = v.hidden() }()
	if ch := &v.child.chooser; ch.pending != nil {
		select {
		case apply := <-ch.pending:
			ch.pending = nil
			apply()
			guigui.RequestRebuild()
		default:
		}
		return nil
	}
	if v.child.session == nil && v.pending == nil && !v.leaving.popup.IsOpen() && v.profiles.draft == nil {
		v.takeDrop()
	}
	if v.catalogue.popup.IsOpen() || v.profiles.popup.IsOpen() || v.leaving.popup.IsOpen() {
		return nil
	}
	if inpututil.IsKeyJustPressed(ebiten.KeyF1) || v.help.popup.IsOpen() && inpututil.IsKeyJustPressed(ebiten.KeyEscape) {
		v.toggleHelp()
	}
	if commandKey() && letterPressed(ebiten.KeyQ) && !v.child.points.blocked() {
		v.help.popup.SetOpen(false)
		v.leaving.request()
		return nil
	}
	if v.child.session != nil {
		return nil
	}
	if v.pending == nil {
		if commandKey() && letterPressed(ebiten.KeyO) {
			v.chooseProject()
		}
		return nil
	}
	select {
	case r := <-v.pending:
		v.pending, v.message = nil, ""
		v.cancel()
		v.help.popup.SetOpen(false) // The card explains the screen that is about to change.
		v.opening.popup.SetOpen(false)
		if r.err != nil {
			*v.notice() = v.failure(r.err)
			v.project.sought = "" // The import can have changed the cache.
			return nil
		}
		v.child.editor = r.editor
		v.child.showModels = v.showModels
		v.child.showPanel.profiles = &v.profiles
		v.child.initPublication()
		v.child.openTranscript()
		if names := r.editor.session.Clipped; len(names) != 0 {
			v.child.notice = locale.Say(i18n.Message{
				ID:          "peaks-clipped-in",
				Description: "The loudest sound was too loud for the format. Names is a list of recordings.",
				Other:       "Peaks above full scale are now clipped in {{.Names}}",
			}, locale.With{"Names": named(names)})
		}
		if s := r.editor.session; v.project.open && s.Resumed && s.Publication.Profile.ID != v.chosen {
			v.child.notice = locale.Say(i18n.Message{
				ID:    "this-is-your-earlier-work-on-these-recordings",
				Other: "This is your earlier work on these recordings, with its own profile. Change the profile in Show",
			})
		}
		v.project.leave()
	default:
		if p := v.progress.Load(); p != nil {
			v.message = stageText(p.Stage)
			v.opening.live.update(*p)
		}
		v.ticks++
		if v.ticks%2 == 0 {
			guigui.RequestRedraw(&v.opening)
		}
	}
	return nil
}

func (v *importer) failure(err error) string {
	switch {
	case errors.Is(err, context.Canceled):
		return ""
	case errors.Is(err, transcription.ErrModelRequired):
		// The worker reads the whole file, so it finds damage that the size hides.
		v.catalogue.damaged = v.catalogue.active
		v.catalogue.refresh()
		return locale.Say(i18n.Message{
			ID:    "studio-could-not-use-the-transcription-model",
			Other: "Studio could not use the transcription model.",
		})
	}
	if e, ok := errors.AsType[*fs.PathError](err); ok {
		return locale.Say(i18n.Message{ID: "file-not-opened", Other: "Could not open {{.File}}: {{.Error}}"}, locale.With{"File": filepath.Base(e.Path), "Error": e.Err})
	}
	if v.project.open {
		return locale.Say(i18n.Message{ID: "project-not-created", Other: "Could not create the project: {{.Error}}"}, locale.With{"Error": err})
	}
	return locale.Say(i18n.Message{ID: "project-not-opened", Other: "Could not open the project: {{.Error}}"}, locale.With{"Error": err})
}

// hidden reports that something covers the screen, so its keys must wait.
func (v *importer) hidden() bool {
	return v.child.chooser.pending != nil || v.pending != nil || v.catalogue.popup.IsOpen() || v.profiles.popup.IsOpen() ||
		v.leaving.popup.IsOpen() || v.help.popup.IsOpen()
}

func (v *importer) front() bool { return !v.covered && !v.hidden() }

func (v *importer) WriteStateKey(_ *guigui.Context, k *guigui.StateKeyWriter) {
	k.WriteBool(v.child.chooser.pending != nil)
	k.WriteBool(v.child.session != nil)
	k.WriteBool(v.project.open)
	k.WriteBool(v.opening.popup.IsOpen())
	k.WriteBool(v.catalogue.popup.IsOpen())
	k.WriteBool(v.profiles.popup.IsOpen())
	k.WriteBool(v.leaving.popup.IsOpen())
	k.WriteBool(v.help.popup.IsOpen())
	k.WriteBool(v.pending != nil)
	k.WriteString(v.message)
	k.WriteInt(len(v.opening.live.now.Tracks))
	k.WriteString(v.opening.live.now.Language)
}

func (v *importer) Build(c *guigui.Context, a *guigui.ChildAdder) error {
	if v.speaks.desktop == "" {
		v.speaks.begin(c)
		v.receive(v.paths) // The names that it suggests use the language.
	}
	usePalette(c.ColorMode())
	code := v.opening.live.now.Language
	if s := v.child.session; s != nil {
		code = s.Language()
	}
	useLanguages(c, v.speaks.code(), code)
	c.SetPassthrough(v, v.child.chooser.pending != nil)
	covered := v.catalogue.popup.IsOpen() || v.profiles.popup.IsOpen() || v.leaving.popup.IsOpen()
	open := covered || v.help.popup.IsOpen()
	switch {
	case v.child.session != nil:
		// Build the project first. Its focus handler must be registered
		// when Models takes focus, or the text input session keeps typing.
		a.AddWidget(&v.child)
		c.SetPassthrough(&v.child, open)
	case v.project.open && v.pending == nil:
		a.AddWidget(&v.project)
		c.SetPassthrough(&v.project, open)
	default:
		a.AddWidget(&v.welcome)
		c.SetPassthrough(&v.welcome, open)
	}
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
		p.popup.SetAnimated(false)
		p.popup.OnClose(func(c *guigui.Context, _ bw.PopupCloseReason) {
			if v.child.session != nil {
				c.SetFocused(&v.child.showPanel.pick.button, true)
			} else if v.project.open {
				v.project.loadProfiles()
			}
		})
	}
	if v.catalogue.popup.IsOpen() {
		p := &v.catalogue
		a.AddWidget(&p.popup)
		p.popup.SetContent(p)
		p.popup.SetAnimated(false)
		p.popup.OnClose(func(c *guigui.Context, _ bw.PopupCloseReason) {
			if v.child.session != nil {
				c.SetFocused(&v.child.showPanel.models.button, true)
			}
		})
	}
	return nil
}

// The card shows the recordings when Studio must transcribe them.
func (p *openingPanel) preparing() bool { return len(p.live.now.Tracks) != 0 }

func (p *openingPanel) Build(_ *guigui.Context, a *guigui.ChildAdder) error {
	a.AddWidget(&p.heading)
	label(&p.heading, locale.Say(i18n.Message{
		ID:          "preparing-review",
		Description: "Studio is preparing the transcript for the producer.",
		Other:       "Preparing review",
	}), theme.ink, 1.5, true)
	p.heading.SetHorizontalAlign(bw.HorizontalAlignCenter)
	if p.preparing() {
		a.AddWidget(&p.cancel)
		p.cancel.SetText(locale.Say(cancelText))
		p.cancel.OnDown(func(*guigui.Context) { p.root.cancel() })
		return nil
	}
	a.AddWidget(&p.detail)
	label(&p.detail, p.root.message, theme.subtle, 1, false)
	p.detail.SetHorizontalAlign(bw.HorizontalAlignCenter)
	return nil
}

func (v *importer) Layout(c *guigui.Context, b *guigui.WidgetBounds, l *guigui.ChildLayouter) {
	if v.profiles.popup.IsOpen() {
		l.LayoutWidget(&v.profiles.popup, beyond(b.Bounds(), bw.UnitSize(c)))
	}
	if v.catalogue.popup.IsOpen() {
		l.LayoutWidget(&v.catalogue.popup, beyond(b.Bounds(), bw.UnitSize(c)))
	}
	switch {
	case v.child.session != nil:
		l.LayoutWidget(&v.child, b.Bounds())
	case v.project.open && v.pending == nil:
		l.LayoutWidget(&v.project, b.Bounds())
	default:
		l.LayoutWidget(&v.welcome, b.Bounds())
	}
	help, quit := v.corner(c, b.Bounds())
	if v.child.session != nil {
		v.quit.place(l, quit)
		v.helpButton.place(l, help)
	}
	if v.help.popup.IsOpen() {
		size := v.help.Measure(c, guigui.Constraints{})
		at := image.Pt(quit.Max.X-size.X, quit.Max.Y+bw.UnitSize(c)/2)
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

// corner gives the places of Help and Quit.
func (v *importer) corner(c *guigui.Context, app image.Rectangle) (help, quit image.Rectangle) {
	if v.child.session == nil {
		u := bw.UnitSize(c)
		quit = image.Rect(app.Max.X-7*u/4, app.Min.Y+u/2, app.Max.X-u/2, app.Min.Y+7*u/4)
		return quit.Sub(image.Pt(3*u/2, 0)), quit
	}
	bar := toolbarBounds(c, app)
	width, gap, margin := endTools(c, v.child.compact)
	bar.Max.X -= margin
	bar.Min.X = bar.Max.X - width
	return bar.Sub(image.Pt(width+gap, 0)), bar
}

func (p *openingPanel) Measure(c *guigui.Context, _ guigui.Constraints) image.Point {
	u := bw.UnitSize(c)
	if p.preparing() {
		return image.Pt(28*u, 23*u/4+p.live.height(u))
	}
	return image.Pt(18*u, 13*u/2)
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
	l.LayoutWidget(&p.detail, image.Rect(-w/2+u, 9*u/2, w/2-u, 11*u/2).Add(mid))
}

func (p *openingPanel) Draw(c *guigui.Context, b *guigui.WidgetBounds, dst *ebiten.Image) {
	u := bw.UnitSize(c)
	if p.preparing() {
		r := b.Bounds().Inset(u)
		r.Min.Y += 7 * u / 4
		p.live.draw(liveCanvas{ctx: c, dst: dst, u: u}, r, p.root.ticks)
		return
	}
	mid := b.Bounds().Min.Add(image.Pt(b.Bounds().Dx()/2, 7*u/4))
	for i, h := range []int{4, 8, 12, 7, 4} {
		height := h*u/6 + int(float64(u)*math.Sin(float64(p.root.ticks)/10-float64(i))/2)
		x, y := mid.X+(i-2)*2*u/5-u/8, mid.Y-height/2
		vector.FillRect(dst, float32(x), float32(y), float32(u/4), float32(height), theme.accent.fill, false)
	}
}

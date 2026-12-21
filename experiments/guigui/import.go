package desktop

import (
	"context"
	"errors"
	"image"
	"io/fs"
	"math"
	"path/filepath"
	"sync/atomic"

	"github.com/guigui-gui/guigui"
	bw "github.com/guigui-gui/guigui/basicwidget"
	"github.com/hajimehoshi/ebiten/v2"
	"github.com/hajimehoshi/ebiten/v2/inpututil"
	"github.com/hajimehoshi/ebiten/v2/vector"
	"github.com/linuxmatters/jive-studio/internal/transcription"
)

type importResult struct {
	paths  []string
	editor editor
	err    error
}

type importer struct {
	guigui.DefaultWidget
	ctx      context.Context
	pending  <-chan importResult
	progress atomic.Pointer[string]
	paths    []string
	message  string
	ticks    int
	child    *studio

	heading, detail bw.Text
	retry, models   bw.Button
	catalogue       modelPanel
}

func newImport(ctx context.Context, paths []string) *importer {
	v := &importer{ctx: ctx}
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

func (v *importer) open(paths []string, files fs.FS) {
	done := make(chan importResult, 1)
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
			r.editor, r.err = prepareEditor(v.ctx, r.paths, func(s string) { v.progress.Store(&s) })
		}
		done <- r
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
	if v.child != nil {
		v.child.exportPanel.preview.stop()
		v.child.exportPanel.preview.workers.Wait()
		if v.child.exporting != nil {
			<-v.child.exporting
		}
	}
}

func (v *importer) Tick(*guigui.Context, *guigui.WidgetBounds) error {
	if v.catalogue.open || v.child != nil {
		return nil
	}
	if v.pending == nil {
		if files := ebiten.DroppedFiles(); files != nil {
			v.open(nil, files)
		} else if len(v.paths) > 1 && inpututil.IsKeyJustPressed(ebiten.KeyEnter) {
			v.open(v.paths, nil)
		}
		return nil
	}
	select {
	case r := <-v.pending:
		v.pending = nil
		if r.err != nil {
			v.paths, v.message = r.paths, "Could not open recordings: "+r.err.Error()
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
		r.editor.initPresenters()
		v.child = &studio{editor: r.editor}
		v.child.project.models = v.showModels
		if !r.editor.session.Synced() {
			v.child.showSetup()
		}
		for i, m := range v.child.markers {
			if m.title == "Sync" {
				v.child.seekMarker(i)
				break
			}
		}
	default:
		if s := v.progress.Load(); s != nil {
			v.message = *s
		}
		v.ticks++
		if v.ticks%4 == 0 {
			guigui.RequestRedraw(v)
		}
	}
	return nil
}

func (v *importer) WriteStateKey(_ *guigui.Context, k *guigui.StateKeyWriter) {
	k.WriteBool(v.child != nil)
	k.WriteBool(v.catalogue.open)
	k.WriteBool(v.pending != nil)
	k.WriteString(v.message)
	k.WriteInt(len(v.paths))
}

func (v *importer) Build(_ *guigui.Context, a *guigui.ChildAdder) error {
	if v.catalogue.open {
		a.AddWidget(&v.catalogue)
		return nil
	}
	if v.child != nil {
		a.AddWidget(v.child)
		return nil
	}
	a.AddWidget(&v.heading)
	a.AddWidget(&v.detail)
	title, detail, colour := "Drop recordings or a project here", v.message, subtle
	if v.pending == nil {
		a.AddWidget(&v.models)
		v.models.SetText("Models…")
		v.models.OnDown(func(*guigui.Context) { v.showModels() })
	}
	switch {
	case v.pending != nil:
		title = "Preparing review"
	case v.message != "":
		colour = amber
		if len(v.paths) > 1 {
			a.AddWidget(&v.retry)
			v.retry.SetText("Try again")
			v.retry.OnDown(func(*guigui.Context) { v.open(v.paths, nil) })
		}
	default:
		detail = "Choose one FLAC or WAV per presenter, or open a saved .jive project."
	}
	label(&v.heading, title, ink, 1.5, true)
	label(&v.detail, detail, colour, 1, false)
	v.heading.SetHorizontalAlign(bw.HorizontalAlignCenter)
	v.detail.SetHorizontalAlign(bw.HorizontalAlignCenter)
	v.detail.SetVerticalAlign(bw.VerticalAlignTop)
	v.detail.SetMultiline(true)
	v.detail.SetWrapMode(bw.WrapModeAnywhere)
	return nil
}

func (v *importer) Layout(c *guigui.Context, b *guigui.WidgetBounds, l *guigui.ChildLayouter) {
	if v.catalogue.open {
		l.LayoutWidget(&v.catalogue, b.Bounds())
		return
	}
	if v.child != nil {
		l.LayoutWidget(v.child, b.Bounds())
		return
	}
	u := bw.UnitSize(c)
	mid := b.Bounds().Min.Add(b.Bounds().Size().Div(2))
	half := min(11*u, b.Bounds().Dx()/2-u)
	l.LayoutWidget(&v.heading, image.Rect(-half, -u/2, half, u).Add(mid))
	height := min(6*u, v.detail.Measure(c, guigui.FixedWidthConstraints(2*half)).Y)
	l.LayoutWidget(&v.detail, image.Rect(-half, u, half, u+height).Add(mid))
	y := min(2*u+height, b.Bounds().Dy()/2-2*u)
	if v.pending == nil {
		x := -2 * u
		if len(v.paths) > 1 {
			x = -9 * u / 2
		}
		l.LayoutWidget(&v.models, image.Rect(x, y, x+4*u, y+5*u/4).Add(mid))
	}
	if len(v.paths) > 1 {
		l.LayoutWidget(&v.retry, image.Rect(u/2, y, 9*u/2, y+5*u/4).Add(mid))
	}
}

func (v *importer) Draw(c *guigui.Context, b *guigui.WidgetBounds, dst *ebiten.Image) {
	if v.catalogue.open {
		dst.Fill(paper)
		return
	}
	if v.child != nil {
		return
	}
	dst.Fill(paper)
	u := bw.UnitSize(c)
	mid := b.Bounds().Min.Add(b.Bounds().Size().Div(2))
	for i, h := range []int{4, 8, 12, 7, 4} {
		height := h * u / 6
		if v.pending != nil {
			height += int(float64(u) * math.Sin(float64(v.ticks)/10-float64(i)) / 2)
		}
		x, y := mid.X+(i-2)*2*u/5-u/8, mid.Y-2*u-height/2
		vector.FillRect(dst, float32(x), float32(y), float32(u/4), float32(height), voices[i/2], false)
	}
}

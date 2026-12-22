package desktop

import (
	"bytes"
	"context"
	_ "embed"
	"image"
	"strings"

	"github.com/guigui-gui/guigui"
	bw "github.com/guigui-gui/guigui/basicwidget"
	"github.com/hajimehoshi/ebiten/v2/text/v2"
	"github.com/linuxmatters/jive-studio/internal/profile"
	"github.com/linuxmatters/jive-studio/internal/render"
)

//go:embed icons/symbols.otf
var videoSymbols []byte

//go:embed icons/math.otf
var videoMath []byte

func init() {
	for _, data := range [][]byte{videoSymbols, videoMath} {
		src, err := text.NewGoTextFaceSource(bytes.NewReader(data))
		if err != nil {
			panic(err)
		}
		bw.RegisterFaceSourceEntries(func(_ *guigui.Context, entries *bw.FaceSourceEntryAdder) {
			entries.Add(bw.FaceSourceEntry{FaceSource: src})
		})
	}
}

type videoTextResult struct {
	render.VideoCopy
	err error
}

type videoPanel struct {
	guigui.DefaultWidget
	root                       *studio
	heading, warning           bw.Text
	title, description         episodeField
	copyTitle, copyDescription tool
	cancel                     context.CancelFunc
	pending                    <-chan videoTextResult
	result                     *videoTextResult
	ref                        profile.Ref
}

func (p *videoPanel) stop() {
	if p.cancel != nil {
		p.cancel()
	}
	p.pending, p.cancel, p.result = nil, nil, nil
}

func (p *videoPanel) WriteStateKey(_ *guigui.Context, k *guigui.StateKeyWriter) {
	k.WriteBool(p.pending != nil)
}

func (p *videoPanel) Tick(_ *guigui.Context, _ *guigui.WidgetBounds) error {
	select {
	case result := <-p.pending:
		p.stop()
		p.result = &result
	default:
	}
	return nil
}

func (p *videoPanel) Build(c *guigui.Context, a *guigui.ChildAdder) error {
	draft := &p.root.exportPanel
	if p.ref != draft.details.Profile {
		p.stop()
		p.ref = draft.details.Profile
	}
	if p.pending == nil && p.result == nil {
		s := draft.snapshot()
		ctx, cancel := context.WithCancel(context.Background())
		ready := make(chan videoTextResult, 1)
		p.pending, p.cancel = ready, cancel
		draft.preview.workers.Go(func() {
			value, err := render.VideoText(ctx, &s)
			ready <- videoTextResult{value, err}
		})
	}
	a.AddWidget(&p.heading)
	label(&p.heading, "YouTube and PeerTube", ink, 1.12, true)
	var title, description, warning string
	if p.result == nil {
		warning = "Calculating chapter times…"
	} else {
		title, description, warning = p.result.Title, p.result.Description, p.result.Warning
		if p.result.err != nil {
			warning = p.result.err.Error()
		}
	}
	if warning != "" {
		a.AddWidget(&p.warning)
	}
	label(&p.warning, warning, amber, 1, false)
	p.warning.SetMultiline(true)
	p.warning.SetWrapMode(bw.WrapModeNormal)
	field := func(f *episodeField, button *tool, heading, value string) {
		a.AddWidget(&f.name)
		a.AddWidget(&f.input)
		label(&f.name, heading, ink, 1, true)
		f.input.SetEditable(false)
		f.input.SetValue(value)
		name := strings.ToLower(heading)
		button.add(c, a, "copy", "Copy "+name, "Copy the video "+name, value != "", func() {
			if copyText(value) {
				p.root.notice = "Video " + name + " copied"
			} else {
				p.root.notice = "Cannot copy " + name + " to the clipboard"
			}
		})
	}
	field(&p.title, &p.copyTitle, "Title", title)
	p.title.input.SetVerticalAlign(bw.VerticalAlignMiddle)
	p.description.input.SetMultiline(true)
	p.description.input.SetWrapMode(bw.WrapModeNormal)
	field(&p.description, &p.copyDescription, "Description", description)
	return nil
}

func (p *videoPanel) Layout(c *guigui.Context, b *guigui.WidgetBounds, l *guigui.ChildLayouter) {
	u := bw.UnitSize(c)
	size := bw.LineHeight(c) + 2*bw.RoundedCornerRadius(c)
	w, h := b.Bounds().Dx(), b.Bounds().Dy()
	box := func(left, top, right, bottom int) image.Rectangle {
		return image.Rect(left, top, right, bottom).Add(b.Bounds().Min)
	}
	l.LayoutWidget(&p.heading, box(0, 0, w, u))
	y := u
	l.LayoutWidget(&p.title.name, box(0, y, w-7*u, y+size))
	p.copyTitle.place(l, box(w-7*u, y, w, y+size))
	y += size + u/4
	l.LayoutWidget(&p.title.input, box(0, y, w, y+size))
	y += size + u/4
	l.LayoutWidget(&p.description.name, box(0, y, w-7*u, y+size))
	p.copyDescription.place(l, box(w-7*u, y, w, y+size))
	y += size + u/4
	if p.warning.Value() != "" {
		l.LayoutWidget(&p.warning, box(0, h-3*u/2, w, h))
		h -= 3 * u / 2
	}
	l.LayoutWidget(&p.description.input, box(0, y, w, h))
}

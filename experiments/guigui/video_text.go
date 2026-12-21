package desktop

import (
	"bytes"
	"context"
	_ "embed"
	"image"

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
	heading, preview, warning  bw.Text
	scroll                     bw.Panel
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
	a.AddWidget(&p.warning)
	a.AddWidget(&p.scroll)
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
	label(&p.warning, warning, amber, 1, false)
	p.warning.SetMultiline(true)
	p.warning.SetWrapMode(bw.WrapModeNormal)
	p.scroll.SetContent(&p.preview)
	p.scroll.SetContentConstraints(bw.PanelContentConstraintsFixedWidth)
	label(&p.preview, title+"\n\n"+description, ink, 1, false)
	p.preview.SetMultiline(true)
	p.preview.SetWrapMode(bw.WrapModeNormal)
	p.preview.SetVerticalAlign(bw.VerticalAlignTop)
	p.preview.SetSelectable(true)
	copyButton := func(button *tool, name, value string) {
		button.add(c, a, "", "Copy "+name, "Copy the video "+name, value != "", func() {
			if copyText(value) {
				p.root.notice = "Video " + name + " copied"
			} else {
				p.root.notice = "Cannot copy " + name + " to the clipboard"
			}
		})
	}
	copyButton(&p.copyTitle, "title", title)
	copyButton(&p.copyDescription, "description", description)
	return nil
}

func (p *videoPanel) Layout(c *guigui.Context, b *guigui.WidgetBounds, l *guigui.ChildLayouter) {
	u := bw.UnitSize(c)
	size := bw.LineHeight(c) + 2*bw.RoundedCornerRadius(c)
	w, h := b.Bounds().Dx(), b.Bounds().Dy()
	box := func(left, top, right, bottom int) image.Rectangle {
		return image.Rect(left, top, right, bottom).Add(b.Bounds().Min)
	}
	l.LayoutWidget(&p.heading, box(0, 0, w-10*u, size))
	p.copyTitle.place(l, box(w-10*u, 0, w-25*u/4, size))
	p.copyDescription.place(l, box(w-6*u, 0, w, size))
	l.LayoutWidget(&p.scroll, box(0, size+u/2, w, h-3*u/2))
	l.LayoutWidget(&p.warning, box(0, h-3*u/2, w, h))
}

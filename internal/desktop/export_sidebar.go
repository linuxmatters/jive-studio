package desktop

import (
	"image"

	"github.com/guigui-gui/guigui"
	bw "github.com/guigui-gui/guigui/basicwidget"
	"github.com/linuxmatters/jive-studio/internal/locale"
	"github.com/linuxmatters/jive-studio/internal/render"
	"github.com/nicksnyder/go-i18n/v2/i18n"
)

func (p *exportPanel) layoutSidebar(c *guigui.Context, l *guigui.ChildLayouter, side image.Rectangle) {
	u := bw.UnitSize(c)
	margin, gap := 5*u/6, u/2
	if p.root.compact {
		margin, gap = 5*u/9, u/4
	}
	side = side.Inset(margin)
	x, end, y := side.Min.X, side.Max.X, side.Min.Y
	size := bw.LineHeight(c) + 2*bw.RoundedCornerRadius(c)
	browse := wide(c, 6*u, &p.browse.button)
	l.LayoutWidget(&p.heading, image.Rect(x, y, end-browse, y+size))
	p.browse.place(l, image.Rect(end-browse, y, end, y+size))
	y += size + gap
	channels := 5 * u
	if need := p.channels.Measure(c, guigui.Constraints{}).X; need > channels+u/2 {
		channels = need
	}
	l.LayoutWidget(&p.channelLabel, image.Rect(x, y, end-channels, y+size))
	l.LayoutWidget(&p.channels, image.Rect(end-channels, y, end, y+size))
	y += size + gap

	// Reserve the action and destination first. Long repair lists and the
	// file choices scroll independently without moving the export button.
	bottom := side.Max.Y - size
	p.export.place(l, image.Rect(x, bottom, end, side.Max.Y))
	bottom -= gap
	choose := wide(c, 4*u, &p.choose.button)
	path := image.Rect(x, bottom-size, end-choose-u/3, bottom)
	l.LayoutWidget(&p.folder, path)
	l.LayoutWidget(&p.pathTip.area, path)
	p.choose.place(l, image.Rect(end-choose, bottom-size, end, bottom))
	bottom -= size
	l.LayoutWidget(&p.folderLabel, image.Rect(x, bottom-size, end, bottom))
	bottom -= size
	l.LayoutWidget(&p.divider, image.Rect(x, bottom-2*gap, end, bottom))
	bottom -= 2 * gap
	step := p.list.rowHeight(c)
	if p.reasons.Value() != "" {
		// Keep at least the first four rows visible, and avoid half-lines
		// at either scroll boundary before the producer scrolls.
		line := bw.LineHeight(c)
		limit := max(2, (bottom-y-gap-4*step)/line) * line
		height := min(limit, p.reasons.Measure(c, guigui.FixedWidthConstraints(side.Dx())).Y)
		l.LayoutWidget(&p.reasonScroll, image.Rect(x, bottom-height, end, bottom))
		bottom -= height + gap
	}
	l.LayoutWidget(&p.listScroll, image.Rect(x, y, end, y+(bottom-y)/step*step))
}

type exportList struct {
	guigui.DefaultWidget
	panel *exportPanel
	video bool
}

func (v *exportList) Build(_ *guigui.Context, a *guigui.ChildAdder) error {
	p := v.panel
	for _, row := range p.outputs.All() {
		a.AddWidget(row)
	}
	if !v.video {
		return nil
	}
	a.AddWidget(&p.captions)
	a.AddWidget(&p.captionLabel)
	p.captions.SetValue(p.embed)
	p.captions.OnValueChanged(func(_ *guigui.Context, on bool) {
		p.preview.stop()
		p.embed = on
		p.change()
	})
	caption := locale.Say(i18n.Message{ID: "embed-reviewed-captions", Other: "Embed reviewed captions"})
	label(&p.captionLabel, caption, theme.subtle, 1, false)
	p.captionLabel.SetHotspotRanges([]bw.TextRange{{EndInBytes: len(caption)}})
	p.captionLabel.OnHotspotDown(func(*guigui.Context, bw.TextRange) { p.captions.SetValue(!p.embed) })
	return nil
}

func (v *exportList) rowHeight(c *guigui.Context) int {
	u := bw.UnitSize(c)
	if v.panel.root.compact {
		return u
	}
	return 5 * u / 4
}

func (v *exportList) Measure(c *guigui.Context, constraints guigui.Constraints) image.Point {
	width, _ := constraints.FixedWidth()
	count := v.panel.outputs.Len()
	if v.video {
		count++
	}
	return image.Pt(width, v.rowHeight(c)*count)
}

func (v *exportList) Layout(c *guigui.Context, b *guigui.WidgetBounds, l *guigui.ChildLayouter) {
	p := v.panel
	r := b.Bounds()
	u, step := bw.UnitSize(c), v.rowHeight(c)
	x, end, y := r.Min.X, r.Max.X, r.Min.Y
	for i, row := range p.outputs.All() {
		l.LayoutWidget(row, image.Rect(x, y, end, y+step))
		y += step
		if v.video && render.Formats[i] == ".mp4" {
			top := y + (step-bw.LineHeight(c))/2
			l.LayoutWidget(&p.captions, image.Rect(x+u, top, x+2*u, top+bw.LineHeight(c)))
			l.LayoutWidget(&p.captionLabel, image.Rect(x+2*u, y, end, y+step))
			y += step
		}
	}
}

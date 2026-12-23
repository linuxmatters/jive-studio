package desktop

import (
	"image"

	"github.com/guigui-gui/guigui"
	bw "github.com/guigui-gui/guigui/basicwidget"
)

// Guigui's menus have no text size, so draw each item at the transcript's.
type menuRows struct {
	guigui.WidgetSlice[*menuRow]
}

func (m *menuRows) show(popup *bw.PopupMenu[int], size int, items ...bw.PopupMenuItem[int]) {
	// A closing menu still draws its old rows, so never remove one.
	m.SetLen(max(m.Len(), len(items)))
	for i := range items {
		row := m.At(i)
		row.text.SetValue(items[i].Text)
		row.size = size
		items[i].Content = row
	}
	popup.SetItems(items)
}

type menuRow struct {
	guigui.DefaultWidget
	text bw.Text
	size int // Index into textSizes.
}

func (r *menuRow) Build(c *guigui.Context, a *guigui.ChildAdder) error {
	c.SetPassthrough(r, true)
	a.AddWidget(&r.text)
	r.text.SetVerticalAlign(bw.VerticalAlignMiddle)
	return nil
}

func (r *menuRow) Measure(c *guigui.Context, _ guigui.Constraints) image.Point {
	u := bw.UnitSize(c)
	r.text.SetFontSize(float64(u) * textSizes[r.size])
	return image.Pt(r.text.Measure(c, guigui.Constraints{}).X+u, 11*u/8)
}

func (r *menuRow) Layout(c *guigui.Context, b *guigui.WidgetBounds, l *guigui.ChildLayouter) {
	v, _ := c.Env(r, bw.EnvKeyListItemColorType)
	state, _ := v.(bw.ListItemColorType)
	var style bw.TextStyle
	style.SetColor(state.TextColor(c))
	r.text.SetBaseStyle(&style)
	pad := bw.UnitSize(c) / 2
	rect := b.Bounds()
	rect.Min.X += pad
	l.LayoutWidget(&r.text, rect)
}

package desktop

import (
	"cmp"
	"image"
	"image/color"
	"slices"

	"github.com/guigui-gui/guigui"
	bw "github.com/guigui-gui/guigui/basicwidget"
)

// Guigui's menus have no text size, so draw each item at the transcript's.
type menuRows struct {
	guigui.WidgetSlice[*menuRow]
}

// Without glyphs, the items have no icon column.
func (m *menuRows) show(popup *bw.PopupMenu[int], size int, glyphs []string, items ...bw.PopupMenuItem[int]) {
	// A closing menu still draws its old rows, so never remove one.
	m.SetLen(max(m.Len(), len(items)))
	for i := range items {
		row := m.At(i)
		row.text.SetValue(items[i].Text)
		row.size, row.glyph = size, ""
		if glyphs != nil {
			row.glyph = glyphs[i]
		}
		items[i].Content = row
	}
	popup.SetItems(items)
}

// languages lists the spoken languages with their flags. The text for none
// comes first, if there is one.
func (m *menuRows) languages(popup *bw.PopupMenu[int], none, chosen string, act func(code string)) {
	codes := offered()
	if none != "" {
		codes = slices.Insert(codes, 0, "")
	}
	items := make([]bw.PopupMenuItem[int], len(codes))
	for i, code := range codes {
		items[i] = bw.PopupMenuItem[int]{Text: cmp.Or(languageName(code), none), Checked: code == chosen, Value: i}
	}
	m.show(popup, 0, nil, items...)
	for i, code := range codes {
		m.At(i).flag = code
	}
	popup.OnItemSelected(func(_ *guigui.Context, i int) { act(codes[i]) })
}

type menuRow struct {
	guigui.DefaultWidget
	icon  bw.Image
	text  bw.Text
	glyph string
	flag  string // A language, in place of the glyph.
	size  int    // Index into textSizes.
	font  *bw.FontFamily
}

func (r *menuRow) Build(c *guigui.Context, a *guigui.ChildAdder) error {
	c.SetPassthrough(r, true)
	if r.glyph != "" || r.flag != "" {
		a.AddWidget(&r.icon)
	}
	a.AddWidget(&r.text)
	r.text.SetVerticalAlign(bw.VerticalAlignMiddle)
	return nil
}

func (r *menuRow) style(clr color.Color) {
	var style bw.TextStyle
	if clr != nil {
		style.SetColor(clr)
	}
	if r.font != nil {
		style.SetFontFamily(r.font)
	}
	r.text.SetBaseStyle(&style)
}

func (r *menuRow) iconSize(u int) int { return int(float64(u) * textSizes[r.size] * 4 / 3) }

func (r *menuRow) Measure(c *guigui.Context, _ guigui.Constraints) image.Point {
	u := bw.UnitSize(c)
	r.style(nil)
	r.text.SetFontSize(float64(u) * textSizes[r.size])
	width := r.text.Measure(c, guigui.Constraints{}).X + u
	if r.glyph != "" || r.flag != "" {
		width += r.iconSize(u) + u/3
	}
	return image.Pt(width, 11*u/8)
}

func (r *menuRow) Layout(c *guigui.Context, b *guigui.WidgetBounds, l *guigui.ChildLayouter) {
	v, _ := c.Env(r, bw.EnvKeyListItemColorType)
	state, _ := v.(bw.ListItemColorType)
	r.style(state.TextColor(c))
	u := bw.UnitSize(c)
	rect := b.Bounds()
	rect.Min.X += u / 2
	if r.glyph != "" {
		if state == bw.ListItemColorTypeItemDisabled {
			state = bw.ListItemColorTypeDefault // Guigui dims a disabled image itself.
		}
		size := r.iconSize(u)
		r.icon.SetImage(iconImage(r.glyph, color.RGBAModel.Convert(state.TextColor(c)).(color.RGBA), size))
		at := image.Pt(rect.Min.X, rect.Min.Y+(rect.Dy()-size)/2)
		l.LayoutWidget(&r.icon, image.Rectangle{Min: at, Max: at.Add(image.Pt(size, size))})
		rect.Min.X += size + u/3
	}
	if r.flag != "" {
		size := r.iconSize(u) * 7 / 8
		r.icon.SetImage(flagImage(r.flag))
		at := image.Pt(rect.Min.X, rect.Min.Y+(rect.Dy()-3*size/4)/2)
		l.LayoutWidget(&r.icon, image.Rectangle{Min: at, Max: at.Add(image.Pt(size, 3*size/4))})
		rect.Min.X += size + u/2
	}
	l.LayoutWidget(&r.text, rect)
}

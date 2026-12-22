package desktop

import (
	"image"

	"github.com/guigui-gui/guigui"
	bw "github.com/guigui-gui/guigui/basicwidget"
	"github.com/linuxmatters/jive-studio/internal/review"
)

// The time belongs to the incoming speech, not the start of its clip.
type orderRow struct {
	guigui.DefaultWidget
	name, stamp, clip bw.Text
}

func (r *orderRow) Build(c *guigui.Context, a *guigui.ChildAdder) error {
	c.SetPassthrough(r, true)
	for _, t := range []*bw.Text{&r.name, &r.stamp, &r.clip} {
		a.AddWidget(t)
		t.SetVerticalAlign(bw.VerticalAlignMiddle)
		t.SetEllipsisString("…")
	}
	r.stamp.SetHorizontalAlign(bw.HorizontalAlignEnd)
	r.stamp.SetScale(0.94)
	r.clip.SetScale(0.96)
	return nil
}

func (r *orderRow) Layout(c *guigui.Context, b *guigui.WidgetBounds, l *guigui.ChildLayouter) {
	v, _ := c.Env(r, bw.EnvKeyListItemColorType)
	state, _ := v.(bw.ListItemColorType)
	var style bw.TextStyle
	style.SetColor(state.TextColor(c))
	style.SetTabular(true)
	r.stamp.SetBaseStyle(&style)
	style.SetBold(true)
	r.name.SetBaseStyle(&style)
	style.SetBold(false)
	if state != bw.ListItemColorTypeHighlighted {
		style.SetColor(subtle)
	}
	r.clip.SetBaseStyle(&style)

	rect := b.Bounds()
	pad := bw.ListItemTextPadding(c)
	rect.Min.X += pad.Start
	rect.Max.X -= pad.End
	mid := rect.Min.Y + rect.Dy()/2
	line := bw.LineHeight(c)
	l.LayoutWidget(&r.name, image.Rect(rect.Min.X, mid-line, rect.Max.X-4*bw.UnitSize(c), mid))
	l.LayoutWidget(&r.stamp, image.Rect(rect.Min.X, mid-line, rect.Max.X, mid))
	l.LayoutWidget(&r.clip, image.Rect(rect.Min.X, mid, rect.Max.X, mid+line))
}

func stingRole(b review.Break) string {
	switch {
	case b.Silent:
		return "No sting"
	case b.Clip != nil:
		return "Custom sting"
	default:
		return "Default sting"
	}
}

func (p *musicPanel) list(c *guigui.Context) {
	s := p.root.session
	m := s.Music
	lo, hi := p.root.programme()
	p.rows.SetLen(len(m.Breaks) + 2)
	items := make([]bw.ListItem[int], 0, p.rows.Len())
	add := func(id int, name, title string, at int, role string, clip *review.Clip) {
		row := p.rows.At(len(items))
		row.name.SetValue(name)
		row.stamp.SetValue(exactClock(sampleMS(at)))
		switch {
		case clip != nil && clip.Role != "" && id >= firstBreakRow:
			role = clip.Name()
			if m.Breaks[id-firstBreakRow].Clip == nil {
				role += " (default)"
			}
		case clip != nil:
			role += "   ·   " + clip.Name()
		case id < firstBreakRow || !m.Breaks[id-firstBreakRow].Silent:
			role += "   ·   Not set"
		}
		if title != "" {
			role = title + "   ·   " + role
		}
		if id >= firstBreakRow && m.Breaks[id-firstBreakRow].Join {
			for _, placement := range p.root.player.placements {
				if placement.Break == id-firstBreakRow && placement.Review {
					role = "Check join   ·   " + role
					break
				}
			}
		}
		row.clip.SetValue(role)
		items = append(items, bw.ListItem[int]{Value: id, Content: row})
	}
	add(introRow, "Segment 1", m.OpeningTitle, lo, "Intro", m.Intro)
	for _, i := range m.BreakOrder() {
		b := m.Breaks[i]
		role := stingRole(b)
		if b.Advert {
			role = "Advert"
		}
		add(firstBreakRow+i, m.BreakLabel(i), b.Title, s.OriginFrame+b.Anchor, role, b.EffectiveClip(m))
	}
	add(outroRow, "End", "", hi, "Outro", m.Outro)
	p.roles.SetStyle(bw.ListStyleSidebar)
	p.roles.SetItemHeight(2 * bw.UnitSize(c))
	p.roles.SetItems(items)
	// The reusable sting is a setting, not another item in listening order.
	selected := p.roles.IndexByValue(p.row)
	if p.roles.SelectedItemIndex() != selected {
		p.roles.SelectItemByIndex(selected)
		if selected >= 0 {
			p.roles.EnsureItemVisibleByIndex(selected)
		}
	}
	p.roles.OnItemSelected(func(_ *guigui.Context, index int) {
		if item, ok := p.roles.ItemByIndex(index); ok && item.Value != p.row {
			p.root.stopMusicPreview()
			p.row = item.Value
		}
	})
}

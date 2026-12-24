package desktop

import (
	"fmt"
	"image"

	"github.com/guigui-gui/guigui"
	bw "github.com/guigui-gui/guigui/basicwidget"
	"github.com/linuxmatters/jive-studio/internal/locale"
	"github.com/nicksnyder/go-i18n/v2/i18n"
)

type orderRow struct {
	guigui.DefaultWidget
	name, stamp, title bw.Text
}

func (r *orderRow) Build(c *guigui.Context, a *guigui.ChildAdder) error {
	c.SetPassthrough(r, true)
	for _, t := range []*bw.Text{&r.name, &r.stamp, &r.title} {
		a.AddWidget(t)
		t.SetVerticalAlign(bw.VerticalAlignMiddle)
		t.SetEllipsisString("…")
	}
	r.stamp.SetHorizontalAlign(bw.HorizontalAlignEnd)
	r.stamp.SetScale(0.94)
	r.title.SetScale(0.96)
	r.title.SetMultiline(true)
	r.title.SetWrapMode(bw.WrapModeNormal)
	r.title.SetVerticalAlign(bw.VerticalAlignTop)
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
		style.SetColor(theme.subtle)
	}
	r.title.SetBaseStyle(&style)
	inProjectForms(&r.title)

	rect := b.Bounds()
	pad := bw.ListItemTextPadding(c)
	rect.Min.X += pad.Start
	rect.Max.X -= pad.End
	line := bw.LineHeight(c)
	top := rect.Min.Y + (rect.Dy()-3*line)/2
	l.LayoutWidget(&r.name, image.Rect(rect.Min.X, top, rect.Max.X-5*bw.UnitSize(c)/2, top+line))
	l.LayoutWidget(&r.stamp, image.Rect(rect.Min.X, top, rect.Max.X, top+line))
	l.LayoutWidget(&r.title, image.Rect(rect.Min.X, top+line, rect.Max.X, top+3*line))
}

func (p *musicPanel) list(c *guigui.Context) {
	r := p.root
	s := r.session
	m := s.Music
	lo, _ := r.mixBounds()
	p.rows.SetLen(len(m.Breaks) + 2)
	items := make([]bw.ListItem[int], 0, p.rows.Len())
	add := func(id int, name, title string, out int) {
		row := p.rows.At(len(items))
		row.name.SetValue(name)
		row.title.SetValue(title)
		stamp := ""
		if id != outroRow {
			stamp = "-"
			if s.Synced() && r.musicIssue == "" && out >= lo {
				sec := (out - lo) / playbackRate
				stamp = fmt.Sprintf("%02d:%02d", sec/60, sec%60)
			}
		}
		row.stamp.SetValue(stamp)
		items = append(items, bw.ListItem[int]{Value: id, Content: row})
	}
	title := m.OpeningTitle
	if title == "" {
		title = locale.Say(introText)
	}
	add(introRow, locale.Say(segment1Text), title, lo)
	for _, i := range m.BreakOrder() {
		b := m.Breaks[i]
		title := b.Title
		if title == "" {
			switch clip := b.EffectiveClip(m); {
			case clip != nil:
				title = clip.Title
			case b.Advert:
				title = locale.Say(i18n.Message{ID: "no-advert", Other: "No advert"})
			default:
				title = locale.Say(i18n.Message{ID: "no-bumper", Other: "No bumper"})
			}
		}
		// The player includes the preamble. Subtract it from the placed
		// clip start, or from the incoming speech at an unassigned marker.
		out := r.player.OutputTime(s.OriginFrame + b.Anchor)
		for _, placement := range r.player.placements {
			if placement.Break == i {
				out = placement.Output
				break
			}
		}
		add(firstBreakRow+i, m.BreakLabel(i), title, out)
	}
	add(outroRow, locale.Say(endText), locale.Say(outroText), 0)
	p.roles.SetStyle(bw.ListStyleSidebar)
	p.roles.SetItemHeight(3 * bw.UnitSize(c))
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
			p.chapter.CommitWithCurrentInputValue()
			p.root.stopMusicPreview()
			p.row = item.Value
		}
	})
}

package desktop

import (
	"fmt"
	"image"

	"github.com/guigui-gui/guigui"
	bw "github.com/guigui-gui/guigui/basicwidget"
	"github.com/linuxmatters/jive-studio/internal/locale"
	"github.com/nicksnyder/go-i18n/v2/i18n"
)

type episodeField struct {
	name  bw.Text
	input bw.TextInput
}

type episodePanel struct {
	guigui.DefaultWidget
	root                       *studio
	heading, recorded, publish bw.Text
	number, title, summary     episodeField
	record, release            tool
	advice, count              bw.Text
}

func (p *episodePanel) Build(c *guigui.Context, a *guigui.ChildAdder) error {
	draft, picker := &p.root.exportPanel, &p.root.showPanel.picker
	pub := &draft.details
	a.AddWidget(&p.heading)
	scale := 1.4
	if p.root.compact {
		scale = 1.2
	}
	label(&p.heading, locale.Say(episodeText), theme.ink, scale, true)
	field := func(f *episodeField, name, hint string, value *string) {
		a.AddWidget(&f.name)
		a.AddWidget(&f.input)
		label(&f.name, name, theme.ink, 1, true)
		f.input.SetValue(*value)
		inProjectForms(&f.input)
		f.input.SetPlaceholder(hint)
		f.input.SetVerticalAlign(bw.VerticalAlignMiddle)
		f.input.OnValueChanged(func(_ *guigui.Context, text string, _ bool) {
			if text != *value {
				*value = text
				draft.change()
			}
		})
	}
	field(&p.number, locale.Say(i18n.Message{ID: "episode-number", Other: "Episode number"}), "", &pub.Number)
	a.AddWidget(&p.recorded)
	label(&p.recorded, locale.Say(recordingDateText), theme.ink, 1, true)
	date := pub.Date
	if len(pub.RecordingDates) != 0 {
		date = locale.Say(i18n.Message{ID: "check-dates", Other: "Check dates…"})
	} else if date == "" {
		date = locale.Say(i18n.Message{ID: "choose-date", Other: "Choose date…"})
	}
	p.record.add(c, a, "", date, locale.Say(i18n.Message{ID: "set-the-recording-date", Other: "Set the recording date"}), true, func() { picker.open(draft, true) })
	a.AddWidget(&p.publish)
	publication := locale.Say(i18n.Message{
		ID:          "publication",
		Description: "The date of publication.",
		Other:       "Publication",
	})
	if pub.PublishZone != "" {
		publication = locale.Say(i18n.Message{
			ID:          "publication-place",
			Description: "The date of publication. Place is a city.",
			Other:       "Publication ({{.Place}})",
		}, locale.With{"Place": place(pub.PublishZone)})
	}
	label(&p.publish, publication, theme.ink, 1, true)
	p.publish.SetEllipsisString("…")
	when := locale.Say(i18n.Message{ID: "choose-date-time-and-zone", Other: "Choose date, time and zone…"})
	if pub.PublishedAt() != "" {
		when = pub.PublishDate + " · " + pub.PublishTime + " UTC" + pub.PublishOffset
	}
	p.release.add(c, a, "", when, locale.Say(i18n.Message{
		ID:    "set-the-publication-date-time-and-zone",
		Other: "Set the publication date, time and zone",
	}), true, func() { picker.open(draft, false) })

	field(&p.title, locale.Say(titleText), locale.Say(i18n.Message{
		ID:    "episode-title-without-the-number",
		Other: "Episode title without the number",
	}), &pub.Title)
	field(&p.summary, locale.Say(i18n.Message{ID: "summary", Other: "Summary"}), locale.Say(i18n.Message{
		ID:    "plain-text-for-the-feed-and-video",
		Other: "Plain text for the feed and video",
	}), &pub.Summary)
	monospace(&p.summary.input, p.root.page.size)
	p.summary.input.SetMultiline(true)
	p.summary.input.SetVerticalAlign(bw.VerticalAlignTop)
	p.summary.input.SetWrapMode(bw.WrapModeNormal)
	a.AddWidget(&p.advice)
	a.AddWidget(&p.count)
	n, advice := pub.SummaryAdvice()
	label(&p.advice, advice, theme.warning.text, 1, false)
	colour := theme.subtle
	if n > 240 {
		colour = theme.warning.text
	}
	label(&p.count, fmt.Sprintf("%d / 240", n), colour, 1, false)
	p.count.SetHorizontalAlign(bw.HorizontalAlignEnd)

	if picker.popup.IsOpen() {
		a.AddWidget(&picker.popup)
		picker.popup.SetContent(picker)
		picker.popup.SetBackgroundDark(true)
		picker.popup.SetTintColor(theme.chrome)
	}
	return nil
}

func (p *episodePanel) Layout(c *guigui.Context, b *guigui.WidgetBounds, l *guigui.ChildLayouter) {
	u := bw.UnitSize(c)
	margin, y := 9*u/8, 7*u/8
	if p.root.compact {
		margin, y = 3*u/4, u/2
	}
	w := min(35*u, b.Bounds().Dx()-2*margin)
	origin := b.Bounds().Min.Add(image.Pt((b.Bounds().Dx()-w)/2, 0))
	rect := func(x, y, width, height int) image.Rectangle {
		return image.Rect(x, y, x+width, y+height).Add(origin)
	}
	l.LayoutWidget(&p.heading, rect(0, y, w, u))
	y += 3 * u / 2
	size, gap, step := 4*u/3, u/3, 25*u/8
	number := p.number.name.Measure(c, guigui.Constraints{}).X
	record := (w - number - 2*gap) / 3
	release := number + record + 2*gap
	l.LayoutWidget(&p.number.name, rect(0, y, number, u))
	l.LayoutWidget(&p.number.input, rect(0, y+u, number, size))
	l.LayoutWidget(&p.recorded, rect(number+gap, y, record, u))
	p.record.place(l, rect(number+gap, y+u, record, size))
	l.LayoutWidget(&p.publish, rect(release, y, w-release, u))
	p.release.place(l, rect(release, y+u, w-release, size))
	y += step
	l.LayoutWidget(&p.title.name, rect(0, y, w, u))
	l.LayoutWidget(&p.title.input, rect(0, y+u, w, size))
	y += step
	count := wide(c, 5*u, &p.count)
	l.LayoutWidget(&p.summary.name, rect(0, y, w-count, u))
	l.LayoutWidget(&p.count, rect(w-count, y, count, u))
	height := int(float64(5*u) * textSizes[p.root.page.size] / textSizes[0])
	l.LayoutWidget(&p.summary.input, rect(0, y+u, w, height))
	l.LayoutWidget(&p.advice, rect(0, y+u+height, w, u))

	if picker := &p.root.showPanel.picker; picker.popup.IsOpen() {
		// The calendar is wider than the form in the smallest window.
		size := image.Pt(26*u, 15*u)
		at := c.AppBounds().Min.Add(c.AppBounds().Size().Sub(size).Div(2))
		l.LayoutWidget(&picker.popup, image.Rectangle{Min: at, Max: at.Add(size)})
	}
}

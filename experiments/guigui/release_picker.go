package desktop

import (
	"fmt"
	"image"
	"strconv"
	"strings"
	"time"

	"github.com/guigui-gui/guigui"
	bw "github.com/guigui-gui/guigui/basicwidget"
	"github.com/linuxmatters/jive-studio/internal/review"
)

type releasePicker struct {
	guigui.DefaultWidget
	popup                                   bw.Popup
	draft                                   *exportPanel
	month                                   time.Time
	date, offset                            string
	heading, selected, timeLabel, zoneLabel bw.Text
	weekday                                 [7]bw.Text
	days                                    [31]bw.Button
	clock                                   bw.Combobox
	zone                                    bw.Select[string]
	prev, next, clear, cancel, set          tool
}

func (p *releasePicker) open(draft *exportPanel) {
	p.draft = draft
	pub := &draft.details
	p.date, p.offset = pub.PublishDate, pub.PublishOffset
	p.clock.TextInput().ForceSetValue(pub.PublishTime)
	day, err := time.Parse(time.DateOnly, p.date)
	if err != nil {
		day = time.Now() // Browse this month, without selecting any day.
	}
	p.month = time.Date(day.Year(), day.Month(), 1, 0, 0, 0, 0, time.UTC)
	p.popup.SetOpen(true)
}

func (p *releasePicker) apply(date, clock, offset string) {
	pub := &p.draft.details
	if pub.PublishDate != date || pub.PublishTime != clock || pub.PublishOffset != offset {
		pub.PublishDate, pub.PublishTime, pub.PublishOffset = date, clock, offset
		p.draft.change()
	}
	p.popup.SetOpen(false)
}

var timeChoices = func() []string {
	var choices []string
	for h := range 24 {
		choices = append(choices, fmt.Sprintf("%02d:00", h), fmt.Sprintf("%02d:30", h))
	}
	return choices
}()

var zoneChoices = func() []bw.SelectItem[string] {
	items := []bw.SelectItem[string]{{Text: "Choose offset"}}
	for _, value := range strings.Fields(`
		-12:00 -11:00 -10:00 -09:30 -09:00 -08:00 -07:00 -06:00 -05:00 -04:00 -03:30 -03:00 -02:00 -01:00
		+00:00 +01:00 +02:00 +03:00 +03:30 +04:00 +04:30 +05:00 +05:30 +05:45 +06:00 +06:30 +07:00
		+08:00 +08:45 +09:00 +09:30 +10:00 +10:30 +11:00 +12:00 +12:45 +13:00 +13:45 +14:00`) {
		items = append(items, bw.SelectItem[string]{Text: "UTC" + value, Value: value})
	}
	return items
}()

func (p *releasePicker) Build(c *guigui.Context, a *guigui.ChildAdder) error {
	a.AddWidget(&p.heading)
	label(&p.heading, p.month.Format("January 2006"), ink, 1.12, true)
	p.heading.SetHorizontalAlign(bw.HorizontalAlignCenter)
	p.prev.add(c, a, "", "‹", "Previous month", true, func() { p.month = p.month.AddDate(0, -1, 0) })
	p.next.add(c, a, "", "›", "Next month", true, func() { p.month = p.month.AddDate(0, 1, 0) })
	for i, day := range []string{"Mo", "Tu", "We", "Th", "Fr", "Sa", "Su"} {
		a.AddWidget(&p.weekday[i])
		label(&p.weekday[i], day, subtle, 1, false)
		p.weekday[i].SetHorizontalAlign(bw.HorizontalAlignCenter)
	}
	for i := range p.month.AddDate(0, 1, -1).Day() {
		b := &p.days[i]
		a.AddWidget(b)
		date := p.month.AddDate(0, 0, i).Format(time.DateOnly)
		b.SetText(strconv.Itoa(i + 1))
		b.SetType(bw.ButtonTypeNormal)
		if date == p.date {
			b.SetType(bw.ButtonTypePrimary)
		}
		b.OnDown(func(*guigui.Context) { p.date = date })
	}

	a.AddWidget(&p.selected)
	a.AddWidget(&p.timeLabel)
	a.AddWidget(&p.clock)
	a.AddWidget(&p.zoneLabel)
	a.AddWidget(&p.zone)
	date := p.date
	if date == "" {
		date = "Choose a day"
	}
	label(&p.selected, date, ink, 1.12, true)
	label(&p.timeLabel, "Time (HH:MM)", ink, 1, true)
	p.clock.SetAllowFreeInput(true)
	p.clock.SetItems(timeChoices)
	p.clock.TextInput().SetPlaceholder("24-hour time")
	p.clock.TextInput().SetVerticalAlign(bw.VerticalAlignMiddle)
	clock := p.clock.Value()
	t, err := time.Parse("15:04", clock)
	p.clock.SetError(len(clock) >= 4 && (err != nil || t.Format("15:04") != clock))
	label(&p.zoneLabel, "Time zone", ink, 1, true)
	p.zone.SetItems(zoneChoices)
	p.zone.SelectItemByValue(p.offset)
	p.zone.OnItemSelected(func(_ *guigui.Context, index int) { p.offset = zoneChoices[index].Value })

	choice := review.Publication{PublishDate: p.date, PublishTime: clock, PublishOffset: p.offset}
	p.clear.add(c, a, "", "Clear", "Remove the publication date, time and zone", p.draft.details.PublishDate != "", func() { p.apply("", "", "") })
	p.cancel.add(c, a, "", "Cancel", "Keep the previous selection", true, func() { p.popup.SetOpen(false) })
	p.set.add(c, a, "", "Set", "Use this date, time and zone", choice.PublishedAt() != "", func() { p.apply(p.date, p.clock.Value(), p.offset) })
	p.set.button.SetType(bw.ButtonTypePrimary)
	return nil
}

func (p *releasePicker) Layout(c *guigui.Context, b *guigui.WidgetBounds, l *guigui.ChildLayouter) {
	u := bw.UnitSize(c)
	body := b.Bounds().Inset(u)
	w, size := body.Dx(), bw.LineHeight(c)+2*bw.RoundedCornerRadius(c)
	rect := func(x, y, width int) image.Rectangle {
		return image.Rect(x, y, x+width, y+size).Add(body.Min)
	}
	step := 3 * u / 2
	p.prev.place(l, rect(0, 0, size))
	p.next.place(l, rect(7*step-size, 0, size))
	l.LayoutWidget(&p.heading, rect(size, 0, 7*step-2*size))
	for i := range p.weekday {
		l.LayoutWidget(&p.weekday[i], rect(i*step, step, step))
	}
	first := (int(p.month.Weekday()) + 6) % 7
	for i := range p.month.AddDate(0, 1, -1).Day() {
		slot := first + i
		l.LayoutWidget(&p.days[i], rect(slot%7*step, 3*u+slot/7*(size+u/8), step-u/8))
	}
	x := 8 * step
	l.LayoutWidget(&p.selected, rect(x, 0, w-x))
	l.LayoutWidget(&p.timeLabel, rect(x, 5*u/2, w-x))
	l.LayoutWidget(&p.clock, rect(x, 15*u/4, w-x))
	l.LayoutWidget(&p.zoneLabel, rect(x, 11*u/2, w-x))
	l.LayoutWidget(&p.zone, rect(x, 27*u/4, w-x))
	y := body.Dy() - size
	p.clear.place(l, rect(0, y, 3*u))
	p.cancel.place(l, rect(w-7*u, y, 7*u/2))
	p.set.place(l, rect(w-3*u, y, 3*u))
}

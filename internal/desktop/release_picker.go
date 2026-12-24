package desktop

import (
	"fmt"
	"image"
	"os"
	"path/filepath"
	"slices"
	"strconv"
	"strings"
	"time"
	_ "time/tzdata" // Resolve saved zones offline even without system zone files.

	"github.com/guigui-gui/guigui"
	bw "github.com/guigui-gui/guigui/basicwidget"
	"github.com/linuxmatters/jive-studio/internal/locale"
	"github.com/linuxmatters/jive-studio/internal/review"
	"github.com/nicksnyder/go-i18n/v2/i18n"
)

type releasePicker struct {
	guigui.DefaultWidget
	popup                                   bw.Popup
	draft                                   *exportPanel
	recording                               bool
	month                                   time.Time
	date, zoneName, offset                  string
	locations                               []*time.Location
	dateInput                               bw.TextInput
	sources, occurrence                     bw.Select[string]
	notice                                  bw.Text
	repeated                                bool
	heading, selected, timeLabel, zoneLabel bw.Text
	weekday                                 [7]bw.Text
	days                                    [31]bw.Button
	clock                                   bw.Combobox
	zone                                    bw.Select[string]
	prev, next, clear, cancel, set          tool
}

// The headings of the calendar.
var months = [12]i18n.Message{
	{ID: "month-january", Other: "January {{.Year}}"},
	{ID: "month-february", Other: "February {{.Year}}"},
	{ID: "month-march", Other: "March {{.Year}}"},
	{ID: "month-april", Other: "April {{.Year}}"},
	{ID: "month-may", Other: "May {{.Year}}"},
	{ID: "month-june", Other: "June {{.Year}}"},
	{ID: "month-july", Other: "July {{.Year}}"},
	{ID: "month-august", Other: "August {{.Year}}"},
	{ID: "month-september", Other: "September {{.Year}}"},
	{ID: "month-october", Other: "October {{.Year}}"},
	{ID: "month-november", Other: "November {{.Year}}"},
	{ID: "month-december", Other: "December {{.Year}}"},
}

func (p *releasePicker) open(draft *exportPanel, recording bool) {
	p.draft, p.recording = draft, recording
	pub := &draft.details
	if recording {
		p.date = pub.Date
		p.dateInput.ForceSetValue(p.date)
	} else {
		p.date, p.offset, p.zoneName = pub.PublishDate, pub.PublishOffset, pub.PublishZone
		clock := pub.PublishTime
		if p.date == "" && clock == "" && p.offset == "" && p.zoneName == "" {
			p.date, clock, p.zoneName = time.Now().Format(time.DateOnly), "15:30", localZone()
		}
		p.clock.TextInput().ForceSetValue(clock)
		p.locations = publicationZones(p.zoneName)
	}
	p.month = time.Now()
	if recording && p.date == "" && len(pub.RecordingDates) != 0 {
		p.showMonth(pub.RecordingDates[0])
	} else {
		p.showMonth(p.date)
	}
	p.popup.SetOpen(true)
}

func (p *releasePicker) showMonth(date string) {
	day, err := time.Parse(time.DateOnly, date)
	if err != nil {
		day = p.month
	}
	p.month = time.Date(day.Year(), day.Month(), 1, 0, 0, 0, 0, time.UTC)
}

func (p *releasePicker) setRecording(date string) {
	pub := &p.draft.details
	if pub.Date != date || len(pub.RecordingDates) != 0 {
		pub.Date, pub.RecordingDates = date, nil
		p.draft.change()
	}
	p.popup.SetOpen(false)
}

func (p *releasePicker) apply(date, clock, offset, zone string) {
	pub := &p.draft.details
	if pub.PublishDate != date || pub.PublishTime != clock || pub.PublishOffset != offset || pub.PublishZone != zone {
		pub.PublishDate, pub.PublishTime, pub.PublishOffset, pub.PublishZone = date, clock, offset, zone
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

// unnamedZone stands for the zone of this computer when it has no name.
const unnamedZone = "Local"

func localZone() string {
	name := time.Local.String()
	if name == unnamedZone {
		target, _ := os.Readlink("/etc/localtime")
		if _, zone, ok := strings.Cut(target, "zoneinfo/"); ok {
			name = zone
		} else if data, err := os.ReadFile("/etc/timezone"); err == nil {
			name = strings.TrimSpace(string(data))
		}
	}
	if _, err := time.LoadLocation(name); err != nil || name == "" {
		return unnamedZone
	}
	return name
}

func place(zone string) string {
	return strings.ReplaceAll(filepath.Base(zone), "_", " ")
}

func publicationZones(selected string) []*time.Location {
	names := []string{"UTC", "Europe/London", "America/New_York", "Europe/Paris", "Asia/Tokyo", "Australia/Sydney"}
	for _, file := range []string{"/usr/share/zoneinfo/zone.tab", "/etc/zoneinfo/zone.tab"} {
		data, err := os.ReadFile(file)
		if err != nil {
			continue
		}
		for line := range strings.Lines(string(data)) {
			if fields := strings.Fields(line); !strings.HasPrefix(line, "#") && len(fields) >= 3 {
				names = append(names, fields[2])
			}
		}
		break
	}
	if selected != "" && !slices.Contains(names, selected) {
		names = append(names, selected)
	}
	slices.SortFunc(names, func(a, b string) int { return strings.Compare(place(a), place(b)) })
	var zones []*time.Location
	for _, name := range slices.Compact(names) {
		if loc, err := time.LoadLocation(name); err == nil {
			zones = append(zones, loc)
		}
	}
	return zones
}

func (p *releasePicker) Build(c *guigui.Context, a *guigui.ChildAdder) error {
	// Add the input first so its text selection cannot capture calendar clicks.
	if p.recording {
		a.AddWidget(&p.dateInput)
	} else {
		a.AddWidget(&p.clock)
	}
	a.AddWidget(&p.heading)
	label(&p.heading, locale.Say(months[p.month.Month()-1], locale.With{"Year": p.month.Year()}), theme.ink, 1.12, true)
	p.heading.SetHorizontalAlign(bw.HorizontalAlignCenter)
	p.prev.add(c, a, "", "‹", locale.Say(i18n.Message{ID: "previous-month", Other: "Previous month"}), true, func() { p.month = p.month.AddDate(0, -1, 0) })
	p.next.add(c, a, "", "›", locale.Say(i18n.Message{ID: "next-month", Other: "Next month"}), true, func() { p.month = p.month.AddDate(0, 1, 0) })
	for i, day := range locale.Weekdays() {
		a.AddWidget(&p.weekday[i])
		label(&p.weekday[i], day, theme.subtle, 1, false)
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
		b.OnDown(func(*guigui.Context) {
			if p.date != date {
				p.offset = ""
			}
			p.date = date
			if p.recording {
				p.dateInput.ForceSetValue(date)
			}
		})
	}

	a.AddWidget(&p.selected)
	p.cancel.add(c, a, "", locale.Say(cancelText), locale.Say(i18n.Message{ID: "keep-the-previous-selection", Other: "Keep the previous selection"}), true, func() { p.popup.SetOpen(false) })
	p.set.button.SetType(bw.ButtonTypePrimary)
	if p.recording {
		label(&p.selected, locale.Say(recordingDateText), theme.ink, 1.12, true)
		p.dateInput.SetPlaceholder(locale.Say(i18n.Message{
			ID:          "date-pattern",
			Description: "Year, month and day. Use the letters that people know for them, such as JJJJ-MM-TT, and keep the order.",
			Other:       "YYYY-MM-DD",
		}))
		p.dateInput.SetVerticalAlign(bw.VerticalAlignMiddle)
		p.dateInput.OnValueChanged(func(_ *guigui.Context, date string, _ bool) {
			p.date = date
			p.showMonth(date)
		})
		_, err := time.Parse(time.DateOnly, p.date)
		p.dateInput.SetError(p.date != "" && err != nil)
		pub := &p.draft.details
		if dates := pub.RecordingDates; len(dates) != 0 {
			a.AddWidget(&p.zoneLabel)
			label(&p.zoneLabel, locale.Say(i18n.Message{ID: "source-dates-differ", Other: "Source dates differ"}), theme.warning.text, 1, true)
			a.AddWidget(&p.sources)
			items := []bw.SelectItem[string]{{Text: strings.Join(dates, "  /  ")}}
			for _, date := range dates {
				items = append(items, bw.SelectItem[string]{Text: date, Value: date})
			}
			p.sources.SetItems(items)
			p.sources.SelectItemByValue(p.date)
			p.sources.OnItemSelected(func(_ *guigui.Context, index int) {
				p.dateInput.ForceSetValue(items[index].Value)
			})
		}
		p.clear.add(c, a, "", locale.Say(clearText), locale.Say(i18n.Message{
			ID:    "leave-the-recording-date-unset",
			Other: "Leave the recording date unset",
		}), pub.Date != "" || len(pub.RecordingDates) != 0, func() { p.setRecording("") })
		p.set.add(c, a, "", locale.Say(applyText), locale.Say(i18n.Message{ID: "use-this-recording-date", Other: "Use this recording date"}), err == nil, func() { p.setRecording(p.date) })
		return nil
	}
	a.AddWidget(&p.timeLabel)
	a.AddWidget(&p.zoneLabel)
	a.AddWidget(&p.zone)
	date := p.date
	if date == "" {
		date = locale.Say(i18n.Message{ID: "choose-a-day", Other: "Choose a day"})
	}
	label(&p.selected, date, theme.ink, 1.12, true)
	label(&p.timeLabel, locale.Say(i18n.Message{ID: "time-hh-mm", Other: "Time (HH:MM)"}), theme.ink, 1, true)
	p.clock.SetAllowFreeInput(true)
	p.clock.SetItems(timeChoices)
	p.clock.TextInput().SetPlaceholder(locale.Say(i18n.Message{ID: "24-hour-time", Other: "24-hour time"}))
	p.clock.TextInput().SetVerticalAlign(bw.VerticalAlignMiddle)
	clock := p.clock.Value()
	p.clock.OnValueChanged(func(_ *guigui.Context, value string, _ bool) {
		if value != clock {
			p.offset = ""
		}
	})
	wall, err := time.Parse("2006-01-02 15:04", p.date+" "+clock)
	p.clock.SetError(len(clock) >= 4 && (err != nil || wall.Format("15:04") != clock))
	label(&p.zoneLabel, locale.Say(i18n.Message{ID: "time-zone", Other: "Time zone"}), theme.ink, 1, true)
	pub := &p.draft.details
	var items []bw.SelectItem[string]
	var selected []time.Time
	if pub.PublishZone == "" && pub.PublishOffset != "" {
		items = append(items, bw.SelectItem[string]{Text: locale.Say(i18n.Message{
			ID:          "fixed-offset",
			Description: "A time zone that is only a distance from UTC, such as UTC+02:00.",
			Other:       "Fixed UTC{{.Offset}}",
		}, locale.With{"Offset": pub.PublishOffset})})
	}
	for _, loc := range p.locations {
		name := loc.String()
		text := place(name)
		if err == nil {
			times := review.PublicationTimes(wall, loc)
			if name == p.zoneName {
				selected = times
			}
			switch len(times) {
			case 0:
				text = locale.Say(i18n.Message{
					ID:          "time-skipped",
					Description: "The clock jumps over this time in spring.",
					Other:       "{{.Time}} (skipped)",
				}, locale.With{"Time": text})
			case 1:
				text += times[0].Format("   MST   UTC-07:00")
			default:
				text = locale.Say(i18n.Message{
					ID:          "time-repeated",
					Description: "This time occurs twice in autumn.",
					Other:       "{{.Time}} (repeated)",
				}, locale.With{"Time": text})
			}
		}
		items = append(items, bw.SelectItem[string]{Value: name, Text: text})
	}
	p.zone.SetItems(items)
	p.zone.SelectItemByValue(p.zoneName)
	p.zone.OnItemSelected(func(_ *guigui.Context, index int) { p.zoneName, p.offset = items[index].Value, "" })
	var offset, notice string
	p.repeated = len(selected) > 1
	switch {
	case p.zoneName == "":
		offset = pub.PublishOffset
	case p.repeated:
		notice = locale.Say(i18n.Message{ID: "this-time-occurs-twice", Other: "This time occurs twice."})
		a.AddWidget(&p.occurrence)
		choices := []bw.SelectItem[string]{{Text: locale.Say(i18n.Message{ID: "choose-an-offset", Other: "Choose an offset…"})}}
		for _, t := range selected {
			value := t.Format("-07:00")
			choices = append(choices, bw.SelectItem[string]{Text: t.Format("MST   UTC-07:00"), Value: value})
			if p.offset == value {
				offset = value
			}
		}
		p.occurrence.SetItems(choices)
		p.occurrence.SelectItemByValue(offset)
		p.occurrence.OnItemSelected(func(_ *guigui.Context, index int) { p.offset = choices[index].Value })
	case len(selected) == 1:
		offset = selected[0].Format("-07:00")
	case err == nil:
		notice = locale.Say(i18n.Message{
			ID:    "clock-jumps-forward-choose-another-time",
			Other: "Clock jumps forward. Choose another time.",
		})
	}
	a.AddWidget(&p.notice)
	label(&p.notice, notice, theme.warning.text, 1, false)
	choice := review.Publication{PublishDate: p.date, PublishTime: clock, PublishOffset: offset}
	p.clear.add(c, a, "", locale.Say(clearText), locale.Say(i18n.Message{
		ID:    "remove-the-publication-date-time-and-zone",
		Other: "Remove the publication date, time and zone",
	}), pub.PublishDate != "", func() { p.apply("", "", "", "") })
	p.set.add(c, a, "", locale.Say(applyText), locale.Say(i18n.Message{ID: "use-this-date-time-and-zone", Other: "Use this date, time and zone"}), choice.PublishedAt() != "", func() {
		zone := p.zoneName
		if zone == unnamedZone {
			zone = "" // Do not reinterpret an unnamed host zone on another computer.
		}
		p.apply(p.date, clock, offset, zone)
	})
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
	if p.recording {
		l.LayoutWidget(&p.dateInput, rect(x, 3*u/2, w-x))
		if len(p.draft.details.RecordingDates) != 0 {
			l.LayoutWidget(&p.zoneLabel, rect(x, 4*u, w-x))
			l.LayoutWidget(&p.sources, rect(x, 21*u/4, w-x))
		}
	} else {
		l.LayoutWidget(&p.timeLabel, rect(x, 5*u/2, w-x))
		l.LayoutWidget(&p.clock, rect(x, 15*u/4, w-x))
		l.LayoutWidget(&p.zoneLabel, rect(x, 11*u/2, w-x))
		l.LayoutWidget(&p.zone, rect(x, 27*u/4, w-x))
		l.LayoutWidget(&p.notice, rect(x, 33*u/4, w-x))
		if p.repeated {
			l.LayoutWidget(&p.occurrence, rect(x, 19*u/2, w-x))
		}
	}
	y := body.Dy() - size
	set, cancel := wide(c, 3*u, &p.set.button), wide(c, 7*u/2, &p.cancel.button)
	p.clear.place(l, rect(0, y, wide(c, 3*u, &p.clear.button)))
	p.cancel.place(l, rect(w-set-u/2-cancel, y, cancel))
	p.set.place(l, rect(w-set, y, set))
}

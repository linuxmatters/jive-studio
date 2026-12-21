package desktop

import (
	"fmt"
	"image"

	"github.com/guigui-gui/guigui"
	bw "github.com/guigui-gui/guigui/basicwidget"
	"github.com/linuxmatters/jive-studio/internal/profile"
	"github.com/linuxmatters/jive-studio/internal/render"
)

const (
	showEpisode = iota
	showWebsite
	showVideo
)

type episodeField struct {
	name  bw.Text
	input bw.TextInput
}

type showPanel struct {
	guigui.DefaultWidget
	root                                       *studio
	tab                                        int
	tabs                                       bw.SegmentedControl[int]
	website                                    websitePanel
	video                                      videoPanel
	models, pick, release                      tool
	profiles                                   *profilePanel
	profileName, publish, advice, count, ids   bw.Text
	profileTip                                 bw.TooltipArea
	show, number, recorded, title, summary     episodeField
	hosts, guests, sponsors, youtube, peertube episodeField
	picker                                     releasePicker
}

func (p *showPanel) focusedInput(c *guigui.Context) *bw.TextInput {
	for _, input := range []*bw.TextInput{
		&p.show.input, &p.number.input, &p.recorded.input, &p.title.input, &p.summary.input,
		&p.hosts.input, &p.guests.input, &p.sponsors.input, &p.youtube.input, &p.peertube.input, &p.website.editor,
	} {
		if c.IsFocusedOrHasFocusedDescendant(input) {
			return input
		}
	}
	return nil
}

func (p *showPanel) selectProfile(settings profile.Settings) {
	draft := &p.root.exportPanel
	pub := &draft.details
	if settings.Ref != pub.Profile {
		previous, _ := profile.Resolve(pub.Profile)
		if pub.Hosts == previous.Hosts {
			pub.Hosts = settings.Hosts
		}
		pub.Profile, pub.Show = settings.Ref, settings.Name
		draft.change()
	}
	draft.preview.cover, draft.preview.thumbnail = nil, nil
}

func (p *showPanel) Build(c *guigui.Context, a *guigui.ChildAdder) error {
	a.AddWidget(&p.tabs)
	p.tabs.SetItems([]bw.SegmentedControlItem[int]{
		{Text: "Episode", Value: showEpisode},
		{Text: "Website", Value: showWebsite},
		{Text: "Video", Value: showVideo},
	})
	p.tabs.SelectItemByValue(p.tab)
	p.tabs.OnItemSelected(func(_ *guigui.Context, index int) {
		if p.tab == showVideo {
			p.video.stop()
		}
		p.tab = index
	})

	draft := &p.root.exportPanel
	pub := &draft.details
	a.AddWidget(&p.profileName)
	a.AddWidget(&p.profileTip)
	name, colour := "No profile", subtle
	if settings, err := profile.Resolve(pub.Profile); err != nil {
		name, colour = err.Error(), amber
	} else if settings.ID != "" {
		name, colour = settings.Name, voices[0]
	} else if p.root.session.Publication == nil && render.Details(p.root.session).Number != "" {
		name = "Suggested: Linux Matters"
	}
	label(&p.profileName, name, colour, 1, false)
	p.profileName.SetEllipsisString("…")
	p.profileName.SetHorizontalAlign(bw.HorizontalAlignEnd)
	p.profileTip.SetText(name)
	p.pick.add(c, a, "", "Show profiles…", "Choose the profile for this episode", true, func() { p.profiles.open(p) })
	p.models.add(c, a, "", "Models…", "Manage transcription models on this computer", true, p.root.showModels)

	switch p.tab {
	case showWebsite:
		p.website.root = p.root
		a.AddWidget(&p.website)
		return nil
	case showVideo:
		p.video.root = p.root
		a.AddWidget(&p.video)
		return nil
	}
	field := func(f *episodeField, name, hint string, value *string) {
		a.AddWidget(&f.name)
		a.AddWidget(&f.input)
		label(&f.name, name, ink, 1, true)
		f.input.SetValue(*value)
		f.input.SetPlaceholder(hint)
		f.input.SetVerticalAlign(bw.VerticalAlignMiddle)
		f.input.OnValueChanged(func(_ *guigui.Context, text string, _ bool) {
			if text != *value {
				*value = text
				draft.change()
			}
		})
	}
	field(&p.show, "Show", "Show name", &pub.Show)
	field(&p.number, "Episode", "", &pub.Number)
	field(&p.recorded, "Recording date", "YYYY-MM-DD", &pub.Date)
	a.AddWidget(&p.publish)
	label(&p.publish, "Publication", ink, 1, true)
	when := "Choose date, time and zone…"
	if pub.PublishedAt() != "" {
		when = pub.PublishDate + "   " + pub.PublishTime + "   UTC" + pub.PublishOffset
	}
	p.release.add(c, a, "", when, "Set the date and time for the website", true, func() { p.picker.open(draft) })
	if p.picker.popup.IsOpen() {
		a.AddWidget(&p.picker.popup)
		p.picker.popup.SetContent(&p.picker)
		p.picker.popup.SetBackgroundDark(true)
		p.picker.popup.SetTintColor(chrome)
	}

	field(&p.title, "Title", "Episode title without the number", &pub.Title)
	field(&p.summary, "Summary", "Plain text for the feed and video", &pub.Summary)
	p.summary.input.SetMultiline(true)
	p.summary.input.SetVerticalAlign(bw.VerticalAlignTop)
	p.summary.input.SetWrapMode(bw.WrapModeNormal)
	a.AddWidget(&p.advice)
	a.AddWidget(&p.count)
	n, advice := pub.SummaryAdvice()
	label(&p.advice, advice, amber, 1, false)
	colour = subtle
	if n > 240 {
		colour = amber
	}
	label(&p.count, fmt.Sprintf("%d / 240", n), colour, 1, false)
	p.count.SetHorizontalAlign(bw.HorizontalAlignEnd)

	field(&p.hosts, "Host IDs", "Separate website IDs with commas", &pub.Hosts)
	field(&p.guests, "Guest IDs", "Optional", &pub.Guests)
	field(&p.sponsors, "Sponsor IDs", "Optional", &pub.Sponsors)
	field(&p.youtube, "YouTube ID", "Optional", &pub.YouTubeID)
	field(&p.peertube, "PeerTube short ID", "Optional", &pub.PeerTubeID)
	a.AddWidget(&p.ids)
	label(&p.ids, "Add IDs after upload, not full links.", subtle, 1, false)
	return nil
}

func (p *showPanel) Layout(c *guigui.Context, b *guigui.WidgetBounds, l *guigui.ChildLayouter) {
	u := bw.UnitSize(c)
	w := min(36*u, b.Bounds().Dx()-2*u)
	top := min(3*u/2, (b.Bounds().Dy()-16*u)/2)
	origin := b.Bounds().Min.Add(image.Pt((b.Bounds().Dx()-w)/2, top))
	rect := func(x, y, width, height int) image.Rectangle {
		return image.Rect(x, y, x+width, y+height).Add(origin)
	}
	size, gap := bw.LineHeight(c)+2*bw.RoundedCornerRadius(c), u/2
	l.LayoutWidget(&p.tabs, rect(0, 0, 10*u, size))
	name := rect(10*u+gap, 0, w-21*u, size)
	l.LayoutWidget(&p.profileName, name)
	l.LayoutWidget(&p.profileTip, name)
	p.pick.place(l, rect(w-10*u, 0, 11*u/2, size))
	p.models.place(l, rect(w-4*u, 0, 4*u, size))

	h := b.Bounds().Dy() - top - 5*u/2
	body := rect(0, 2*u, w, h)
	switch p.tab {
	case showWebsite:
		l.LayoutWidget(&p.website, body)
		return
	case showVideo:
		l.LayoutWidget(&p.video, body)
		return
	}
	step := min(13*u/4, (h-3*u/2)/5)
	y := 2 * u
	field := func(f *episodeField, x, width, height int) {
		l.LayoutWidget(&f.name, rect(x, y, width, u))
		l.LayoutWidget(&f.input, rect(x, y+u, width, height))
	}
	field(&p.show, 0, w-21*u, size)
	field(&p.number, w-21*u+gap, 7*u/2, size)
	field(&p.recorded, w-33*u/2, 11*u/2, size)
	l.LayoutWidget(&p.publish, rect(w-10*u, y, 10*u, u))
	p.release.place(l, rect(w-10*u, y+u, 10*u, size))
	y += step
	field(&p.title, 0, w, size)
	y += step
	l.LayoutWidget(&p.advice, rect(7*u/2, y, w-8*u, u))
	l.LayoutWidget(&p.count, rect(w-4*u, y, 4*u, u))
	field(&p.summary, 0, w, size+3*u/2)
	y += step + 3*u/2
	col := (w - 2*gap) / 3
	field(&p.hosts, 0, col, size)
	field(&p.guests, col+gap, col, size)
	field(&p.sponsors, 2*(col+gap), w-2*(col+gap), size)
	y += step
	field(&p.youtube, 0, col, size)
	field(&p.peertube, col+gap, col, size)
	l.LayoutWidget(&p.ids, rect(2*(col+gap), y+u, w-2*(col+gap), size))
	if p.picker.popup.IsOpen() {
		popupSize := image.Pt(20*u, 15*u)
		at := b.Bounds().Min.Add(b.Bounds().Size().Sub(popupSize).Div(2))
		l.LayoutWidget(&p.picker.popup, image.Rectangle{Min: at, Max: at.Add(popupSize)})
	}
}

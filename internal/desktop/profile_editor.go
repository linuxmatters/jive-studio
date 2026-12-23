package desktop

import (
	"context"
	"image"
	"maps"
	"strings"

	"github.com/guigui-gui/guigui"
	bw "github.com/guigui-gui/guigui/basicwidget"
	"github.com/linuxmatters/jive-studio/internal/profile"
)

const (
	profileDetails = iota
	profileArtwork
	profileClips
	profileWebsite
	profileVideo
)

type profileEditor struct {
	settings                         profile.Settings
	page                             int
	tabs                             bw.SegmentedControl[int]
	cancel, save                     tool
	name, prefix, artist, album      profileField
	comment, hosts                   profileField
	website, videoTitle, description profileField
	artwork                          profileArt
	clips                            profileClipEditor
}

type profileField struct {
	caption bw.Text
	input   bw.TextInput
}

func (f *profileField) add(a *guigui.ChildAdder, caption, placeholder string, value *string, multiline bool) {
	a.AddWidget(&f.caption)
	a.AddWidget(&f.input)
	label(&f.caption, caption, theme.ink, 1, true)
	f.input.SetMultiline(multiline)
	if multiline {
		f.input.SetWrapMode(bw.WrapModeAnywhere)
	} else {
		f.input.SetVerticalAlign(bw.VerticalAlignMiddle)
	}
	f.input.SetPlaceholder(placeholder)
	f.input.SetValue(*value)
	f.input.OnValueChanged(func(_ *guigui.Context, text string, _ bool) { *value = text })
}

// Copy the map, then replace whole tracks and cue pointers. The open
// episode can share the resolved profile and all its assets.
func (p *profilePanel) begin(ref profile.Ref) {
	s, err := profile.Resolve(ref)
	if err != nil {
		p.message = err.Error()
		return
	}
	d := &profileEditor{settings: s}
	d.settings.Music = make(map[string]profile.Track, len(s.Music))
	maps.Copy(d.settings.Music, s.Music)
	d.clips.settings, d.clips.message = &d.settings, &p.message
	d.clips.chooser = p.chooser
	p.draft, p.message, p.success, p.focus = d, "", "", true
}

func (d *profileEditor) store(p *profilePanel) {
	d.clips.pause()
	s := &d.settings
	if strings.TrimSpace(s.Name) == "" {
		d.page, p.focus, p.message = profileDetails, true, "Enter a show name."
		return
	}
	_, textOK := profileColour(s.TextColour)
	_, barsOK := profileColour(s.BarColour)
	if !textOK || !barsOK {
		d.page, p.message = profileArtwork, "Use #RRGGBB for each colour or leave it blank for white."
		return
	}
	saved, err := profile.Save(context.Background(), *s)
	if err != nil {
		p.message = err.Error()
		return
	}
	p.draft, p.message, p.success = nil, "", "Profile saved. Existing episodes keep their settings."
	p.reload(saved.Ref)
}

func (d *profileEditor) build(p *profilePanel, c *guigui.Context, a *guigui.ChildAdder) {
	s := &d.settings
	title := "New podcast profile"
	if s.Name != "" {
		title = "Podcast profile   ·   " + s.Name
	}
	label(&p.title, title, theme.ink, 1.35, true)
	d.cancel.add(c, a, "", "Cancel", "Discard profile changes", true, p.back)
	d.save.add(c, a, "", "Save profile", "Save without changing the episode", true, func() { d.store(p) })
	d.save.tint(c, theme.accent.fill)
	a.AddWidget(&d.tabs)
	d.tabs.SetItems([]bw.SegmentedControlItem[int]{
		{Text: "Details", Value: profileDetails},
		{Text: "Artwork", Value: profileArtwork},
		{Text: "Clips", Value: profileClips},
		{Text: "Show Notes", Value: profileWebsite},
		{Text: "Video Description", Value: profileVideo},
	})
	d.tabs.SelectItemByValue(d.page)
	d.tabs.OnItemSelected(func(_ *guigui.Context, i int) {
		tab, _ := d.tabs.ItemByIndex(i)
		d.clips.pause()
		d.page, p.message = tab.Value, ""
	})
	var hint string
	switch d.page {
	case profileDetails:
		d.name.add(a, "Show name", "Required", &s.Name, false)
		d.prefix.add(a, "Filename prefix", "Before the episode number", &s.Prefix, false)
		d.artist.add(a, "Artist", "Artist tag", &s.Artist, false)
		d.album.add(a, "Album", "Album tag", &s.Album, false)
		d.comment.add(a, "Comment", "Comment tag", &s.Comment, false)
		d.hosts.add(a, "Hosts", "For <hosts> in Show Notes, separated by commas", &s.Hosts, false)
		hint = "Only the show name is required. Saving a profile does not change an episode."
	case profileArtwork:
		d.artwork.build(p, c, a, s)
		hint = "PNG up to 4096 × 4096 or TrueType fonts. Maximum 16 MiB per file."
	case profileClips:
		a.AddWidget(&d.clips)
	case profileWebsite:
		d.website.add(a, "Show Notes template", "Write Markdown and insert the fields below.", &s.Website, true)
		monospace(&d.website.input, p.root.page.size)
		hint = "<nn>   <title>   <summary>   <show>   <date>   <hosts>   <guests>   <sponsors>\n<youtube>   <peertube>   <duration>   <bytes>"
	case profileVideo:
		d.videoTitle.add(a, "Video title", "<nn>: <title>", &s.VideoTitle, false)
		d.description.add(a, "Video description", "<episode_summary>\n\n<timestamps>", &s.VideoDescription, true)
		monospace(&d.videoTitle.input, p.root.page.size)
		monospace(&d.description.input, p.root.page.size)
		hint = "Use <nn>, <title> and <episode_summary>. Add <timestamps> to the description."
	}
	label(&p.status, hint, theme.subtle, 1, false)
}

func (d *profileEditor) layout(p *profilePanel, body image.Rectangle, u int, l *guigui.ChildLayouter) {
	w, h := body.Dx(), body.Dy()
	rect := func(x, y, width, height int) image.Rectangle {
		return image.Rect(x, y, x+width, y+height).Add(body.Min)
	}
	size := 5 * u / 4
	l.LayoutWidget(&p.title, rect(0, 0, w-10*u, size))
	d.cancel.place(l, rect(w-19*u/2, 0, 4*u, size))
	d.save.place(l, rect(w-5*u, 0, 5*u, size))
	l.LayoutWidget(&d.tabs, rect(0, 2*u, w, size))
	l.LayoutWidget(&p.status, rect(0, h-3*u/2, w, 3*u/2))
	field := func(f *profileField, x, y, width, height int) {
		l.LayoutWidget(&f.caption, rect(x, y, width, u))
		l.LayoutWidget(&f.input, rect(x, y+u, width, height))
	}
	cell := (w - u) / 2
	switch d.page {
	case profileDetails:
		for i, f := range []*profileField{&d.name, &d.prefix, &d.artist, &d.album, &d.comment, &d.hosts} {
			field(f, i%2*(cell+u), 4*u+i/2*7*u/2, cell, size)
		}
	case profileArtwork:
		d.artwork.layout(rect(0, 4*u, w, h-11*u/2), u, l)
	case profileClips:
		if p.message != "" {
			h -= 3 * u / 2
		}
		l.LayoutWidget(&d.clips, rect(0, 4*u, w, h-4*u))
	case profileWebsite:
		field(&d.website, 0, 4*u, w, h-7*u)
	case profileVideo:
		field(&d.videoTitle, 0, 4*u, w, size)
		field(&d.description, 0, 7*u, w, h-10*u)
	}
}

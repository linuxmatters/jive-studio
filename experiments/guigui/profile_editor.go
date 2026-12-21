package desktop

import (
	"context"
	"fmt"
	"image"
	"math"
	"path/filepath"
	"strconv"
	"strings"

	"github.com/guigui-gui/guigui"
	bw "github.com/guigui-gui/guigui/basicwidget"
	"github.com/linuxmatters/jive-studio/internal/profile"
)

const (
	profileDetails = iota
	profileArtwork
	profileMusic
	profileWebsite
	profileVideo
)

type profileEditor struct {
	settings                                                profile.Settings
	page                                                    int
	tabs                                                    bw.SegmentedControl[int]
	cancel, save                                            tool
	name, prefix, hosts, artist, album, comment             profileField
	textColour, barColour, website, videoTitle, description profileField
	artwork                                                 [5]profileAsset
	music                                                   [len(profile.Roles)]profileAsset
	entry                                                   bw.Text
}

type profileField struct {
	caption bw.Text
	input   bw.TextInput
}

func (f *profileField) add(a *guigui.ChildAdder, caption, placeholder string, value *string, multiline bool) {
	a.AddWidget(&f.caption)
	a.AddWidget(&f.input)
	label(&f.caption, caption, ink, 1, true)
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

type profileAsset struct {
	caption, summary bw.Text
	choose, clear    tool
	file, role       string
	audio            []byte
	frames, rate     int
	cue              bw.TextInput
}

// Work on a private draft, including separate cue buffers and a new music
// map. Resolving a profile can return assets shared by the open episode.
func (p *profilePanel) begin(ref profile.Ref) {
	s, err := profile.Resolve(ref)
	if err != nil {
		p.message = err.Error()
		return
	}
	d := &profileEditor{settings: s}
	d.settings.Music = make(map[string]profile.Track)
	for i, role := range profile.Roles {
		d.music[i].role = role
		if track, ok := s.Music[role]; ok {
			if err := d.music[i].setTrack(track); err != nil {
				p.message = err.Error()
				return
			}
		}
	}
	p.draft, p.message, p.success, p.focus = d, "", "", true
}

func (r *profileAsset) setTrack(track profile.Track) error {
	samples, rate, err := track.Decode(context.Background())
	if err != nil {
		return err
	}
	r.audio, r.frames, r.rate = track.Audio, len(samples[0]), rate
	text := ""
	if track.Cue != nil {
		text = strconv.FormatFloat(float64(*track.Cue)/float64(rate), 'f', -1, 64)
	}
	r.cue.ForceSetValue(text)
	return nil
}

func (d *profileEditor) store(p *profilePanel) {
	s := &d.settings
	if strings.TrimSpace(s.Name) == "" {
		d.page, p.focus, p.message = profileDetails, true, "Enter a show name."
		return
	}
	for i, role := range profile.Roles {
		r := &d.music[i]
		if r.audio == nil {
			delete(s.Music, role)
			continue
		}
		track := profile.Track{Audio: r.audio}
		if text := strings.TrimSpace(r.cue.Value()); text != "" && role != "outro" {
			seconds, err := strconv.ParseFloat(text, 64)
			if err != nil || !(seconds >= 0 && seconds <= float64(r.frames)/float64(r.rate)) {
				p.message = fmt.Sprintf("%s: enter a time from 0 to %g seconds or leave it blank.", role, float64(r.frames)/float64(r.rate))
				d.page = profileMusic
				return
			}
			frame := int(math.Round(seconds * float64(r.rate)))
			track.Cue = &frame
		}
		s.Music[role] = track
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
	title := "New show profile"
	if s.ID != "" {
		title = "Edit profile   ·   " + s.Name
	}
	label(&p.title, title, ink, 1.35, true)
	d.cancel.add(c, a, "", "Cancel", "Discard profile changes", true, p.back)
	d.save.add(c, a, "", "Save profile", "Save without changing the episode", true, func() { d.store(p) })
	d.save.button.SetTintColor(voices[0])
	a.AddWidget(&d.tabs)
	d.tabs.SetItems([]bw.SegmentedControlItem[int]{
		{Text: "Details", Value: profileDetails},
		{Text: "Artwork", Value: profileArtwork},
		{Text: "Music", Value: profileMusic},
		{Text: "Website", Value: profileWebsite},
		{Text: "Video text", Value: profileVideo},
	})
	d.tabs.SelectItemByValue(d.page)
	d.tabs.OnItemSelected(func(_ *guigui.Context, i int) {
		tab, _ := d.tabs.ItemByIndex(i)
		d.page = tab.Value
	})
	var hint string
	switch d.page {
	case profileDetails:
		d.name.add(a, "Show name", "Required", &s.Name, false)
		d.prefix.add(a, "Filename prefix", "Before the episode number", &s.Prefix, false)
		d.hosts.add(a, "Host IDs", "Separate website IDs with commas", &s.Hosts, false)
		d.artist.add(a, "Artist", "Artist tag", &s.Artist, false)
		d.album.add(a, "Album", "Album tag", &s.Album, false)
		d.comment.add(a, "Comment", "Comment tag", &s.Comment, false)
		hint = "Only the show name is required. Saving a profile does not change an episode."
	case profileArtwork:
		for i, f := range []struct {
			name string
			data *[]byte
		}{
			{"Cover art", &s.Cover},
			{"Video background", &s.Background},
			{"Thumbnail", &s.Thumbnail},
			{"Regular font", &s.Regular},
			{"Bold font", &s.Bold},
		} {
			d.artwork[i].add(p, c, a, f.name, f.data)
		}
		d.textColour.add(a, "Text colour", "#RRGGBB", &s.TextColour, false)
		d.barColour.add(a, "Bar colour", "#RRGGBB", &s.BarColour, false)
		hint = "Use PNG images up to 4096 × 4096 and TrueType fonts. Maximum 16 MiB per file."
	case profileMusic:
		a.AddWidget(&d.entry)
		label(&d.entry, "Voice entry (seconds)", subtle, 1, false)
		for i, name := range []string{"Intro", "Bumper 1", "Bumper 2", "Outro"} {
			r := &d.music[i]
			r.add(p, c, a, name, &r.audio)
			if r.role != "outro" {
				a.AddWidget(&r.cue)
				r.cue.SetVerticalAlign(bw.VerticalAlignMiddle)
				r.cue.SetPlaceholder("Set in Order")
				c.SetEnabled(&r.cue, r.audio != nil)
			}
		}
		hint = "Use FLAC or WAV up to 16 MiB. Leave the voice entry blank to set it in Order."
	case profileWebsite:
		d.website.add(a, "Website template", "Write Markdown and insert the fields below.", &s.Website, true)
		hint = "<nn>   <title>   <summary>   <show>   <date>   <hosts>   <guests>   <sponsors>\n<youtube>   <peertube>   <duration>   <bytes>"
	case profileVideo:
		d.videoTitle.add(a, "Video title", "<nn>: <title>", &s.VideoTitle, false)
		d.description.add(a, "Video description", "<episode_summary>\n\n<timestamps>", &s.VideoDescription, true)
		hint = "Use <nn>, <title> and <episode_summary>. Add <timestamps> to the description."
	}
	label(&p.status, hint, subtle, 1, false)
}

func (r *profileAsset) add(p *profilePanel, c *guigui.Context, a *guigui.ChildAdder, name string, data *[]byte) {
	a.AddWidget(&r.caption)
	a.AddWidget(&r.summary)
	label(&r.caption, name, ink, 1, true)
	text, colour := "Not set", subtle
	if *data != nil {
		text, colour = r.file, voices[0]
		if text == "" {
			text = "Included   ·   " + passSize(int64(len(*data)))
		}
		if r.rate > 0 {
			text = fmt.Sprintf("%.3f s   ·   %d Hz", float64(r.frames)/float64(r.rate), r.rate)
		}
	}
	label(&r.summary, text, colour, 1, false)
	r.summary.SetEllipsisString("…")
	r.choose.add(c, a, "", "Choose…", "Choose a file for "+name, true, func() {
		path, err := chooseFile("Choose "+name, "")
		if err != nil {
			p.message = err.Error()
			return
		}
		if path == "" {
			return
		}
		bytes, err := profile.ReadAsset(path)
		if err == nil && r.role != "" {
			err = r.setTrack(profile.Track{Audio: bytes})
		}
		if err != nil {
			p.message = name + ": " + err.Error()
			return
		}
		*data, r.file, p.message = bytes, filepath.Base(path), ""
	})
	r.clear.add(c, a, "", "Remove", "Remove "+name+" from this draft", *data != nil, func() {
		*data, r.file, p.message = nil, "", ""
		r.cue.ForceSetValue("")
	})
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
	l.LayoutWidget(&p.status, rect(0, h-7*u/4, w, 7*u/4))
	field := func(f *profileField, x, y, width, height int) {
		l.LayoutWidget(&f.caption, rect(x, y, width, u))
		l.LayoutWidget(&f.input, rect(x, y+u, width, height))
	}
	cell := (w - u) / 2
	switch d.page {
	case profileDetails:
		for i, f := range []*profileField{&d.name, &d.prefix, &d.hosts, &d.artist, &d.album, &d.comment} {
			field(f, i%2*(cell+u), 4*u+i/2*7*u/2, cell, size)
		}
	case profileArtwork:
		for i := range d.artwork {
			d.artwork[i].place(l, rect(0, 4*u+i*3*u/2, w, size), u)
		}
		field(&d.textColour, 0, 23*u/2, cell, size)
		field(&d.barColour, cell+u, 23*u/2, cell, size)
	case profileMusic:
		l.LayoutWidget(&d.entry, rect(w-29*u/2, 4*u, 6*u, u))
		for i := range d.music {
			d.music[i].place(l, rect(0, 5*u+i*9*u/4, w, size), u)
		}
	case profileWebsite:
		field(&d.website, 0, 4*u, w, h-7*u)
	case profileVideo:
		field(&d.videoTitle, 0, 4*u, w, size)
		field(&d.description, 0, 7*u, w, h-10*u)
	}
}

func (r *profileAsset) place(l *guigui.ChildLayouter, row image.Rectangle, u int) {
	cell := func(x, width int) image.Rectangle { return image.Rect(x, 0, x+width, row.Dy()).Add(row.Min) }
	x := row.Dx() - 8*u
	r.choose.place(l, cell(x, 4*u))
	r.clear.place(l, cell(x+9*u/2, 7*u/2))
	title := 6 * u
	if r.role != "" {
		title = 7 * u / 2
		if r.role != "outro" {
			x -= 13 * u / 2
			l.LayoutWidget(&r.cue, cell(x, 6*u))
		}
	}
	l.LayoutWidget(&r.caption, cell(0, title))
	l.LayoutWidget(&r.summary, cell(title, x-title-u/2))
}

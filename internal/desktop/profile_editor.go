package desktop

import (
	"context"
	"image"
	"math"
	"slices"
	"strings"

	"github.com/guigui-gui/guigui"
	bw "github.com/guigui-gui/guigui/basicwidget"
	"github.com/guigui-gui/guigui/basicwidget/basicwidgetdraw"
	"github.com/hajimehoshi/ebiten/v2"
	"github.com/hajimehoshi/ebiten/v2/text/v2"
	"github.com/linuxmatters/jive-studio/internal/locale"
	"github.com/linuxmatters/jive-studio/internal/profile"
	"github.com/nicksnyder/go-i18n/v2/i18n"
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
	tabs                             [5]control
	cancel, save                     control
	name, prefix, artist, album      profileField
	comment, hosts                   profileField
	languageCaption                  bw.Text
	language                         control
	menu                             bw.PopupMenu[int]
	menuRows                         menuRows
	menuOpen                         bool
	website, videoTitle, description profileField
	artwork                          profileArt
	clips                            clipEditor
}

type profileField struct {
	caption bw.Text
	input   bw.TextInput
}

func (f *profileField) add(ring *focusRing, a *guigui.ChildAdder, caption, placeholder string, value *string, multiline bool) {
	a.AddWidget(&f.caption)
	ring.field(a, &f.input)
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

func (p *profilePanel) begin(id string) {
	var s profile.Settings
	var err error
	if id != "" {
		s, err = profile.Load(context.Background(), id)
	}
	if err != nil {
		p.message = err.Error()
		return
	}
	if s.Music == nil {
		s.Music = make(map[string]profile.Track)
	}
	d := &profileEditor{settings: s}
	d.clips.settings, d.clips.message = &d.settings, &p.message
	d.clips.chooser = p.chooser
	d.clips.find(p.app.ctx)
	p.draft, p.message, p.success, p.focus, p.ring = d, "", "", true, focusRing{}
}

func (d *profileEditor) store(p *profilePanel) {
	d.clips.stop()
	if !d.clips.commit() {
		d.page = profileClips
		return
	}
	s := &d.settings
	if strings.TrimSpace(s.Name) == "" {
		d.page, p.focus, p.message = profileDetails, true, locale.Say(i18n.Message{ID: "enter-a-show-name", Other: "Enter a show name."})
		return
	}
	_, textOK := profileColour(s.TextColour)
	_, barsOK := profileColour(s.BarColour)
	if !textOK || !barsOK {
		d.page, p.message = profileArtwork, locale.Say(i18n.Message{
			ID:    "use-rrggbb-for-each-colour-or-leave-it",
			Other: "Use #RRGGBB for each colour, or leave it blank for white.",
		})
		return
	}
	saved, err := profile.Save(context.Background(), *s)
	if err != nil {
		p.message = err.Error()
		return
	}
	p.draft, p.message, p.success = nil, "", locale.Say(i18n.Message{
		ID:    "profile-saved-existing-episodes-keep-their-settings",
		Other: "Profile saved. Existing episodes keep their settings.",
	})
	p.reload(saved.ID)
}

func (d *profileEditor) tick(c *guigui.Context, p *profilePanel) {
	d.clips.tick(c)
	if _, wheel := ebiten.Wheel(); wheel != 0 && d.page == profileClips {
		d.clips.first -= int(math.Copysign(1, wheel)) // Build keeps it in range.
		guigui.RequestRebuild()
	}
	d.artwork.tick(p, d.page == profileArtwork)
}

// The pages of the editor, and a short help text beside the title.
var profilePages = [5]struct {
	glyph       string
	name, about i18n.Message
}{
	profileDetails: {"document", i18n.Message{
		ID:          "profile-details",
		Description: "The first page of a podcast profile.",
		Other:       "Details",
	}, i18n.Message{
		ID:    "only-the-show-name-is-required",
		Other: "Only the show name is required.",
	}},
	profileArtwork: {"picture", i18n.Message{
		ID:          "profile-artwork",
		Description: "The page of a podcast profile with its pictures and fonts.",
		Other:       "Artwork",
	}, i18n.Message{
		ID:    "drop-a-png-on-a-picture-to-replace",
		Other: "Drop a PNG on a picture to replace it.",
	}},
	profileClips: {"audio", clipsText, i18n.Message{
		ID:    "drag-a-blue-handle-to-where-the-voice",
		Other: "Drag a blue handle to where the voice starts.",
	}},
	profileWebsite: {"edit", showNotesText, i18n.Message{
		ID:    "write-markdown-studio-fills-in-the-fields-below",
		Other: "Write Markdown. Studio fills in the fields below.",
	}},
	profileVideo: {"video", videoDescriptionText, i18n.Message{
		ID:    "studio-fills-in-the-fields-below",
		Other: "Studio fills in the fields below.",
	}},
}

func (d *profileEditor) build(p *profilePanel, a *guigui.ChildAdder) {
	s, ring := &d.settings, &p.ring
	for i := range d.tabs {
		tab, chosen := &d.tabs[i], i == d.page
		tab.act = func() {
			d.clips.stop()
			if d.clips.commit() {
				d.page, p.message = i, ""
			}
		}
		tab.paint = func(c liveCanvas, r image.Rectangle, over bool) {
			ink, middle := theme.subtle, (r.Min.Y+r.Max.Y)/2
			if chosen {
				basicwidgetdraw.DrawRoundedRect(c.ctx, c.dst, r, theme.sync.wash, c.u/3)
			}
			if chosen || over {
				ink = theme.ink
			}
			c.glyph(profilePages[i].glyph, image.Pt(r.Min.X+c.u, middle), 4*c.u/5, ink)
			c.put(locale.Say(profilePages[i].name), r.Min.X+2*c.u, middle, 1.05, ink, chosen, text.AlignStart)
		}
		ring.add(a, tab)
	}
	switch d.page {
	case profileDetails:
		d.name.add(ring, a, locale.Say(i18n.Message{ID: "show-name", Other: "Show name"}), locale.Say(i18n.Message{
			ID:          "required",
			Description: "The producer must fill in this field.",
			Other:       "Required",
		}), &s.Name, false)
		d.prefix.add(ring, a, locale.Say(i18n.Message{ID: "filename-prefix", Other: "Filename prefix"}), locale.Say(i18n.Message{ID: "before-the-episode-number", Other: "Before the episode number"}), &s.Prefix, false)
		d.artist.add(ring, a, locale.Say(artistText), locale.Say(i18n.Message{ID: "artist-tag", Other: "Artist tag"}), &s.Artist, false)
		d.album.add(ring, a, locale.Say(albumText), locale.Say(i18n.Message{ID: "album-tag", Other: "Album tag"}), &s.Album, false)
		d.comment.add(ring, a, locale.Say(commentText), locale.Say(i18n.Message{ID: "comment-tag", Other: "Comment tag"}), &s.Comment, false)
		d.buildLanguage(ring, a)
		d.hosts.add(ring, a, locale.Say(i18n.Message{
			ID:          "hosts",
			Description: "The people who present the podcast.",
			Other:       "Hosts",
		}), locale.Say(i18n.Message{
			ID:          "hosts-tip",
			Description: "Do not translate <hosts>.",
			Other:       "For <hosts> in Show Notes, separated by commas",
		}), &s.Hosts, false)
	case profileArtwork:
		d.artwork.build(p, a, s)
	case profileClips:
		d.clips.build(ring, a)
	case profileWebsite:
		d.website.add(ring, a, locale.Say(showNotesTemplateText), "# <title>", &s.Website, true)
		monospace(&d.website.input, p.root.page.size)
	case profileVideo:
		d.videoTitle.add(ring, a, locale.Say(videoTitleText), "<nn>: <title>", &s.VideoTitle, false)
		d.description.add(ring, a, locale.Say(i18n.Message{
			ID:          "template-video-description",
			Description: "The template for the description of the video.",
			Other:       "Video description",
		}), "<episode_summary>\n\n<timestamps>", &s.VideoDescription, true)
		monospace(&d.videoTitle.input, p.root.page.size)
		monospace(&d.description.input, p.root.page.size)
	}
	d.cancel.text, d.cancel.act = locale.Say(cancelText), func() {
		d.clips.stopTyping()
		p.back()
	}
	d.save.text, d.save.look, d.save.act = locale.Say(i18n.Message{ID: "save-profile", Other: "Save profile"}), primary, func() { d.store(p) }
	ring.add(a, &d.cancel)
	ring.add(a, &d.save)
}

// buildLanguage adds the language that New project selects with this profile.
func (d *profileEditor) buildLanguage(ring *focusRing, a *guigui.ChildAdder) {
	s := &d.settings
	a.AddWidget(&d.languageCaption)
	label(&d.languageCaption, locale.Say(i18n.Message{
		ID:          "spoken-language",
		Description: "The language that the presenters of the podcast speak.",
		Other:       "Spoken language",
	}), theme.ink, 1, true)
	none := locale.Say(i18n.Message{
		ID:          "same-as-the-last-project",
		Description: "The first choice in the list of spoken languages. New projects start with the language of the project before.",
		Other:       "Same as the last project",
	})
	d.language.state = s.Language
	d.language.act = func() { d.menu.SetOpen(true) }
	d.language.paint = func(c liveCanvas, r image.Rectangle, over bool) {
		u, middle, fill := c.u, (r.Min.Y+r.Max.Y)/2, theme.chrome
		if over {
			fill = theme.raised
		}
		c.box(r, fill, theme.line, 1)
		if s.Language == "" {
			c.put(c.fit(none, 1, false, r.Dx()-2*u), r.Min.X+u/2, middle, 1, theme.subtle, false, text.AlignStart)
		} else {
			if slices.Contains(offered(), s.Language) {
				c.flag(s.Language, r.Min.X+u/2, middle)
			}
			c.put(languageName(s.Language), r.Min.X+2*u, middle, 1, theme.ink, false, text.AlignStart)
		}
		c.glyph("down", image.Pt(r.Max.X-3*u/4, middle), 2*u/3, theme.subtle)
	}
	ring.add(a, &d.language)
	a.AddWidget(&d.menu)
	d.menuRows.languages(&d.menu, none, s.Language, func(code string) { s.Language = code })
}

type editorPlan struct {
	side, cover, in image.Rectangle
	foot            int // Above the buttons.
}

func (d *profileEditor) plan(b image.Rectangle, u int) editorPlan {
	v := editorPlan{side: image.Rect(b.Min.X, b.Min.Y, b.Min.X+9*u, b.Max.Y)}
	size := min(6*u, b.Dy()/4)
	v.cover = image.Rect(0, 0, size, size).Add(v.side.Min.Add(image.Pt(u, u)))
	v.in = image.Rect(v.side.Max.X+3*u/2, b.Min.Y+u, b.Max.X-3*u/2, b.Max.Y-u)
	v.foot = v.in.Max.Y - 3*u/2
	return v
}

func (d *profileEditor) layout(c *guigui.Context, p *profilePanel, b image.Rectangle, l *guigui.ChildLayouter) {
	u := bw.UnitSize(c)
	v, ring := d.plan(b, u), &p.ring
	for i := range d.tabs {
		y := v.cover.Max.Y + 9*u/4 + i*7*u/4
		ring.place(l, &d.tabs[i], image.Rect(v.side.Min.X+u/2, y, v.side.Max.X-u/2, y+3*u/2))
	}
	in := v.in
	save := in.Max.X - wide(c, 6*u, &d.save)
	ring.place(l, &d.save, image.Rect(save, v.foot, in.Max.X, in.Max.Y))
	ring.place(l, &d.cancel, image.Rect(save-u/2-wide(c, 7*u/2, &d.cancel), v.foot, save-u/2, in.Max.Y))
	in.Min.Y, in.Max.Y = in.Min.Y+9*u/4, v.foot-u/2
	field := func(f *profileField, x, y, width, height int) {
		l.LayoutWidget(&f.caption, image.Rect(x, y, x+width, y+u))
		l.LayoutWidget(&f.input, image.Rect(x, y+u, x+width, y+u+height))
	}
	width, size := min(in.Dx(), 40*u), 5*u/4
	switch d.page {
	case profileDetails:
		cell := (width - u) / 2
		for i, f := range []*profileField{&d.name, &d.prefix, &d.artist, &d.album, &d.comment} {
			field(f, in.Min.X+i%2*(cell+u), in.Min.Y+i/2*7*u/2, cell, size)
		}
		field(&d.hosts, in.Min.X, in.Min.Y+21*u/2, width, size) // Its tip is long.
		x, y := in.Min.X+cell+u, in.Min.Y+7*u
		l.LayoutWidget(&d.languageCaption, image.Rect(x, y, x+cell, y+u))
		speaks := image.Rect(x, y+u, x+cell, y+u+size)
		ring.place(l, &d.language, speaks)
		l.LayoutWidget(&d.menu, image.Rectangle{Min: image.Pt(speaks.Min.X, speaks.Max.Y), Max: speaks.Max})
	case profileArtwork:
		d.artwork.layout(c, ring, in, l)
	case profileClips:
		d.clips.layout(c, ring, v, l)
	case profileWebsite:
		field(&d.website, in.Min.X, in.Min.Y, width, in.Dy()-3*u)
	case profileVideo:
		field(&d.videoTitle, in.Min.X, in.Min.Y, width, size)
		field(&d.description, in.Min.X, in.Min.Y+11*u/4, width, in.Dy()-23*u/4)
	}
}

func (d *profileEditor) draw(p *profilePanel, c liveCanvas, b image.Rectangle) {
	u, v, page := c.u, d.plan(b, c.u), profilePages[d.page]
	c.fill(v.side, theme.chrome)
	c.fill(image.Rect(v.side.Max.X, b.Min.Y, v.side.Max.X+1, b.Max.Y), theme.line)
	c.cover(d.artwork.pictures[0].image, "cover", v.cover, theme.line, 1)
	name := d.settings.Name
	if name == "" {
		name = locale.Say(newProfileText)
	}
	c.put(c.fit(name, 1.3, true, v.side.Max.X-u/2-v.cover.Min.X), v.cover.Min.X, v.cover.Max.Y+u, 1.3, theme.ink, true, text.AlignStart)
	c.put(locale.Say(page.name), v.in.Min.X, v.in.Min.Y+u/2, 1.7, theme.ink, true, text.AlignStart)
	x, end := v.in.Min.X+c.measure(locale.Say(page.name), 1.7, true)+3*u/2, v.in.Max.X
	if d.page == profileClips {
		end -= wide(c.ctx, 5*u, &d.clips.add) + 3*u
	}
	c.note(locale.Say(page.about), x, v.in.Min.Y+7*u/12, end-x, theme.subtle, text.AlignStart)
	in := v.in
	in.Min.Y, in.Max.Y = in.Min.Y+9*u/4, v.foot-u/2
	fields := ""
	switch d.page {
	case profileArtwork:
		d.artwork.draw(c, in, &d.settings)
	case profileClips:
		d.clips.draw(c, v)
	case profileWebsite:
		fields = "<nn>  <title>  <summary>  <show>  <date>  <hosts>  <guests>  <sponsors>  <youtube>  <peertube>  <duration>  <bytes>"
	case profileVideo:
		fields = "<nn>  <title>  <episode_summary>  <timestamps>"
	}
	for i, line := range c.lines(fields, 1, in.Dx(), 2) {
		c.put(line, in.Min.X, in.Max.Y-5*u/4+i*3*u/4, 1, theme.subtle, false, text.AlignStart)
	}
	c.note(p.message, v.in.Min.X, v.foot+3*u/4, v.in.Dx()-21*u/2, theme.warning.text, text.AlignStart)
}

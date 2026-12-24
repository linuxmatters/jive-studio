package desktop

import (
	"bytes"
	"fmt"
	"image"
	"image/png"
	"slices"
	"strings"

	"github.com/guigui-gui/guigui"
	bw "github.com/guigui-gui/guigui/basicwidget"
	"github.com/hajimehoshi/ebiten/v2"
	"github.com/hajimehoshi/ebiten/v2/inpututil"
	"github.com/linuxmatters/jive-studio/internal/locale"
	"github.com/linuxmatters/jive-studio/internal/profile"
	"github.com/linuxmatters/jive-studio/internal/render"
	"github.com/linuxmatters/jive-studio/internal/review"
	"github.com/nicksnyder/go-i18n/v2/i18n"
)

type coverPanel struct {
	guigui.DefaultWidget
	root     *studio
	chapters []render.Chapter
	canPlay  bool
	scroll   bw.Panel
	page     coverPage
	artwork  *ebiten.Image
	profile  profile.Ref
}

// Show, Cover & tags and Preview share the artwork for one profile revision.
func (p *coverPanel) coverImage(pub review.Publication) (*ebiten.Image, error) {
	if p.artwork != nil && p.profile == pub.Profile.Ref {
		return p.artwork, nil
	}
	data := render.Metadata(pub).Artwork
	if len(data) == 0 {
		return nil, nil
	}
	img, err := png.Decode(bytes.NewReader(data))
	if err != nil {
		return nil, err
	}
	p.profile, p.artwork = pub.Profile.Ref, ebiten.NewImageFromImage(img)
	return p.artwork, nil
}

func (p *coverPanel) Build(_ *guigui.Context, a *guigui.ChildAdder) error {
	a.AddWidget(&p.scroll)
	p.page.panel = p
	p.scroll.SetContent(&p.page)
	p.scroll.SetContentConstraints(bw.PanelContentConstraintsFixedWidth)
	return nil
}

func (p *coverPanel) Layout(_ *guigui.Context, b *guigui.WidgetBounds, l *guigui.ChildLayouter) {
	l.LayoutWidget(&p.scroll, b.Bounds())
}

type coverPage struct {
	guigui.DefaultWidget
	panel                                *coverPanel
	heading, dimensions, chapters, media bw.Text
	thumbnail, thumbnailNote             bw.Text
	thumbnailArt                         bw.Image
	video                                bool
	edit                                 tool
	art                                  bw.Image
	tags, formats                        [6]coverField
	selected                             int
	links                                guigui.WidgetSlice[*chapterLink]
}

type coverField struct {
	name, value bw.Text
	divider     bw.Divider
}

func (v *coverPage) Build(c *guigui.Context, a *guigui.ChildAdder) error {
	p := v.panel
	e := &p.root.exportPanel
	s := e.snapshot()
	pub := *s.Publication
	a.AddWidget(&v.heading)
	a.AddWidget(&v.dimensions)
	scale := 1.4
	if p.root.compact {
		scale = 1.2
	}
	label(&v.heading, locale.Say(coverTagsText), theme.ink, scale, true)
	v.edit.add(c, a, "edit", locale.Say(i18n.Message{ID: "edit-episode", Other: "Edit episode"}), locale.Say(i18n.Message{ID: "edit-episode-details", Other: "Edit episode details"}), true, p.root.openEpisode)
	v.dimensions.SetMultiline(true)
	v.dimensions.SetWrapMode(bw.WrapModeNormal)
	art, err := p.coverImage(pub)
	v.art.SetImage(art)
	switch {
	case err != nil:
		label(&v.dimensions, locale.Say(i18n.Message{ID: "unreadable-cover", Other: "Unreadable cover"}), theme.warning.text, 1, false)
	case art == nil:
		label(&v.dimensions, locale.Say(noCoverText), theme.subtle, 1, false)
	default:
		a.AddWidget(&v.art)
		size := art.Bounds().Size()
		label(&v.dimensions, fmt.Sprintf("PNG · %d × %d", size.X, size.Y), theme.subtle, 0.93, false)
	}
	tags := render.Metadata(pub).Tags()
	for i, name := range []string{locale.Say(titleText), locale.Say(artistText), locale.Say(albumText), locale.Say(i18n.Message{
		ID:          "date",
		Description: "The name of a tag in an audio file.",
		Other:       "Date",
	}), locale.Say(commentText), locale.Say(i18n.Message{
		ID:          "track-number",
		Description: "The name of a tag in an audio file: the number of the episode.",
		Other:       "Track",
	})} {
		f := &v.tags[i]
		a.AddWidget(&f.name)
		a.AddWidget(&f.value)
		a.AddWidget(&f.divider)
		label(&f.name, name, theme.subtle, 1, false)
		value, colour, set := locale.Say(notSetText), theme.subtle, false
		for _, tag := range tags {
			if strings.EqualFold(name, tag.Key) {
				value, colour, set = tag.Value, theme.ink, true
				break
			}
		}
		label(&f.value, value, colour, 1, false)
		if set {
			inProjectForms(&f.value)
		}
		f.value.SetMultiline(true)
		f.value.SetWrapMode(bw.WrapModeNormal)
		f.value.SetSelectable(true)
	}

	v.video = slices.Contains(pub.Outputs, ".mp4")
	if v.video {
		a.AddWidget(&v.thumbnail)
		a.AddWidget(&v.thumbnailNote)
		label(&v.thumbnail, locale.Say(thumbnailText), theme.ink, 1.18, true)
		img, err := e.preview.thumbnailImage(pub)
		v.thumbnailArt.SetImage(img)
		if err != nil {
			label(&v.thumbnailNote, err.Error(), theme.warning.text, 1, false)
		} else {
			a.AddWidget(&v.thumbnailArt)
			size := img.Bounds().Size()
			label(&v.thumbnailNote, fmt.Sprintf("PNG · %d × %d", size.X, size.Y), theme.subtle, 0.93, false)
		}
	}

	a.AddWidget(&v.chapters)
	label(&v.chapters, locale.Say(i18n.Message{ID: "chapters", Other: "Chapters"}), theme.ink, 1.18, true)
	e.copyTimes.add(c, a, "copy", locale.Say(i18n.Message{ID: "copy-timestamps", Other: "Copy timestamps"}), locale.Say(i18n.Message{
		ID:    "copy-video-timestamps-and-check-youtube-chapter-timings",
		Other: "Copy video timestamps and check YouTube chapter timings",
	}),
		p.canPlay && len(p.chapters) > 0, func() { e.copyTimestamps(s) })
	v.links.SetLen(max(1, len(p.chapters)))
	for i, link := range v.links.All() {
		a.AddWidget(link)
		link.time = ""
		switch {
		case len(p.chapters) > 0:
			ch := p.chapters[i]
			row := introRow
			if ch.Break >= 0 {
				row = firstBreakRow + ch.Break
			}
			seconds := int(ch.Start)
			link.time = fmt.Sprintf("%02d:%02d", seconds/60, seconds%60)
			link.target = e.orderIssue(ch.Title, row)
		case len(e.programmeIssues) > 0:
			link.target = e.programmeIssues[0]
		default:
			link.target = e.chapterIssues[0]
		}
	}
	v.buildFormats(a, pub, len(tags), art != nil)
	return nil
}

func (v *coverPage) buildFormats(a *guigui.ChildAdder, pub review.Publication, count int, artwork bool) {
	cover, tags, chapters := locale.Say(noCoverText), locale.Say(i18n.Message{
		ID:          "tags",
		Description: "Facts inside an audio file, such as the artist.",
		One:         "one tag",
		Other:       "{{.Count}} tags",
	}, locale.With{"Count": count}), locale.Say(i18n.Message{ID: "no-chapters", Other: "no chapters"})
	if artwork {
		cover = locale.Say(i18n.Message{
			ID:          "cover",
			Description: "The cover picture inside an audio file.",
			Other:       "Cover",
		})
	}
	switch count {
	case 6:
		tags = locale.Say(i18n.Message{ID: "all-six-tags", Other: "all six tags"})
	case 0:
		tags = locale.Say(i18n.Message{ID: "no-tags", Other: "no tags"})
	}
	if len(v.panel.chapters) > 0 {
		chapters = locale.Say(i18n.Message{ID: "with-chapters", Description: "The file contains chapters.", Other: "chapters"})
	}
	v.selected = 0
	for _, ext := range render.Formats {
		if !slices.Contains(pub.Outputs, ext) {
			continue
		}
		embedded, colour := chapters, theme.subtle
		if ext == ".mp4" || ext == ".m4a" {
			if warning := render.NeroChapterWarning(v.panel.chapters); warning != "" {
				embedded, colour = warning, theme.warning.text
			}
		}
		var detail string
		switch ext {
		case ".flac":
			detail = listed(locale.Say(i18n.Message{ID: "no-cover-or-episode-tags", Other: "No cover or episode tags"}), chapters)
		case ".wav":
			detail = locale.Say(i18n.Message{
				ID:    "no-cover-episode-tags-or-chapters",
				Other: "No cover, episode tags or chapters",
			})
		case ".mp3", ".m4a":
			detail = listed(cover, tags, embedded)
		case ".opus":
			detail = listed(locale.Say(noCoverText), tags, chapters)
		case ".mp4":
			title := locale.Say(titleText)
			switch {
			case pub.Title == "":
				title = locale.Say(i18n.Message{ID: "no-title", Other: "No title"})
			case pub.Number != "":
				title = locale.Say(i18n.Message{ID: "title-without-episode-number", Other: "Title without episode number"})
			}
			detail = listed(title, locale.Say(i18n.Message{ID: "separate-png-thumbnail", Other: "separate PNG thumbnail"}), embedded)
		default:
			continue
		}
		f := &v.formats[v.selected]
		v.selected++
		a.AddWidget(&f.name)
		a.AddWidget(&f.value)
		name := strings.ToUpper(ext[1:])
		if ext == ".opus" {
			name = "Opus"
		}
		label(&f.name, name, theme.ink, 0.96, true)
		label(&f.value, detail, colour, 0.96, false)
		f.value.SetMultiline(true)
		f.value.SetWrapMode(bw.WrapModeNormal)
	}
	a.AddWidget(&v.media)
	if v.selected == 0 {
		label(&v.media, locale.Say(i18n.Message{
			ID:    "select-audio-or-video-to-compare-formats",
			Other: "Select audio or video to compare formats.",
		}), theme.subtle, 1, false)
	} else {
		label(&v.media, locale.Say(i18n.Message{
			ID:          "in-the-selected-media",
			Description: "The heading of a list that shows what each file contains.",
			Other:       "In the selected media",
		}), theme.ink, 1, true)
	}
}

func listed(parts ...string) string { return strings.Join(parts, " · ") }

func (v *coverPage) Measure(c *guigui.Context, constraints guigui.Constraints) image.Point {
	width, _ := constraints.FixedWidth()
	return image.Pt(width, v.layout(c, width, image.Point{}, nil))
}

func (v *coverPage) Layout(c *guigui.Context, b *guigui.WidgetBounds, l *guigui.ChildLayouter) {
	v.layout(c, b.Bounds().Dx(), b.Bounds().Min, l)
}

// Grow the page for long values and additional chapters, not the file sidebar.
func (v *coverPage) layout(c *guigui.Context, width int, origin image.Point, l *guigui.ChildLayouter) int {
	u := bw.UnitSize(c)
	gap, row, linkHeight, mediaHeight := 9*u/8, 5*u/4, 4*u/3, u
	if v.panel.root.compact {
		gap, row, linkHeight, mediaHeight = 3*u/4, u, 9*u/8, bw.LineHeight(c)
	}
	w := min(35*u, width-2*gap)
	origin.X += (width - w) / 2
	box := func(x, y, dx, dy int) image.Rectangle {
		return image.Rect(x, y, x+dx, y+dy).Add(origin)
	}
	size := bw.LineHeight(c) + 2*bw.RoundedCornerRadius(c)
	y := gap * 3 / 4
	if l != nil {
		width := wide(c, 5*u, &v.edit.button)
		l.LayoutWidget(&v.heading, box(0, y, w-width, size))
		v.edit.place(l, box(w-width, y, width, size))
	}
	y += size + 2*gap/3
	x, bottom := 0, y
	if !v.art.HasImage() {
		h := max(row, v.dimensions.Measure(c, guigui.FixedWidthConstraints(w)).Y)
		if l != nil {
			l.LayoutWidget(&v.dimensions, box(0, y, w, h))
		}
		y += h
	} else {
		art := min(10*u, 3*w/10)
		x, bottom = art+gap, y+art+u
		if l != nil {
			l.LayoutWidget(&v.art, box(0, y, art, art))
			l.LayoutWidget(&v.dimensions, box(0, y+art, art, u))
		}
	}
	key := (w - x) / 4
	for i := range v.tags {
		key = min((w-x)/2, max(key, v.tags[i].name.Measure(c, guigui.Constraints{}).X+u/3))
	}
	for i := range v.tags {
		f := &v.tags[i]
		h := max(row, f.value.Measure(c, guigui.FixedWidthConstraints(w-x-key)).Y+u/6)
		if l != nil {
			l.LayoutWidget(&f.name, box(x, y, key, h))
			l.LayoutWidget(&f.value, box(x+key, y, w-x-key, h))
			l.LayoutWidget(&f.divider, box(x, y+h-1, w-x, 1))
		}
		y += h
	}
	y = max(y, bottom) + 2*gap/3
	if v.video {
		if l != nil {
			l.LayoutWidget(&v.thumbnail, box(0, y, w, size))
		}
		y += size
		if v.thumbnailArt.HasImage() {
			art := w * 3 / 5
			if l != nil {
				l.LayoutWidget(&v.thumbnailArt, box(0, y, art, art*9/16))
			}
			y += art * 9 / 16
		}
		if l != nil {
			l.LayoutWidget(&v.thumbnailNote, box(0, y, w, u))
		}
		y += u + 2*gap/3
	}
	if l != nil {
		times := &v.panel.root.exportPanel.copyTimes
		width := wide(c, 6*u, &times.button)
		l.LayoutWidget(&v.chapters, box(0, y, w-width, size))
		times.place(l, box(w-width, y, width, size))
	}
	y += size
	for _, link := range v.links.All() {
		h := max(linkHeight, link.title.Measure(c, guigui.FixedWidthConstraints(w-5*u)).Y+u/5)
		if l != nil {
			l.LayoutWidget(link, box(0, y, w, h))
		}
		y += h
	}
	y += gap / 2
	if l != nil {
		l.LayoutWidget(&v.media, box(0, y, w, u))
	}
	y += u
	for i := range v.selected {
		f := &v.formats[i]
		key := 5 * u / 2
		h := max(mediaHeight, f.value.Measure(c, guigui.FixedWidthConstraints(w-key)).Y)
		if l != nil {
			l.LayoutWidget(&f.name, box(0, y, key, h))
			l.LayoutWidget(&f.value, box(key, y, w-key, h))
		}
		y += h
	}
	return y + gap
}

type chapterLink struct {
	guigui.DefaultWidget
	time               string
	target             exportReason
	stamp, title, next bw.Text
	divider            bw.Divider
	tip                bw.TooltipArea
}

func (r *chapterLink) Build(_ *guigui.Context, a *guigui.ChildAdder) error {
	a.AddWidget(&r.stamp)
	a.AddWidget(&r.title)
	a.AddWidget(&r.next)
	a.AddWidget(&r.divider)
	a.AddWidget(&r.tip)
	label(&r.stamp, r.time, theme.sync.text, 0.96, false)
	label(&r.title, r.target.message, theme.ink, 1, false)
	r.title.SetMultiline(true)
	r.title.SetWrapMode(bw.WrapModeNormal)
	label(&r.next, "›", theme.sync.text, 1.35, false)
	r.next.SetHorizontalAlign(bw.HorizontalAlignCenter)
	r.tip.SetText(locale.Say(i18n.Message{
		ID:          "open-in",
		Description: "A tip. Place is a workspace, for example Order.",
		Other:       "Open in {{.Place}}",
	}, locale.With{"Place": r.target.action}))
	return nil
}

func (r *chapterLink) Layout(c *guigui.Context, b *guigui.WidgetBounds, l *guigui.ChildLayouter) {
	u, box := bw.UnitSize(c), b.Bounds()
	l.LayoutWidget(&r.tip, box)
	l.LayoutWidget(&r.divider, image.Rect(box.Min.X, box.Max.Y-1, box.Max.X, box.Max.Y))
	l.LayoutWidget(&r.next, image.Rect(box.Max.X-u, box.Min.Y, box.Max.X, box.Max.Y))
	if r.time != "" {
		l.LayoutWidget(&r.stamp, image.Rect(box.Min.X, box.Min.Y, box.Min.X+4*u, box.Max.Y))
		box.Min.X += 4 * u
	}
	box.Max.X -= u
	l.LayoutWidget(&r.title, box)
}

func (r *chapterLink) HandlePointingInput(c *guigui.Context, b *guigui.WidgetBounds) guigui.HandleInputResult {
	if b.IsHitAtCursor() && inpututil.IsMouseButtonJustPressed(ebiten.MouseButtonLeft) {
		r.target.fix(c)
		return guigui.HandleInputByWidget(r)
	}
	return guigui.HandleInputResult{}
}

func (r *chapterLink) CursorShape(_ *guigui.Context, b *guigui.WidgetBounds) (ebiten.CursorShapeType, bool) {
	return ebiten.CursorShapePointer, b.IsHitAtCursor()
}

package desktop

import (
	"bytes"
	"fmt"
	"image"
	"strconv"
	"strings"

	"github.com/guigui-gui/guigui"
	bw "github.com/guigui-gui/guigui/basicwidget"
	"github.com/guigui-gui/guigui/basicwidget/basicwidgetdraw"
	"github.com/hajimehoshi/ebiten/v2"
	"github.com/hajimehoshi/ebiten/v2/text/v2"
	"github.com/linuxmatters/jive-studio/internal/locale"
	"github.com/linuxmatters/jive-studio/internal/profile"
	"github.com/linuxmatters/jive-studio/internal/video"
	"github.com/nicksnyder/go-i18n/v2/i18n"
)

type profileArt struct {
	pictures     [3]artPicture // Cover art, thumbnail and video background.
	loaded       chan loadedPicture
	fonts        [2]artFont // Regular and bold.
	colours      [2]control // Text and bars.
	colour       int        // The one with the sliders, from 1. 0 is none.
	hex          bw.TextInput
	sliders      [3]bw.Slider
	done         control
	frame        *ebiten.Image // The video with the new colours.
	frameColours [2]string
}

type artPicture struct {
	choose, clear control
	data          []byte // What the image below shows.
	image         *ebiten.Image
	size          image.Point
	place         image.Rectangle
}

type loadedPicture struct {
	at    int
	data  []byte
	image image.Image
	size  image.Point
}

type artFont struct {
	choose, clear control
	data          []byte
	source        *text.GoTextFaceSource
}

var (
	pictureNames  = [3]i18n.Message{profile.CoverArt, profile.Thumbnail, profile.Background}
	pictureChoice = [3]i18n.Message{
		{ID: "choose-cover-art", Other: "Choose Cover art"},
		{ID: "choose-thumbnail", Other: "Choose Thumbnail"},
		{ID: "choose-video-background", Other: "Choose Video background"},
	}
)

func pictureData(s *profile.Settings) [3]*[]byte {
	return [3]*[]byte{&s.Cover, &s.Thumbnail, &s.Background}
}

func sameData(a, b []byte) bool {
	return len(a) == len(b) && (len(a) == 0 || &a[0] == &b[0])
}

func profileColour(value string) (uint32, bool) {
	if value == "" {
		return 0xffffff, true
	}
	if len(value) != 7 || value[0] != '#' {
		return 0, false
	}
	v, err := strconv.ParseUint(value[1:], 16, 24)
	return uint32(v), err == nil
}

// tick decodes new pictures in the background and takes dropped files.
func (art *profileArt) tick(p *profilePanel, open bool) {
	if art.loaded == nil {
		art.loaded = make(chan loadedPicture, len(art.pictures))
	}
	for i, data := range pictureData(&p.draft.settings) {
		v := &art.pictures[i]
		if sameData(v.data, *data) {
			continue
		}
		v.data, v.image, art.frame = *data, nil, nil
		if len(v.data) > 0 {
			go func(found loadedPicture) {
				var err error
				if found.image, found.size, err = shrink(found.data); err == nil {
					art.loaded <- found
				}
			}(loadedPicture{at: i, data: v.data})
		}
		guigui.RequestRebuild()
	}
	select {
	case found := <-art.loaded:
		if v := &art.pictures[found.at]; sameData(v.data, found.data) {
			v.image, v.size = ebiten.NewImageFromImage(found.image), found.size
			guigui.RequestRebuild()
		}
	default:
	}
	if files := ebiten.DroppedFiles(); files != nil && open {
		paths, err := droppedPaths(files)
		if err == nil {
			err = art.drop(p, paths)
		}
		if err != nil {
			p.message = err.Error()
		}
		guigui.RequestRebuild()
	}
}

func (art *profileArt) drop(p *profilePanel, paths []string) error {
	at := image.Pt(ebiten.CursorPosition())
	for i := range art.pictures {
		if at.In(art.pictures[i].place) && len(paths) == 1 {
			return p.setPicture(i, paths[0])
		}
	}
	return locale.Error(i18n.Message{
		ID:    "drop-one-png-on-the-picture-that-it",
		Other: "drop one PNG on the picture that it replaces",
	})
}

func (p *profilePanel) setPicture(i int, path string) error {
	data, err := profile.ReadAsset(path)
	if err == nil {
		err = profile.ValidatePNG(pictureNames[i], data)
	}
	if err != nil {
		return err
	}
	*pictureData(&p.draft.settings)[i], p.message = data, ""
	return nil
}

func (art *profileArt) build(p *profilePanel, a *guigui.ChildAdder, s *profile.Settings) {
	ring := &p.ring
	for i, data := range pictureData(s) {
		v := &art.pictures[i]
		v.choose.act = func() {
			p.chooser.file(locale.Say(pictureChoice[i]), "", &p.message, func(path string) {
				if err := p.setPicture(i, path); err != nil {
					p.message = err.Error()
				}
			})
		}
		v.choose.paint = func(c liveCanvas, r image.Rectangle, over bool) {
			img, edge := v.image, theme.line
			if i == 2 && art.colour != 0 && art.frame != nil {
				img = art.frame
			}
			if over {
				edge = theme.sync.fill
			}
			c.cover(img, "picture", r, edge, 1)
		}
		ring.add(a, &v.choose)
		if *data != nil {
			v.clear.glyph, v.clear.act = "remove", func() { *data, p.message = nil, "" }
			ring.add(a, &v.clear)
		}
	}
	art.buildColours(p, a, s)
	for i, data := range []*[]byte{&s.Regular, &s.Bold} {
		art.buildFont(p, a, i, data)
	}
}

func (art *profileArt) buildColours(p *profilePanel, a *guigui.ChildAdder, s *profile.Settings) {
	ring, values := &p.ring, [2]*string{&s.TextColour, &s.BarColour}
	if art.colour == 0 {
		for i, value := range values {
			v := &art.colours[i]
			v.act = func() { art.colour = i + 1 }
			v.paint = func(c liveCanvas, r image.Rectangle, over bool) {
				u, written := c.u, *value
				c.editable(r, over)
				colour, ok := profileColour(written)
				if ok {
					basicwidgetdraw.DrawRoundedRect(c.ctx, c.dst, image.Rect(r.Min.X+u/4, r.Min.Y+3*u/8, r.Min.X+2*u, r.Min.Y+17*u/8), rgb(colour), u/2)
				}
				if written == "" {
					written = locale.Say(i18n.Message{ID: "white", Description: "A colour.", Other: "White"})
				}
				c.put([]string{locale.Say(i18n.Message{
					ID:          "colour-text",
					Description: "The colour of the letters in the video.",
					Other:       "Text",
				}), locale.Say(i18n.Message{
					ID:          "colour-bars",
					Description: "The colour of the moving sound bars in the video.",
					Other:       "Bars",
				})}[i], r.Min.X+5*u/2, r.Min.Y+3*u/4, 1.05, theme.ink, true, text.AlignStart)
				c.put(c.fit(written, 0.92, false, r.Dx()-5*u/2), r.Min.X+5*u/2, r.Min.Y+7*u/4, 0.92, theme.subtle, false, text.AlignStart)
			}
			ring.add(a, v)
		}
		return
	}
	value := values[art.colour-1]
	colour, valid := profileColour(*value)
	ring.field(a, &art.hex)
	art.hex.SetPlaceholder("#FFFFFF")
	art.hex.SetVerticalAlign(bw.VerticalAlignMiddle)
	art.hex.SetError(!valid)
	art.hex.SetValue(*value)
	art.hex.OnValueChanged(func(_ *guigui.Context, written string, _ bool) { *value, p.message = strings.TrimSpace(written), "" })
	for i := range art.sliders {
		slider := &art.sliders[i]
		ring.field(a, slider)
		slider.SetMinimumValue(0)
		slider.SetMaximumValue(255)
		if valid {
			slider.SetValue(int(colour >> (16 - 8*i) & 255))
		}
		slider.OnValueChanged(func(*guigui.Context, int) {
			*value = fmt.Sprintf("#%02X%02X%02X", art.sliders[0].Value(), art.sliders[1].Value(), art.sliders[2].Value())
			art.hex.ForceSetValue(*value)
		})
	}
	art.done.text, art.done.act = locale.Say(doneText), func() { art.colour = 0 }
	ring.add(a, &art.done)
	if now := [2]string{s.TextColour, s.BarColour}; valid && (art.frame == nil || art.frameColours != now) {
		art.showColours(p, s, now)
	}
}

// showColours draws a frame of the video, as an export would.
func (art *profileArt) showColours(p *profilePanel, s *profile.Settings, colours [2]string) {
	if _, ok := profileColour(colours[2-art.colour]); !ok {
		return // The other colour is not complete.
	}
	episode := video.Episode{
		Title: locale.Say(episodeTitleText), Background: s.Background, Regular: s.Regular,
		TextColour: colours[0], BarColour: colours[1], Language: p.app.speaks.code(),
	}
	if p.show != nil && p.show.root.exportPanel.details.Title != "" {
		episode.Title = p.show.root.exportPanel.details.Title
		episode.Language = p.show.root.session.Language()
	}
	art.frameColours = colours
	img, err := episode.ArtworkPreview()
	if err != nil {
		p.message = locale.Say(i18n.Message{ID: "no-video-preview", Other: "Video preview: {{.Error}}"}, locale.With{"Error": err})
		return
	}
	if art.frame == nil {
		art.frame = ebiten.NewImage(img.Bounds().Dx(), img.Bounds().Dy())
	}
	art.frame.WritePixels(img.Pix)
}

func (art *profileArt) buildFont(p *profilePanel, a *guigui.ChildAdder, i int, data *[]byte) {
	v := &art.fonts[i]
	name := []i18n.Message{
		{
			ID:    "regular-font-name",
			Other: "Regular: {{.Font}}",
		},
		{
			ID:    "bold-font-name",
			Other: "Bold: {{.Font}}",
		},
	}[i]
	title := []string{locale.Say(i18n.Message{ID: "choose-regular-font", Other: "Choose regular font"}), locale.Say(i18n.Message{ID: "choose-bold-font", Other: "Choose bold font"})}[i]
	wrong := []string{
		locale.Say(i18n.Message{
			ID:    "regular-font-choose-a-truetype-font-up-to",
			Other: "Regular font: choose a TrueType font up to 16 MiB.",
		}),
		locale.Say(i18n.Message{
			ID:    "bold-font-choose-a-truetype-font-up-to",
			Other: "Bold font: choose a TrueType font up to 16 MiB.",
		}),
	}[i]
	if v.source == nil || !sameData(v.data, *data) {
		lettering := *data
		if lettering == nil {
			lettering = video.Lettering(i == 1)
		}
		v.data = *data
		v.source, _ = text.NewGoTextFaceSource(bytes.NewReader(lettering))
	}
	v.choose.act = func() {
		p.chooser.file(title, "", &p.message, func(path string) {
			font, err := profile.ReadAsset(path)
			if err == nil {
				_, err = text.NewGoTextFaceSource(bytes.NewReader(font))
			}
			if err != nil {
				p.message = wrong
				return
			}
			*data, p.message = font, ""
		})
	}
	v.choose.paint = func(c liveCanvas, r image.Rectangle, over bool) {
		u := c.u
		c.editable(r, over)
		family, origin := locale.Say(i18n.Message{ID: "unknown-font", Other: "Unknown font"}), locale.Say(i18n.Message{ID: "font-from-a-file", Other: "From a file"})
		if v.source != nil {
			var op text.DrawOptions
			op.SecondaryAlign = text.AlignCenter
			op.GeoM.Translate(float64(r.Min.X+u/4), float64(r.Min.Y+3*u/4))
			op.ColorScale.ScaleWithColor(theme.ink)
			title := locale.Say(episodeTitleText)
			text.Draw(c.dst.SubImage(r).(*ebiten.Image), title, c.sample(v.source, title, r.Dx()-u/4), &op)
			family = v.source.Metadata().Family
		}
		if *data == nil {
			origin = locale.Say(i18n.Message{
				ID:          "font-built-in",
				Description: "The font that comes with Studio.",
				Other:       "Built in",
			})
		}
		c.put(c.fit(locale.Say(name, locale.With{"Font": family}), 0.92, false, r.Dx()-u/2), r.Min.X+u/4, r.Min.Y+7*u/4, 0.92, theme.subtle, false, text.AlignStart)
		c.put(origin, r.Min.X+u/4, r.Min.Y+5*u/2, 0.92, theme.subtle, false, text.AlignStart)
	}
	p.ring.add(a, &v.choose)
	if *data != nil {
		v.clear.glyph, v.clear.act = "remove", func() { *data, p.message = nil, "" }
		p.ring.add(a, &v.clear)
	}
}

// The three pictures share a height, and two cards fill the row below them.
func (art *profileArt) plan(in image.Rectangle, u int) (pictures [3]image.Rectangle, colours, letters image.Rectangle) {
	const low = 11
	height := min(in.Dy()-low*u/2-5*u/2, (in.Dx()-2*u)*9/41)
	x := in.Min.X
	for i := range pictures {
		width := height
		if i > 0 {
			width = height * 16 / 9
		}
		pictures[i] = image.Rect(x, in.Min.Y, x+width, in.Min.Y+height)
		x += width + u
	}
	y, half := in.Min.Y+height+5*u/2, (in.Dx()-u)/2
	colours = image.Rect(in.Min.X, y, in.Min.X+half, y+low*u/2)
	return pictures, colours, colours.Add(image.Pt(half+u, 0))
}

// sample shows a font of the profile, smaller when the text needs more than the
// width. As in a video, another font supplies the letters that it lacks.
func (c liveCanvas) sample(source *text.GoTextFaceSource, s string, width int) text.Face {
	size := float64(c.u) * 0.68
	face := c.sampleFace(source, size)
	if w, _ := text.Measure(s, face, 0); w > float64(width) {
		face = c.sampleFace(source, size*float64(width)/w)
	}
	return face
}

func (c liveCanvas) sampleFace(source *text.GoTextFaceSource, size float64) text.Face {
	faces := []text.Face{&text.GoTextFace{Source: source, Size: size}}
	for _, spare := range []*text.GoTextFaceSource{bw.DefaultFaceSourceEntry().FaceSource, localFace(c.ctx)} {
		if spare != nil {
			face := &text.GoTextFace{Source: spare, Size: size}
			face.SetVariation(text.MustParseTag("wght"), float32(text.WeightNormal))
			faces = append(faces, face)
		}
	}
	face, err := text.NewMultiFace(faces...)
	if err != nil {
		panic(err)
	}
	return face
}

func (art *profileArt) layout(ctx *guigui.Context, ring *focusRing, in image.Rectangle, l *guigui.ChildLayouter) {
	u := bw.UnitSize(ctx)
	pictures, colours, letters := art.plan(in, u)
	for i, r := range pictures {
		art.pictures[i].place = r
		ring.place(l, &art.pictures[i].choose, r)
		ring.place(l, &art.pictures[i].clear, image.Rect(r.Max.X-5*u/4, r.Min.Y+u/4, r.Max.X-u/4, r.Min.Y+5*u/4))
	}
	cell := (colours.Dx() - u) / 2
	for i := range 2 {
		r := image.Rect(0, 0, cell, 13*u/4).Add(image.Pt(colours.Min.X+u/2+i*cell, colours.Min.Y+3*u/2))
		ring.place(l, &art.colours[i], r)
		r = r.Add(image.Pt(letters.Min.X-colours.Min.X, 0))
		ring.place(l, &art.fonts[i].choose, r)
		ring.place(l, &art.fonts[i].clear, image.Rect(r.Max.X-5*u/4, r.Max.Y-5*u/4, r.Max.X-u/4, r.Max.Y-u/4))
	}
	c := colours
	ring.place(l, &art.done, image.Rect(c.Max.X-u/2-wide(ctx, 3*u, &art.done), c.Min.Y+u/4, c.Max.X-u/2, c.Min.Y+5*u/4))
	ring.place(l, &art.hex, image.Rect(c.Min.X+3*u/4, c.Min.Y+15*u/4, c.Min.X+17*u/4, c.Min.Y+5*u))
	for i := range art.sliders {
		y := c.Min.Y + 3*u/2 + i*5*u/4
		l.LayoutWidget(&art.sliders[i], image.Rect(c.Min.X+11*u/2, y, c.Max.X-2*u, y+u))
	}
}

func (art *profileArt) draw(c liveCanvas, in image.Rectangle, s *profile.Settings) {
	u := c.u
	pictures, colours, letters := art.plan(in, u)
	var sizes [3]string
	apart := false // One row, unless a size runs into its name.
	for i := range sizes {
		v := &art.pictures[i]
		switch {
		case len(v.data) == 0:
			sizes[i] = locale.Say(notSetText)
		case v.image != nil:
			sizes[i] = fmt.Sprintf("%d × %d", v.size.X, v.size.Y)
		}
		if i == 2 && art.colour != 0 && art.frame != nil {
			sizes[i] = locale.Say(i18n.Message{ID: "with-new-colours", Other: "With new colours"})
		}
		apart = apart || c.measure(locale.Say(pictureNames[i]), 1.05, true)+c.measure(sizes[i], 0.92, false)+u/2 > pictures[i].Dx()
	}
	for i, r := range pictures {
		c.put(locale.Say(pictureNames[i]), r.Min.X, r.Max.Y+3*u/4, 1.05, theme.ink, true, text.AlignStart)
		if apart {
			c.put(sizes[i], r.Min.X, r.Max.Y+3*u/2, 0.92, theme.subtle, false, text.AlignStart)
		} else {
			c.put(sizes[i], r.Max.X, r.Max.Y+3*u/4, 0.92, theme.subtle, false, text.AlignEnd)
		}
	}
	c.box(colours, theme.chrome, theme.line, 1)
	c.box(letters, theme.chrome, theme.line, 1)
	c.put(locale.Say(i18n.Message{
		ID:          "lettering",
		Description: "The heading of the choice of fonts.",
		Other:       "Lettering",
	}), letters.Min.X+3*u/4, letters.Min.Y+3*u/4, 1.1, theme.ink, true, text.AlignStart)
	if art.colour == 0 {
		c.put(locale.Say(i18n.Message{ID: "colours", Other: "Colours"}), colours.Min.X+3*u/4, colours.Min.Y+3*u/4, 1.1, theme.ink, true, text.AlignStart)
		return
	}
	r := colours
	c.put([]string{locale.Say(i18n.Message{ID: "text-colour", Other: "Text colour"}), locale.Say(i18n.Message{ID: "bar-colour", Other: "Bar colour"})}[art.colour-1], r.Min.X+3*u/4, r.Min.Y+3*u/4, 1.1, theme.ink, true, text.AlignStart)
	if colour, ok := profileColour([]string{s.TextColour, s.BarColour}[art.colour-1]); ok {
		basicwidgetdraw.DrawRoundedRect(c.ctx, c.dst, image.Rect(r.Min.X+3*u/4, r.Min.Y+3*u/2, r.Min.X+17*u/4, r.Min.Y+7*u/2), rgb(colour), u/2)
	}
	for i := range art.sliders {
		y := r.Min.Y + 2*u + i*5*u/4
		c.put("RGB"[i:i+1], r.Min.X+5*u, y, 1, theme.subtle, false, text.AlignCenter)
		c.put(strconv.Itoa(art.sliders[i].Value()), r.Max.X-u/2, y, 1, theme.subtle, false, text.AlignEnd)
	}
}

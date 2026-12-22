package desktop

import (
	"fmt"
	"image"
	"path/filepath"
	"strconv"
	"strings"

	"github.com/guigui-gui/guigui"
	bw "github.com/guigui-gui/guigui/basicwidget"
	"github.com/hajimehoshi/ebiten/v2"
	"github.com/linuxmatters/jive-studio/internal/profile"
	"github.com/linuxmatters/jive-studio/internal/video"
)

type profileArt struct {
	files   [5]profileAsset
	colours [2]struct {
		field  profileField
		pick   tool
		swatch *ebiten.Image
		value  string
	}
	active  int
	channel [3]bw.Text
	sliders [3]bw.Slider
	picker  bw.Text
	preview bw.Image
	frame   *ebiten.Image
	title   string
}

type profileAsset struct {
	caption, summary bw.Text
	choose, clear    tool
	file             string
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

func (art *profileArt) build(p *profilePanel, c *guigui.Context, a *guigui.ChildAdder, s *profile.Settings) {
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
		r := &art.files[i]
		a.AddWidget(&r.caption)
		a.AddWidget(&r.summary)
		label(&r.caption, f.name, ink, 1, true)
		text, colour := "Not set", subtle
		if *f.data != nil {
			text, colour = r.file, voices[0]
			if text == "" {
				text = "Included   ·   " + passSize(int64(len(*f.data)))
			}
		}
		label(&r.summary, text, colour, 1, false)
		r.summary.SetEllipsisString("…")
		r.choose.add(c, a, "folder", "Choose…", "Choose a file for "+f.name, true, func() {
			path, err := chooseFile("Choose "+f.name, "")
			if err != nil {
				p.message = err.Error()
				return
			}
			if path == "" {
				return
			}
			data, err := profile.ReadAsset(path)
			if err == nil && i < 3 {
				err = profile.ValidatePNG(f.name, data)
			}
			if err != nil {
				p.message = err.Error()
				return
			}
			*f.data, r.file, p.message = data, filepath.Base(path), ""
			art.title = ""
		})
		r.clear.add(c, a, "remove", "", "Remove "+f.name+" from this draft", *f.data != nil, func() {
			*f.data, r.file, p.message = nil, "", ""
			art.title = ""
		})
	}

	values := [2]*string{&s.TextColour, &s.BarColour}
	captions := [2]string{"Text colour", "Bar colour"}
	changed := false
	for i, value := range values {
		r := &art.colours[i]
		r.field.add(a, captions[i], "#FFFFFF", value, false)
		v, valid := profileColour(*value)
		r.field.input.SetError(!valid)
		r.field.input.OnValueChanged(func(_ *guigui.Context, text string, _ bool) {
			*value, art.active, p.message = text, i, ""
		})
		if valid && (r.swatch == nil || r.value != *value) {
			r.value = *value
			r.swatch = ebiten.NewImage(4, 4)
			r.swatch.Fill(rgb(v))
			changed = true
		}
		r.pick.add(c, a, "", "Pick colour", "Adjust "+strings.ToLower(captions[i])+" with the sliders", true, func() { art.active = i })
		r.pick.button.SetIcon(r.swatch)
		r.pick.button.SetToggleable(true)
		r.pick.button.SetPressed(art.active == i)
	}
	a.AddWidget(&art.picker)
	label(&art.picker, captions[art.active], ink, 1, true)
	r := &art.colours[art.active]
	v, _ := profileColour(r.value)
	for i, channel := range []string{"Red", "Green", "Blue"} {
		slider := &art.sliders[i]
		a.AddWidget(&art.channel[i])
		a.AddWidget(slider)
		part := int(v >> (16 - 8*i) & 255)
		label(&art.channel[i], fmt.Sprintf("%s   %d", channel, part), subtle, .95, false)
		slider.SetMinimumValue(0)
		slider.SetMaximumValue(255)
		slider.SetValue(part)
		slider.OnValueChanged(func(_ *guigui.Context, _ int) {
			r.field.input.ForceSetValue(fmt.Sprintf("#%02X%02X%02X", art.sliders[0].Value(), art.sliders[1].Value(), art.sliders[2].Value()))
		})
	}

	a.AddWidget(&art.preview)
	title := "Episode title"
	if p.show != nil && p.show.root.exportPanel.details.Title != "" {
		title = p.show.root.exportPanel.details.Title
	}
	if changed || art.title != title {
		art.title = title
		episode := video.Episode{
			Title: title, Background: s.Background, Regular: s.Regular,
			TextColour: art.colours[0].value, BarColour: art.colours[1].value,
		}
		img, err := episode.ArtworkPreview()
		if err != nil {
			p.message = "Video preview: " + err.Error()
			art.preview.SetImage(nil)
		} else {
			if art.frame == nil {
				art.frame = ebiten.NewImage(img.Bounds().Dx(), img.Bounds().Dy())
			}
			art.frame.WritePixels(img.Pix)
			art.preview.SetImage(art.frame)
			guigui.RequestRedraw(&art.preview)
		}
	}
}

func (art *profileArt) layout(body image.Rectangle, u int, l *guigui.ChildLayouter) {
	rect := func(x, y, width, height int) image.Rectangle {
		return image.Rect(x, y, x+width, y+height).Add(body.Min)
	}
	w, h := body.Dx(), body.Dy()
	left, row := w-13*u, 5*u/4
	for i := range art.files {
		r := &art.files[i]
		y := i * 3 * u / 2
		l.LayoutWidget(&r.caption, rect(0, y, 11*u/2, row))
		l.LayoutWidget(&r.summary, rect(11*u/2, y, left-12*u, row))
		r.choose.place(l, rect(left-6*u, y, 17*u/4, row))
		r.clear.place(l, rect(left-3*u/2, y, 3*u/2, row))
	}
	for i := range art.colours {
		r := &art.colours[i]
		y := h - row - (1-i)*3*u/2
		l.LayoutWidget(&r.field.caption, rect(0, y, 11*u/2, row))
		l.LayoutWidget(&r.field.input, rect(11*u/2, y, left-12*u, row))
		r.pick.place(l, rect(left-6*u, y, 6*u, row))
	}
	x := w - 12*u
	l.LayoutWidget(&art.preview, rect(x, 0, 12*u, h-4*u))
	l.LayoutWidget(&art.picker, rect(x, h-4*u, 12*u, u))
	for i := range art.sliders {
		y := h - (3-i)*u
		l.LayoutWidget(&art.channel[i], rect(x, y, 3*u, u))
		l.LayoutWidget(&art.sliders[i], rect(x+3*u, y, 9*u, u))
	}
}

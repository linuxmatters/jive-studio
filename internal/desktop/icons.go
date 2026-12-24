package desktop

import (
	"bytes"
	_ "embed"
	"image"
	"image/color"
	"image/png"
	"math"

	"github.com/guigui-gui/guigui"
	bw "github.com/guigui-gui/guigui/basicwidget"
	"github.com/guigui-gui/guigui/basicwidget/basicwidgetdraw"
	"github.com/hajimehoshi/ebiten/v2"
	"github.com/hajimehoshi/ebiten/v2/text/v2"
	"github.com/hajimehoshi/ebiten/v2/vector"
)

//go:embed icons/jive-studio.png
var studioPNG []byte

var studioIcon *ebiten.Image

func setStudioIcon() error {
	img, err := png.Decode(bytes.NewReader(studioPNG))
	if err != nil {
		return err
	}
	ebiten.SetWindowIcon([]image.Image{img})
	studioIcon = ebiten.NewImageFromImage(img)
	return nil
}

func drawStudioIcon(dst *ebiten.Image, centre image.Point, size int) {
	scale := float64(size) / float64(studioIcon.Bounds().Dx())
	op := ebiten.DrawImageOptions{Filter: ebiten.FilterLinear}
	op.GeoM.Scale(scale, scale)
	op.GeoM.Translate(float64(centre.X-size/2), float64(centre.Y-size/2))
	dst.DrawImage(studioIcon, &op)
}

//go:embed icons/toolbar.otf
var iconFont []byte

var (
	iconSource *text.GoTextFaceSource
	iconImages = make(map[iconKey]*ebiten.Image)
	iconGlyphs = map[string]string{
		"undo":      "\uf0e2",
		"redo":      "\uf01e",
		"beginning": "\uf049",
		"previous":  "\uf048",
		"play":      "\uf04b",
		"pause":     "\uf04c",
		"next":      "\uf051",
		"cut":       "\uf0c4",
		"mute":      "\uf131",
		"restore":   "\uf1da",
		"download":  "\uf019",
		"remove":    "\uf2ed",
		"details":   "\uf05a",
		"check":     "\uf00c",
		"cancel":    "\uf00d",
		"cover":     "\uf51f",
		"stop":      "\uf04d",
		"folder":    "\uf07c",
		"audio":     "\uf1c7",
		"video":     "\uf1c8",
		"document":  "\uf15c",
		"picture":   "\uf1c5",
		"sync":      "\uf05b",
		"start":     "\uf024",
		"end":       "\uf11e",
		"segment":   "\uf02e",
		"advert":    "\uf0a1",
		"ignore":    "\uf070",
		"show":      "\uf06e",
		"help":      "\uf059",
		"language":  "\uf0ac",
	}
)

type iconKey struct {
	name string
	clr  color.RGBA
	size int
}

// Guigui draws an icon as given. Draw each icon in the colour that Guigui
// gives the text of a button with this tint in the current colour mode.
func icon(c *guigui.Context, name string, tint color.Color) *ebiten.Image {
	if name == "" {
		return nil
	}
	clr := color.RGBAModel.Convert(basicwidgetdraw.TextColorFromTint(c.ColorMode(), tint)).(color.RGBA)
	// Guigui sizes button icons to the line height, including the padding.
	return iconImage(name, clr, bw.LineHeight(c))
}

func iconImage(name string, clr color.RGBA, size int) *ebiten.Image {
	key := iconKey{name, clr, size}
	if img := iconImages[key]; img != nil {
		return img
	}
	img := ebiten.NewImage(size, size)
	if glyph := iconGlyphs[name]; glyph != "" {
		drawGlyph(img, glyph, clr)
	} else {
		drawSymbol(img, name, clr)
	}
	iconImages[key] = img
	return img
}

func drawGlyph(img *ebiten.Image, glyph string, clr color.RGBA) {
	if iconSource == nil {
		src, err := text.NewGoTextFaceSource(bytes.NewReader(iconFont))
		if err != nil {
			panic(err)
		}
		iconSource = src
	}

	size := img.Bounds().Dx()
	face := &text.GoTextFace{Source: iconSource, Size: float64(size * 4 / 5)}
	var op text.DrawOptions
	op.PrimaryAlign, op.SecondaryAlign = text.AlignCenter, text.AlignCenter
	op.GeoM.Translate(float64(size/2), float64(size/2))
	op.ColorScale.ScaleWithColor(clr)
	text.Draw(img, glyph, face, &op)
}

// Draw symbols missing from the toolbar font on a 20-unit grid.
func drawSymbol(img *ebiten.Image, name string, clr color.RGBA) {
	s := float32(img.Bounds().Dx()) / 20
	op := &vector.DrawPathOptions{AntiAlias: true}
	op.ColorScale.ScaleWithColor(clr)
	stroke := &vector.StrokeOptions{Width: 2 * s, LineCap: vector.LineCapRound, LineJoin: vector.LineJoinRound}
	var p vector.Path
	switch name {
	case "edit":
		p.MoveTo(3*s, 17*s)
		p.LineTo(4*s, 13*s)
		p.LineTo(14*s, 3*s)
		p.LineTo(17*s, 6*s)
		p.LineTo(7*s, 16*s)
		p.Close()
		p.MoveTo(12*s, 5*s)
		p.LineTo(15*s, 8*s)
	case "down":
		p.MoveTo(5*s, 8*s)
		p.LineTo(10*s, 13*s)
		p.LineTo(15*s, 8*s)
	case "microphone":
		var capsule vector.Path
		capsule.MoveTo(10*s, 4*s)
		capsule.LineTo(10*s, 8*s)
		vector.StrokePath(img, &capsule, &vector.StrokeOptions{Width: 6 * s, LineCap: vector.LineCapRound}, op)
		p.MoveTo(4*s, 8*s)
		p.CubicTo(4*s, 16*s, 16*s, 16*s, 16*s, 8*s)
		p.MoveTo(10*s, 14*s)
		p.LineTo(10*s, 18*s)
		p.MoveTo(7*s, 18*s)
		p.LineTo(13*s, 18*s)
	case "waveform":
		for i, h := range []float32{2, 5, 8, 4, 2} {
			x := float32(2+4*i) * s
			p.MoveTo(x, (10-h)*s)
			p.LineTo(x, (10+h)*s)
		}
	case "copy":
		p.MoveTo(13*s, 3*s)
		p.LineTo(3*s, 3*s)
		p.LineTo(3*s, 13*s)
		p.MoveTo(7*s, 7*s)
		p.LineTo(17*s, 7*s)
		p.LineTo(17*s, 17*s)
		p.LineTo(7*s, 17*s)
		p.Close()
	case "auto": // A wand with yellow sparks.
		var sparks vector.Path
		for _, at := range [][3]float32{{14, 6, 3.5}, {5, 5, 2}, {16, 15, 2}} {
			x, y, r := at[0], at[1], at[2]
			sparks.MoveTo((x-r)*s, y*s)
			sparks.LineTo((x+r)*s, y*s)
			sparks.MoveTo(x*s, (y-r)*s)
			sparks.LineTo(x*s, (y+r)*s)
		}
		stroke.Width = 1.6 * s
		yellow := &vector.DrawPathOptions{AntiAlias: true}
		yellow.ColorScale.ScaleWithColor(theme.warning.fill)
		vector.StrokePath(img, &sparks, stroke, yellow)
		p.MoveTo(3*s, 17*s)
		p.LineTo(11*s, 9*s)
	case "quit":
		p.Arc(10*s, 11*s, 7*s, -math.Pi/3, 4*math.Pi/3, vector.Clockwise)
		p.MoveTo(10*s, 2*s)
		p.LineTo(10*s, 10*s)
	case "save":
		p.MoveTo(4*s, 2*s)
		p.LineTo(12*s, 2*s)
		p.LineTo(16*s, 6*s)
		p.LineTo(16*s, 18*s)
		p.LineTo(4*s, 18*s)
		p.Close()
		p.MoveTo(10*s, 7*s)
		p.LineTo(10*s, 14*s)
		p.MoveTo(7*s, 11*s)
		p.LineTo(10*s, 14*s)
		p.LineTo(13*s, 11*s)
	}
	vector.StrokePath(img, &p, stroke, op)
}

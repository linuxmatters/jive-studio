package desktop

import (
	"bytes"
	_ "embed"

	"github.com/guigui-gui/guigui"
	bw "github.com/guigui-gui/guigui/basicwidget"
	"github.com/hajimehoshi/ebiten/v2"
	"github.com/hajimehoshi/ebiten/v2/text/v2"
)

//go:embed icons/toolbar.otf
var iconFont []byte

var (
	iconSource *text.GoTextFaceSource
	iconImages = make(map[string]*ebiten.Image)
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
		"thumbnail": "\uf03e",
		"stop":      "\uf04d",
		"folder":    "\uf07c",
		"audio":     "\uf1c7",
		"video":     "\uf1c8",
		"document":  "\uf15c",
		"picture":   "\uf1c5",
	}
)

func icon(c *guigui.Context, name string) *ebiten.Image {
	// Guigui sizes button icons to the line height, including the padding.
	size := bw.LineHeight(c)
	if img := iconImages[name]; img != nil && img.Bounds().Dx() == size {
		return img
	}
	if iconSource == nil {
		src, err := text.NewGoTextFaceSource(bytes.NewReader(iconFont))
		if err != nil {
			panic(err)
		}
		iconSource = src
	}

	img := ebiten.NewImage(size, size)
	face := &text.GoTextFace{Source: iconSource, Size: float64(size * 4 / 5)}
	var op text.DrawOptions
	op.PrimaryAlign, op.SecondaryAlign = text.AlignCenter, text.AlignCenter
	op.GeoM.Translate(float64(size/2), float64(size/2))
	text.Draw(img, iconGlyphs[name], face, &op)
	iconImages[name] = img
	return img
}

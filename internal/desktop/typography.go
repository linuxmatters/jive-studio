package desktop

import (
	"bytes"

	bw "github.com/guigui-gui/guigui/basicwidget"
	"github.com/hajimehoshi/ebiten/v2/text/v2"
	"golang.org/x/image/font/gofont/gomono"
)

// Only publication text and templates use fixed-width type. Keep the
// registered fallback faces for the symbols in the video description.
var publicationFont = func() *bw.FontFamily {
	src, err := text.NewGoTextFaceSource(bytes.NewReader(gomono.TTF))
	if err != nil {
		panic(err)
	}
	return bw.NewFontFamily([]bw.FaceSourceEntry{{FaceSource: src}}, nil)
}()

func monospace(input *bw.TextInput) {
	var style bw.TextStyle
	input.ReadBaseStyle(&style)
	style.SetFontFamily(publicationFont)
	input.SetBaseStyle(&style)
}

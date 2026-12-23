package desktop

import (
	"bytes"
	_ "embed"

	"github.com/guigui-gui/guigui"
	bw "github.com/guigui-gui/guigui/basicwidget"
	"github.com/hajimehoshi/ebiten/v2/text/v2"
)

//go:embed fonts/WorkSans.ttf
var workSans []byte

//go:embed fonts/WorkSans-Italic.ttf
var workSansItalic []byte

//go:embed fonts/FiraCode.ttf
var firaCode []byte

// Studio's own type, not the fonts of a podcast profile. Guigui's bundled
// face and the video symbols still supply any glyph missing here.
var (
	interfaceFace = fontFace(workSans)
	// Only the transcript uses italics, to mark muted words.
	speechFont = bw.NewFontFamily([]bw.FaceSourceEntry{{FaceSource: interfaceFace}, {FaceSource: fontFace(workSansItalic)}}, nil)
	// Only publication text and templates use fixed-width type.
	publicationFont = bw.NewFontFamily([]bw.FaceSourceEntry{{FaceSource: fontFace(firaCode)}}, nil)
)

func init() {
	bw.RegisterFaceSourceEntries(func(_ *guigui.Context, entries *bw.FaceSourceEntryAdder) {
		entries.SetPriority(bw.FaceSourceEntryPriorityHigh)
		entries.Add(bw.FaceSourceEntry{FaceSource: interfaceFace})
	})
}

func fontFace(data []byte) *text.GoTextFaceSource {
	src, err := text.NewGoTextFaceSource(bytes.NewReader(data))
	if err != nil {
		panic(err)
	}
	return src
}

func monospace(input *bw.TextInput, size int) {
	var style bw.TextStyle
	input.ReadBaseStyle(&style)
	style.SetFontFamily(publicationFont)
	// Show Markdown such as --- as typed, not joined into one ligature.
	style.SetFeature(text.MustParseTag("calt"), 0)
	input.SetBaseStyle(&style)
	// The base style ignores a scale, so apply it to the current value. Lines
	// grow with the text. Leave the normal size unstyled, so that copied text
	// carries no font size.
	var styles bw.TextStyles
	if size > 0 {
		styles.SetScaleInRange(0, len(input.Value()), textSizes[size]/textSizes[0])
	}
	input.SetOverrideStyles(&styles, false)
	input.SetLineHeightMode(bw.LineHeightModeFlexible)
}

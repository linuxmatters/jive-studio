package desktop

import (
	"bytes"
	_ "embed"
	"encoding/binary"
	"math"
	"sync"

	"github.com/guigui-gui/guigui"
	bw "github.com/guigui-gui/guigui/basicwidget"
	"github.com/hajimehoshi/ebiten/v2/text/v2"
	"golang.org/x/text/language"

	"github.com/linuxmatters/jive-studio/internal/fonts"
)

//go:embed fonts/WorkSans.ttf
var workSans []byte

//go:embed fonts/WorkSans-Italic.ttf
var workSansItalic []byte

//go:embed fonts/FiraCode.ttf
var firaCode []byte

// Studio's own type, not the fonts of a podcast profile. Guigui's bundled
// face and the video symbols still supply any glyph missing here, which
// includes Greek.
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
	bw.RegisterFaceSourceEntries(func(c *guigui.Context, entries *bw.FaceSourceEntryAdder) {
		if face := localFace(c); face != nil {
			entries.SetPriority(bw.FaceSourceEntryPriorityLow)
			entries.Add(bw.FaceSourceEntry{FaceSource: face})
		}
	})
}

// Chinese, Japanese and Korean share characters that each writes in its own
// form. Load a font only for a project or a desktop that uses one of them.
var cjkFaces = map[string]func() *text.GoTextFaceSource{
	"ja": sync.OnceValue(func() *text.GoTextFaceSource { return fontFace(fonts.CJK("ja")) }),
	"ko": sync.OnceValue(func() *text.GoTextFaceSource { return fontFace(fonts.CJK("ko")) }),
	"zh": sync.OnceValue(func() *text.GoTextFaceSource { return fontFace(fonts.CJK("zh")) }),
}

// Unpacking a font would hold up the window, so load it before the locale
// asks for it.
func loadFace(code string) {
	if load := cjkFaces[code]; load != nil {
		load()
	}
}

// Guigui looks for fonts again only when the locale changes, so the language
// of the project becomes the locale.
func useLanguage(c *guigui.Context, code string) {
	var locales []language.Tag
	if cjkFaces[code] != nil {
		locales = []language.Tag{language.MustParse(code)}
	}
	c.SetAppLocales(locales)
}

func localFace(c *guigui.Context) *text.GoTextFaceSource {
	for _, locale := range c.AppendLocales(nil) {
		base, _ := locale.Base()
		if load := cjkFaces[base.String()]; load != nil {
			return load()
		}
	}
	return nil
}

// Guigui centres a line on the largest ascent and descent of every font that
// it could use, so one tall symbol font moves all text. Give each font the same
// line, with capital letters in its middle. The ascent is Inter's, which Guigui
// always adds. The difference is the height of Work Sans capitals.
const lineAscent, lineDescent = 0.97, 0.31

func levelFont(data []byte) []byte {
	data = bytes.Clone(data)
	be := binary.BigEndian
	tables := map[string][]byte{}
	for i := range int(be.Uint16(data[4:])) {
		entry := data[12+16*i:]
		tables[string(entry[:4])] = data[be.Uint32(entry[8:]):]
	}
	em := float64(be.Uint16(tables["head"][18:]))
	line := []int16{int16(math.Round(lineAscent * em)), int16(math.Round(-lineDescent * em))}
	for table, at := range map[string]int{"hhea": 4, "OS/2": 68} {
		if _, err := binary.Encode(tables[table][at:], be, line); err != nil {
			panic(err)
		}
	}
	return data
}

func fontFace(data []byte) *text.GoTextFaceSource {
	src, err := text.NewGoTextFaceSource(bytes.NewReader(levelFont(data)))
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

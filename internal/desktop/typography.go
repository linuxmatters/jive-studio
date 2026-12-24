package desktop

import (
	"bytes"
	_ "embed"
	"encoding/binary"
	"math"
	"slices"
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
	speechFont = projectFont{faces: []bw.FaceSourceEntry{{FaceSource: interfaceFace}, {FaceSource: fontFace(workSansItalic)}}}
	// Only publication text and templates use fixed-width type.
	publicationFont = projectFont{faces: []bw.FaceSourceEntry{{FaceSource: fontFace(firaCode)}}}
)

// projectFont is a font for text of the project. The project can need another
// form of the Chinese, Japanese or Korean characters than the interface.
type projectFont struct {
	faces    []bw.FaceSourceEntry
	families map[string]*bw.FontFamily
}

// family returns the font with the character forms of code. Without a code, the
// interface supplies those characters.
func (f *projectFont) family(code string) *bw.FontFamily {
	if family := f.families[code]; family != nil {
		return family
	}
	if f.families == nil {
		f.families = map[string]*bw.FontFamily{}
	}
	faces := slices.Clone(f.faces)
	if load := cjkFaces[code]; load != nil {
		faces = append(faces, bw.FaceSourceEntry{FaceSource: load()})
	}
	f.families[code] = bw.NewFontFamily(faces, nil)
	return f.families[code]
}

// use sets the font for text of the project. Guigui shapes every text in the
// language of the window, and the feature locl would then replace the forms of
// the project with those of the interface.
func (f *projectFont) use(style *bw.TextStyle) {
	style.SetFontFamily(f.family(projectForms))
	style.UnsetFeature(localForms)
	if projectForms != "" {
		style.SetFeature(localForms, 0)
	}
}

var localForms = text.MustParseTag("locl")

// projectForms is the language of the project when its characters need other
// forms than those of the interface.
var projectForms string

// inProjectForms shows a text of the project alone, such as a title.
func inProjectForms(t interface {
	ReadBaseStyle(*bw.TextStyle)
	SetBaseStyle(*bw.TextStyle)
},
) {
	var style bw.TextStyle
	t.ReadBaseStyle(&style)
	speechFont.use(&style)
	if projectForms == "" {
		style.UnsetFontFamily()
	}
	t.SetBaseStyle(&style)
}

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

// Guigui looks for fonts again only when the locale changes. The first locale
// here supplies the forms for the whole window. The interface comes first,
// because a sentence of the interface can hold a name from the project.
func useLanguages(c *guigui.Context, face, project string) {
	var locales []language.Tag
	for _, code := range []string{face, project} {
		if cjkFaces[code] != nil && !slices.Contains(locales, language.MustParse(code)) {
			locales = append(locales, language.MustParse(code))
		}
	}
	projectForms = ""
	if len(locales) == 2 {
		projectForms = project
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
	publicationFont.use(&style)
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

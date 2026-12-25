// Command hero draws the animated banners of the README, one for each theme, and
// the social preview image. The words are outlines, because a browser cannot load
// a font for an image and each highlight must fit its word. Run it from the
// repository root.
package main

import (
	"bytes"
	"fmt"
	"log"
	"os"
	"strings"
	"text/template"

	"github.com/go-text/typesetting/di"
	"github.com/go-text/typesetting/font"
	"github.com/go-text/typesetting/font/opentype"
	"github.com/go-text/typesetting/language"
	"github.com/go-text/typesetting/shaping"
	"golang.org/x/image/math/fixed"
)

// The colours of the panel come from internal/desktop/palette.go.
type look struct {
	Name                                string
	Top, Bottom, Edge                   string // Banner.
	Glint, Title, Text                  string
	Paper, Raised, Line, Ink            string // Panel and button.
	Candidate, CutWash, Struck, Wand    string
	Presenters                          [2]string
	Tile, TileEdge, Green, Teal, Violet string // Icon.
	Lilac, Playhead                     string
}

var looks = []look{
	{
		Name: "dark", Top: "#1c1c1c", Bottom: "#141414", Edge: "#2c2c2c",
		Glint: "#ffd166", Title: "#f5f5f5", Text: "#d4d4d4",
		Paper: "#1e1e2e", Raised: "#313244", Line: "#45475a", Ink: "#cdd6f4",
		Candidate: "#74c7ec", CutWash: "#53394c", Struck: "#a6adc8", Wand: "#f9e2af",
		Presenters: [2]string{"#94e2d5", "#fab387"},
		Tile:       "#0E2429", TileEdge: "#265054", Green: "#4BE4BD", Teal: "#30A28F", Violet: "#865CDC",
		Lilac: "#B299FF", Playhead: "#FFB678",
	},
	{
		Name: "light", Top: "#ffffff", Bottom: "#fafafa", Edge: "#e5e7eb",
		Glint: "#f0a800", Title: "#141414", Text: "#374151",
		Paper: "#eff1f5", Raised: "#ccd0da", Line: "#bcc0cc", Ink: "#4c4f69",
		Candidate: "#02709c", CutWash: "#e7b8c6", Struck: "#4e5161", Wand: "#ba7618",
		Presenters: [2]string{"#12747a", "#b44607"},
		Tile:       "#E2F5F0", TileEdge: "#9BCFC6", Green: "#007964", Teal: "#39A992", Violet: "#997AD9",
		Lilac: "#7044BA", Playhead: "#C14D1D",
	},
}

// The script. Square brackets hold the hesitations, so the banner reads as two
// clean sentences once Magic Edit has cut them.
var script = []struct{ Presenter, Words string }{
	{"Alan", "[Um,] Jive Studio finds the [uh,] hesitations in your [you know,] podcast."},
	{"Mark", "Hit Magic Edit and [er,] playback skips straight over them."},
}

const (
	loop  = 13.0 // Seconds.
	mark  = 0.7  // Studio marks the hesitations.
	press = 2.6  // Magic Edit cuts them.
	play  = 3.8  // The first word.
	size  = 17.5 // Pixels.
	left  = 112.0
)

type word struct {
	Path        string
	X, Y, Width float64
	From, To    float64 // Percent of the loop.
	Cut         bool
	Presenter   int
}

type face struct{ *font.Face }

func open(path string, weight float32) face {
	b, err := os.ReadFile(path)
	if err != nil {
		log.Fatal(err)
	}
	f, err := font.ParseTTF(bytes.NewReader(b))
	if err != nil {
		log.Fatal(err)
	}
	f.SetVariations([]font.Variation{{Tag: opentype.MustNewTag("wght"), Value: weight}})
	return face{f}
}

// outline calls add for each part of a text that starts at the origin. It returns
// the width of the text.
func (f face) outline(text string, size float64, add func(op byte, points []float64)) float64 {
	runes := []rune(text)
	const em = 1000
	out := (&shaping.HarfbuzzShaper{}).Shape(shaping.Input{
		Text: runes, RunEnd: len(runes), Direction: di.DirectionLTR, Face: f.Face,
		Size: fixed.I(em), Script: language.Latin, Language: language.NewLanguage("en"),
	})
	unit := size / float64(f.Upem())
	x := 0.0
	for _, g := range out.Glyphs {
		outline, ok := f.GlyphDataOutline(g.GlyphID)
		if !ok {
			log.Fatalf("no outline in %q", text)
		}
		open := false
		for _, s := range outline.Segments {
			if s.Op == opentype.SegmentOpMoveTo && open {
				add('Z', nil)
			}
			open = true
			var points []float64
			for _, p := range s.ArgsSlice() {
				points = append(points, x+float64(p.X)*unit, -float64(p.Y)*unit)
			}
			add("MLQC"[s.Op], points)
		}
		if open {
			add('Z', nil)
		}
		x += float64(g.Advance) / 64 / em * size
	}
	return x
}

// draw returns the outline as an SVG path, and the width.
func (f face) draw(text string, size float64) (string, float64) {
	var b strings.Builder
	width := f.outline(text, size, func(op byte, points []float64) {
		b.WriteByte(op)
		for i := 0; i < len(points); i += 2 {
			if i > 0 {
				b.WriteByte(' ')
			}
			fmt.Fprintf(&b, "%.2f %.2f", points[i], points[i+1])
		}
	})
	return b.String(), width
}

// split separates the script into words. A hesitation stays whole.
func split(s string) []string {
	var out []string
	for s = strings.TrimSpace(s); s != ""; s = strings.TrimSpace(s) {
		end := strings.IndexByte(s, ' ')
		if s[0] == '[' {
			end = strings.IndexByte(s, ']') + 1
		}
		if end < 0 {
			end = len(s)
		}
		out, s = append(out, s[:end]), s[end:]
	}
	return out
}

func main() {
	regular := open("internal/desktop/fonts/WorkSans.ttf", 400)
	bold := open("internal/desktop/fonts/WorkSans.ttf", 650)
	_, space := regular.draw(" ", size)

	var words []word
	var names []word
	now := play
	for i, line := range script {
		y := 160 + float64(i)*34
		path, width := bold.draw(line.Presenter, 15.5)
		names = append(names, word{Path: path, X: 56, Y: y, Width: width, Presenter: i})
		x := left
		for _, text := range split(line.Words) {
			w := word{X: x, Y: y, Presenter: i, Cut: text[0] == '['}
			text = strings.Trim(text, "[]")
			w.Path, w.Width = regular.draw(text, size)
			if !w.Cut {
				w.From = 100 * now / loop
				now += 0.16 + 0.04*float64(len(text))
				w.To = 100 * now / loop
			}
			words = append(words, w)
			x += w.Width + space
		}
		if x > 796 {
			log.Fatalf("line %d is too wide: %.0f", i+1, x)
		}
	}
	if now > loop-1.5 {
		log.Fatalf("the script ends at %.1f s", now)
	}
	label, _ := bold.draw("Magic Edit", 14)

	t := template.Must(template.New("hero").Funcs(template.FuncMap{
		"at":  func(seconds float64) string { return fmt.Sprintf("%.2f%%", 100*seconds/loop) },
		"n":   func(v float64) string { return fmt.Sprintf("%.1f", v) },
		"pc":  func(v float64) string { return fmt.Sprintf("%.2f%%", v) },
		"add": func(a, b float64) float64 { return a + b },
	}).Parse(banner))
	for _, l := range looks {
		var b bytes.Buffer
		if err := t.Execute(&b, map[string]any{
			"L": l, "Words": words, "Names": names, "Label": label,
			"Loop": loop, "Mark": mark, "Press": press,
		}); err != nil {
			log.Fatal(err)
		}
		if err := os.WriteFile("pages/hero-"+l.Name+".svg", b.Bytes(), 0o644); err != nil {
			log.Fatal(err)
		}
	}
	if err := preview(looks[0]); err != nil {
		log.Fatal(err)
	}
}

const banner = `<svg xmlns="http://www.w3.org/2000/svg" width="840" height="248" viewBox="0 0 840 248"
     role="img" aria-labelledby="title description">
  <title id="title">Jive Studio</title>
  <desc id="description">A transcript-based audio editor for multi-presenter podcasts. Magic Edit cuts the hesitations from a transcript, and playback skips over them.</desc>
  <!-- Made by tools/hero. Change that program, not this file. -->
  <defs>
    <linearGradient id="background" x2="100%" y2="100%">
      <stop stop-color="{{.L.Top}}"/>
      <stop offset="1" stop-color="{{.L.Bottom}}"/>
    </linearGradient>
    <linearGradient id="accent">
      <stop stop-color="#feb81e" stop-opacity="0"/>
      <stop offset=".08" stop-color="#feb81e"/>
      <stop offset=".92" stop-color="#feb81e"/>
      <stop offset="1" stop-color="#feb81e" stop-opacity="0"/>
    </linearGradient>
    <clipPath id="frame"><rect x=".5" y=".5" width="839" height="247" rx="14"/></clipPath>
{{- range $i, $w := .Words}}
    <path id="w{{$i}}" d="{{$w.Path}}"/>
{{- end}}
  </defs>
  <style>
    /* Without animation, show the finished edit. */
    .mark, .say { opacity: 0; }
    .button { transform-box: fill-box; transform-origin: center; }
    @media (prefers-reduced-motion: no-preference) {
      .mark { animation: mark {{.Loop}}s linear infinite; }
      .cut { animation: cut {{.Loop}}s linear infinite; }
      .button { animation: press {{.Loop}}s ease-out infinite; }
      .flash { animation: flash {{.Loop}}s ease-out infinite; }
      .say { animation: {{.Loop}}s step-end infinite; }
{{- range $i, $w := .Words}}{{if not $w.Cut}}
      .s{{$i}} { animation-name: s{{$i}}; }
{{- end}}{{end}}
    }
    @keyframes mark { 0%, {{at .Mark}} { opacity: 0; } {{at (add .Mark 0.3)}}, {{at (add .Press 0.2)}} { opacity: 1; } {{at (add .Press 0.4)}}, 100% { opacity: 0; } }
    @keyframes cut { 0%, {{at .Press}} { opacity: 0; } {{at (add .Press 0.2)}}, {{at (add .Loop -0.4)}} { opacity: 1; } 100% { opacity: 0; } }
    @keyframes press { 0%, {{at (add .Press -0.15)}} { transform: scale(1); } {{at .Press}} { transform: scale(.92); } {{at (add .Press 0.3)}}, 100% { transform: scale(1); } }
    @keyframes flash { 0%, {{at (add .Press -0.05)}} { opacity: 0; } {{at .Press}} { opacity: 1; } {{at (add .Press 0.9)}}, 100% { opacity: 0; } }
{{- range $i, $w := .Words}}{{if not $w.Cut}}
    @keyframes s{{$i}} { 0% { opacity: 0; } {{pc $w.From}} { opacity: 1; } {{pc $w.To}}, 100% { opacity: 0; } }
{{- end}}{{end}}
  </style>
  <g clip-path="url(#frame)">
    <rect width="840" height="248" fill="url(#background)"/>
    <rect width="840" height="3" fill="url(#accent)" opacity=".75"/>
    <g transform="translate(36 34) scale(1.125)">
      <rect x="2" y="2" width="60" height="60" rx="14" fill="{{.L.Tile}}" stroke="{{.L.TileEdge}}" stroke-width="1.5"/>
      <path d="M12.5 16H31v8H12.5a2.5 2.5 0 0 1-2.5-2.5v-3a2.5 2.5 0 0 1 2.5-2.5Z" fill="{{.L.Green}}"/>
      <path d="M39 16h8.5a2.5 2.5 0 0 1 2.5 2.5v3a2.5 2.5 0 0 1-2.5 2.5H39Z" fill="{{.L.Teal}}"/>
      <path d="M20.5 29H31v8H20.5a2.5 2.5 0 0 1-2.5-2.5v-3a2.5 2.5 0 0 1 2.5-2.5Z" fill="{{.L.Violet}}"/>
      <path d="M39 29h12.5a2.5 2.5 0 0 1 2.5 2.5v3a2.5 2.5 0 0 1-2.5 2.5H39Z" fill="{{.L.Lilac}}"/>
      <rect x="10" y="42" width="11" height="8" rx="2.5" fill="{{.L.Teal}}"/>
      <path d="M26.5 42H31v8h-4.5a2.5 2.5 0 0 1-2.5-2.5v-3a2.5 2.5 0 0 1 2.5-2.5ZM39 42h6.5a2.5 2.5 0 0 1 2.5 2.5v3a2.5 2.5 0 0 1-2.5 2.5H39Z" fill="{{.L.Green}}"/>
      <path d="M35 16v36" stroke="{{.L.Playhead}}" stroke-width="3.5" stroke-linecap="round"/>
      <path d="M29 11.3a2 2 0 0 1 2-2h8a2 2 0 0 1 2 2v1.2l-6 6-6-6Z" fill="{{.L.Playhead}}"/>
    </g>
    <g font-family="Work Sans, -apple-system, BlinkMacSystemFont, Segoe UI, Roboto, sans-serif">
      <text x="128" y="64" font-size="30" font-weight="700" letter-spacing="-.6" fill="{{.L.Title}}">Jive Studio</text>
      <text x="128" y="92" font-size="15.5" fill="{{.L.Text}}">A transcript-based audio editor for multi-presenter podcasts.</text>
    </g>
    <g class="button">
      <rect x="678" y="54" width="126" height="36" rx="8" fill="{{.L.Raised}}" stroke="{{.L.Line}}"/>
      <rect class="flash" x="678" y="54" width="126" height="36" rx="8" fill="{{.L.Wand}}" fill-opacity=".25" stroke="{{.L.Wand}}" stroke-width="1.5" opacity="0"/>
      <g stroke="{{.L.Wand}}" stroke-width="2" stroke-linecap="round" fill="none">
        <path d="M692 80l9-9"/>
        <path d="M704.500 62.500v5M702 65h5M694.500 64v3M693 65.500h3M707 74v3M705.500 75.500h3" stroke-width="1.600"/>
      </g>
      <path transform="translate(716 77)" d="{{.Label}}" fill="{{.L.Ink}}"/>
    </g>
    <rect x="36" y="126" width="768" height="86" rx="10" fill="{{.L.Paper}}" stroke="{{.L.Line}}" stroke-opacity=".6"/>
{{- range .Names}}
    <path transform="translate({{n .X}} {{n .Y}})" d="{{.Path}}" fill="{{index $.L.Presenters .Presenter}}"/>
{{- end}}
{{- range $i, $w := .Words}}
    <g transform="translate({{n $w.X}} {{n $w.Y}})">
      <use href="#w{{$i}}" fill="{{$.L.Ink}}"/>
{{- if $w.Cut}}
      <g class="mark">
        <rect y="-18" width="{{n $w.Width}}" height="26" fill="{{$.L.Paper}}"/>
        <use href="#w{{$i}}" fill="{{$.L.Candidate}}"/>
        <path d="M0 3.500H{{n $w.Width}}" stroke="{{$.L.Candidate}}" stroke-width="1.500"/>
      </g>
      <g class="cut">
        <rect y="-18" width="{{n $w.Width}}" height="26" fill="{{$.L.CutWash}}"/>
        <use href="#w{{$i}}" fill="{{$.L.Struck}}"/>
        <path d="M0 -5H{{n $w.Width}}" stroke="{{$.L.Struck}}" stroke-width="1.500"/>
      </g>
{{- else}}
      <g class="say s{{$i}}">
        <rect y="-18" width="{{n $w.Width}}" height="26" fill="{{index $.L.Presenters $w.Presenter}}"/>
        <use href="#w{{$i}}" fill="{{$.L.Paper}}"/>
      </g>
{{- end}}
    </g>
{{- end}}
  </g>
  <rect x=".5" y=".5" width="839" height="247" rx="14" fill="none" stroke="{{.L.Edge}}"/>
</svg>
`

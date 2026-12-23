package desktop

import (
	"image/color"
	"math"

	"github.com/hajimehoshi/ebiten/v2"
)

// A tone is one accent in the three forms Studio draws it.
type tone struct {
	fill color.RGBA // Graphics and button tints.
	text color.RGBA // Small text on paper or chrome.
	wash color.RGBA // Shading behind ink, such as a selection.
}

// Every colour Studio chooses for itself. Guigui colours its own widgets.
type palette struct {
	paper, chrome color.RGBA // Workspace. Top bar, waveforms and side panels.
	raised, line  color.RGBA // Hover. Dividers and tracks.
	ink, subtle   color.RGBA
	struck        color.RGBA // Cut words, on the wash of end.
	accent        tone       // The primary action, success and corrected text.
	sync, start   tone
	end, music    tone
	warning       tone // Muted words and review markers too.
	candidate     tone
	presenters    [6]tone // By track order. A presenter colour only ever means a person.
	stops         [3]color.RGBA
}

// One gradient for every export pass and spectrum, from 0 to 1.
func (p *palette) gradient(v float64) color.RGBA {
	v = 2 * max(0, min(1, v))
	i := min(1, int(v))
	return blend(p.stops[i], p.stops[i+1], v-float64(i))
}

func (p *palette) presenter(track int) tone {
	return p.presenters[track%len(p.presenters)]
}

// The official Catppuccin colours, named beside each role. The candidate
// is the cyan furthest from both Teal and Blue in each flavour.
var (
	mocha = catppuccin(palette{
		paper:     rgb(0x1e1e2e),             // Base
		chrome:    rgb(0x181825),             // Mantle
		raised:    rgb(0x313244),             // Surface 0
		line:      rgb(0x45475a),             // Surface 1
		ink:       rgb(0xcdd6f4),             // Text
		subtle:    rgb(0xa6adc8),             // Subtext 0
		accent:    tone{fill: rgb(0xa6e3a1)}, // Green
		sync:      tone{fill: rgb(0x89b4fa)}, // Blue
		start:     tone{fill: rgb(0xa6e3a1)}, // Green
		end:       tone{fill: rgb(0xf38ba8)}, // Red
		music:     tone{fill: rgb(0xf5c2e7)}, // Pink
		warning:   tone{fill: rgb(0xf9e2af)}, // Yellow
		candidate: tone{fill: rgb(0x74c7ec)}, // Sapphire
		presenters: [6]tone{
			{fill: rgb(0x94e2d5)}, // Teal
			{fill: rgb(0xfab387)}, // Peach
			{fill: rgb(0xcba6f7)}, // Mauve
			{fill: rgb(0xf5e0dc)}, // Rosewater
			{fill: rgb(0xb4befe)}, // Lavender
			{fill: rgb(0xeba0ac)}, // Maroon, last because it is close to end
		},
		stops: [3]color.RGBA{rgb(0xcba6f7), rgb(0xf5c2e7), rgb(0xfab387)}, // Mauve, Pink, Peach
	})
	latte = catppuccin(palette{
		paper:     rgb(0xeff1f5),
		chrome:    rgb(0xe6e9ef),
		raised:    rgb(0xccd0da),
		line:      rgb(0xbcc0cc),
		ink:       rgb(0x4c4f69),
		subtle:    rgb(0x6c6f85),
		accent:    tone{fill: rgb(0x40a02b)},
		sync:      tone{fill: rgb(0x1e66f5)},
		start:     tone{fill: rgb(0x40a02b)},
		end:       tone{fill: rgb(0xd20f39)},
		music:     tone{fill: rgb(0xea76cb)},
		warning:   tone{fill: rgb(0xdf8e1d)},
		candidate: tone{fill: rgb(0x04a5e5)}, // Sky
		presenters: [6]tone{
			{fill: rgb(0x179299)},
			{fill: rgb(0xfe640b)},
			{fill: rgb(0x8839ef)},
			{fill: rgb(0xdc8a78)},
			{fill: rgb(0x7287fd)},
			{fill: rgb(0xe64553)},
		},
		stops: [3]color.RGBA{rgb(0x8839ef), rgb(0xea76cb), rgb(0xfe640b)},
	})
	theme = &mocha
)

// Guigui rebuilds and redraws the whole tree when the colour mode changes.
// The root widget calls this before any other widget reads the palette.
func usePalette(mode ebiten.ColorMode) {
	theme = &mocha
	if mode == ebiten.ColorModeLight {
		theme = &latte
	}
}

// Many Latte accents are too pale to read on a light background. Derive
// every shade the same way: darken the official colour until graphics
// reach 3:1 and small text reaches 4.5:1 against chrome, the darker of
// the two backgrounds. Mocha's accents already pass, so they stay official.
func catppuccin(p palette) palette {
	p.subtle = darken(p.subtle, p.chrome, 4.5)
	tones := []*tone{&p.accent, &p.sync, &p.start, &p.end, &p.music, &p.warning, &p.candidate}
	for i := range p.presenters {
		tones = append(tones, &p.presenters[i])
	}
	for _, t := range tones {
		official := t.fill
		t.fill = darken(official, p.chrome, 3)
		t.text = darken(official, p.chrome, 4.5)
		// Ink keeps 4.5:1 on a quarter of any accent in either flavour.
		t.wash = blend(p.paper, official, 0.25)
	}
	p.struck = darken(p.subtle, p.end.wash, 4.5)
	// A progress bar lies on its track, not on chrome.
	for i, stop := range p.stops {
		p.stops[i] = darken(stop, p.line, 3)
	}
	return p
}

func rgb(n uint32) color.RGBA {
	return color.RGBA{byte(n >> 16 & 255), byte(n >> 8 & 255), byte(n & 255), 255}
}

func blend(a, b color.RGBA, f float64) color.RGBA {
	mix := func(a, b uint8) uint8 { return uint8(float64(a)*(1-f) + float64(b)*f) }
	return color.RGBA{mix(a.R, b.R), mix(a.G, b.G), mix(a.B, b.B), 255}
}

func luminance(c color.RGBA) float64 {
	linear := func(v uint8) float64 {
		if s := float64(v) / 255; s > 0.04045 {
			return math.Pow((s+0.055)/1.055, 2.4)
		}
		return float64(v) / 255 / 12.92
	}
	return 0.2126*linear(c.R) + 0.7152*linear(c.G) + 0.0722*linear(c.B)
}

// The WCAG 2 contrast ratio between two opaque colours.
func contrast(a, b color.RGBA) float64 {
	hi, lo := luminance(a), luminance(b)
	if hi < lo {
		hi, lo = lo, hi
	}
	return (hi + 0.05) / (lo + 0.05)
}

// Scaling all three channels alike keeps the hue and saturation. A colour
// lighter than its background is left alone, because darkening cannot help.
func darken(c, on color.RGBA, ratio float64) color.RGBA {
	out := c
	for k := 1; k < 255 && luminance(c) < luminance(on) && contrast(out, on) < ratio; k++ {
		out = blend(c, rgb(0), float64(k)/255)
	}
	return out
}

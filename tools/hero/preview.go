package main

import (
	"bytes"
	"fmt"
	"image"
	"image/color"
	"image/draw"
	"image/png"
	"log"
	"os"
	"strings"

	scale "golang.org/x/image/draw"
	"golang.org/x/image/vector"
)

// The line of the social preview. Square brackets hold the hesitations, and
// asterisks hold the word that Studio plays. Sites show the image about 500
// pixels wide, so keep the line short and the letters large.
var headline = []string{"[Um,] edit your [uh,]", "podcast by [you know,]", "*reading* it."}

type canvas struct{ *image.RGBA }

func hex(s string) color.RGBA {
	c := color.RGBA{A: 255}
	if _, err := fmt.Sscanf(s, "#%02x%02x%02x", &c.R, &c.G, &c.B); err != nil {
		log.Fatal(err)
	}
	return c
}

func (c canvas) box(x, y, w, h float64, ink string) {
	r := c.pen()
	r.MoveTo(float32(x), float32(y))
	r.LineTo(float32(x+w), float32(y))
	r.LineTo(float32(x+w), float32(y+h))
	r.LineTo(float32(x), float32(y+h))
	r.ClosePath()
	c.ink(r, ink)
}

func (c canvas) pen() *vector.Rasterizer {
	return vector.NewRasterizer(c.Rect.Dx(), c.Rect.Dy())
}

func (c canvas) ink(r *vector.Rasterizer, ink string) {
	r.Draw(c, c.Rect, image.NewUniform(hex(ink)), image.Point{})
}

// text draws a line that starts at x on the baseline y.
func (c canvas) text(f face, s string, size, x, y float64, ink string) {
	r := c.pen()
	f.outline(s, size, func(op byte, points []float64) {
		var p [6]float32
		for i, v := range points {
			p[i] = float32(v + []float64{x, y}[i%2])
		}
		switch op {
		case 'M':
			r.MoveTo(p[0], p[1])
		case 'L':
			r.LineTo(p[0], p[1])
		case 'Q':
			r.QuadTo(p[0], p[1], p[2], p[3])
		case 'C':
			r.CubeTo(p[0], p[1], p[2], p[3], p[4], p[5])
		case 'Z':
			r.ClosePath()
		}
	})
	c.ink(r, ink)
}

func (f face) width(s string, size float64) float64 {
	return f.outline(s, size, func(byte, []float64) {})
}

// preview writes the image that sites show beside a link to the project.
func preview(l look) error {
	const (
		width, height = 1280, 640
		margin        = 80.0
		size, pitch   = 96.0, 116.0
	)
	regular := open("internal/desktop/fonts/WorkSans.ttf", 400)
	medium := open("internal/desktop/fonts/WorkSans.ttf", 500)
	bold := open("internal/desktop/fonts/WorkSans.ttf", 700)
	mono := open("internal/desktop/fonts/FiraCode.ttf", 500)

	c := canvas{image.NewRGBA(image.Rect(0, 0, width, height))}
	draw.Draw(c, c.Rect, image.NewUniform(hex(l.Bottom)), image.Point{}, draw.Src)
	c.box(0, 0, width, 8, "#feb81e")

	file, err := os.Open("internal/desktop/icons/jive-studio.png")
	if err != nil {
		return err
	}
	defer file.Close()
	icon, err := png.Decode(file)
	if err != nil {
		return err
	}
	scale.CatmullRom.Scale(c, image.Rect(76, 42, 168, 134), icon, icon.Bounds(), draw.Over, nil)
	c.text(bold, "Jive Studio", 50, 190, 105, l.Title)
	const address = "linuxmatters.sh/jive/studio"
	c.text(mono, address, 24, width-margin-mono.width(address, 24), 97, "#9ca3af")

	space := medium.width(" ", size)
	for i, line := range headline {
		x, y := margin, 260+float64(i)*pitch
		for _, s := range split(line) {
			ink, wash := l.Ink, ""
			switch s[0] {
			case '[':
				ink, wash = l.Struck, l.CutWash
			case '*':
				ink, wash = l.Paper, l.Presenters[0]
			}
			text := strings.Trim(s, "[]*")
			w := medium.width(text, size)
			if wash != "" {
				c.box(x-8, y-0.84*size, w+16, 1.12*size, wash)
			}
			c.text(medium, text, size, x, y, ink)
			if s[0] == '[' {
				c.box(x-8, y-0.31*size, w+16, 7, l.Struck)
			}
			x += w + space
		}
	}
	c.text(regular, "A transcript-based audio editor for multi-presenter podcasts.", 34, margin, 590, l.Text)

	var b bytes.Buffer
	if err := (&png.Encoder{CompressionLevel: png.BestCompression}).Encode(&b, c); err != nil {
		return err
	}
	return os.WriteFile("pages/og.png", b.Bytes(), 0o644)
}

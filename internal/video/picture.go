// Package video draws the programme thumbnail, moving preview and MP4.
package video

import (
	"bytes"
	"embed"
	"fmt"
	"image"
	"image/color"
	"image/png"
	"math"
	"strconv"
	"strings"

	"github.com/golang/freetype/truetype"
	"golang.org/x/image/draw"
	"golang.org/x/image/font"
	"golang.org/x/image/font/opentype"
	"golang.org/x/image/font/sfnt"
	"golang.org/x/image/math/f64"
	"golang.org/x/image/math/fixed"

	"github.com/linuxmatters/jive-studio/internal/language"
	"github.com/linuxmatters/jive-studio/internal/locale"
	"github.com/nicksnyder/go-i18n/v2/i18n"
)

//go:embed assets
var assets embed.FS

const (
	width      = 1280
	height     = 720
	margin     = 30
	barWidth   = 12
	barGap     = 8
	gap        = 100
	maxHeight  = (height - gap) / 2
	lineHeight = 4
)

// Episode selects the text and artwork for both pictures.
type Episode struct {
	Title                           string
	Language                        string // Of the title, to break it and to choose the form of a character.
	Number                          int
	Background, ThumbnailBackground []byte
	Regular, Bold                   []byte
	TextColour, BarColour           string
}

// Lettering is the font that a profile without its own one uses.
func Lettering(bold bool) []byte {
	name := "assets/Poppins-Regular.ttf"
	if bold {
		name = "assets/Poppins-Bold.ttf"
	}
	data, err := assets.ReadFile(name)
	if err != nil {
		panic(err)
	}
	return data
}

type faceAt func(float64, font.Hinting) (font.Face, error)

// Retain the original rasteriser for the bundled Poppins fonts. Only
// parse producer-supplied fonts with the same reader used on import.
func typefaceFor(typeface string, custom []byte) (faceAt, func(rune) bool, error) {
	if len(custom) != 0 {
		tf, err := opentype.Parse(custom)
		if err != nil {
			return nil, nil, err
		}
		var buffer sfnt.Buffer
		has := func(r rune) bool {
			i, err := tf.GlyphIndex(&buffer, r)
			return err == nil && i != 0
		}
		return func(size float64, hint font.Hinting) (font.Face, error) {
			return opentype.NewFace(tf, &opentype.FaceOptions{Size: size, DPI: 72, Hinting: hint})
		}, has, nil
	}
	data, err := assets.ReadFile("assets/Poppins-" + typeface + ".ttf")
	if err != nil {
		return nil, nil, err
	}
	tf, err := truetype.Parse(data)
	if err != nil {
		return nil, nil, err
	}
	return func(size float64, hint font.Hinting) (font.Face, error) {
		return truetype.NewFace(tf, &truetype.Options{Size: size, Hinting: hint}), nil
	}, func(r rune) bool { return tf.Index(r) != 0 }, nil
}

func (e Episode) canvas(background, typeface string, scaler draw.Scaler) (*image.RGBA, faceAt, error) {
	raw, custom, weight := e.Background, e.Regular, float32(400)
	if background == "thumb" {
		raw, custom, weight = e.ThumbnailBackground, e.Bold, 700
	}
	face, has, err := typefaceFor(typeface, custom)
	if err != nil {
		return nil, nil, err
	}
	face = complete(face, has, e.Title, e.Language, weight)
	img := image.NewRGBA(image.Rect(0, 0, width, height))
	if len(raw) == 0 {
		draw.Draw(img, img.Bounds(), image.Black, image.Point{}, draw.Src)
		return img, face, nil
	}
	bg, err := png.Decode(bytes.NewReader(raw))
	if err != nil {
		return nil, nil, err
	}
	scaler.Scale(img, img.Bounds(), bg, bg.Bounds(), draw.Src, nil)
	return img, face, nil
}

func profileColour(value string) color.RGBA {
	rgb, err := strconv.ParseUint(strings.TrimPrefix(value, "#"), 16, 24)
	if err != nil {
		return color.RGBA{255, 255, 255, 255}
	}
	return color.RGBA{byte(rgb >> 16), byte(rgb >> 8 & 255), byte(rgb & 255), 255}
}

func (e Episode) ink() *image.Uniform {
	return image.NewUniform(profileColour(e.TextColour))
}

func measure(face font.Face, text string) (int, fixed.Rectangle26_6) {
	bounds, _ := font.BoundString(face, text)
	return (bounds.Max.X - bounds.Min.X).Ceil(), bounds
}

// Thumbnail returns the title-only image for the preview and PNG.
func (e Episode) Thumbnail() (*image.RGBA, error) {
	img, tf, err := e.canvas("thumb", "Bold", draw.BiLinear)
	if err != nil {
		return nil, err
	}
	line1, line2 := language.Halves(e.Language, e.Title)
	if line1 == "" {
		return img, nil
	}
	for size := 150; size > 0; size -= 2 {
		face, err := tf(float64(size), font.HintingNone)
		if err != nil {
			return nil, err
		}
		w1, b1 := measure(face, line1)
		w2, b2 := measure(face, line2)
		h1, h2 := (b1.Max.Y - b1.Min.Y).Ceil(), (b2.Max.Y - b2.Min.Y).Ceil()
		if max(w1, w2) > width-2*margin || margin+h1+size/2+h2 > height/2 {
			face.Close()
			continue
		}
		defer face.Close()

		spacing := int(face.Metrics().Height) / 128
		total := h1 + spacing + h2
		side := (max(w1, w2) + total) * 3 / 2
		layer := image.NewRGBA(image.Rect(0, 0, side, side))
		top := side/2 - total/2
		d := font.Drawer{Dst: layer, Src: e.ink(), Face: face}
		d.Dot = fixed.P((side-w1)/2, top-b1.Min.Y.Ceil())
		d.DrawString(line1)
		d.Dot = fixed.P((side-w2)/2, top+h1+spacing-b2.Min.Y.Ceil())
		d.DrawString(line2)

		// Align the top right of the first line to the margin after rotation.
		s, c := math.Sincos(-3 * math.Pi / 180)
		centre := float64(side) / 2
		rotated := image.NewRGBA(layer.Bounds())
		matrix := f64.Aff3{
			c, -s, centre - c*centre + s*centre,
			s, c, centre - s*centre - c*centre,
		}
		draw.BiLinear.Transform(rotated, matrix, layer, layer.Bounds(), draw.Over, nil)
		highest := s*float64(w1)/2 + c*(float64(top)-centre) + centre
		dest := image.Pt((width-side)/2, int(margin-highest))
		draw.Draw(img, rotated.Bounds().Add(dest), rotated, image.Point{}, draw.Over)
		return img, nil
	}
	return nil, locale.Error(i18n.Message{
		ID:          "title-too-long-for-thumbnail",
		Description: "The title of the episode does not fit in the picture.",
		Other:       "title too long for thumbnail",
	})
}

func (e Episode) backdrop() (*image.RGBA, error) {
	img, tf, err := e.canvas("bg", "Regular", draw.ApproxBiLinear)
	if err != nil {
		return nil, err
	}
	ink := e.ink()
	for _, y := range []int{maxHeight - lineHeight, height - maxHeight} {
		draw.Draw(img, image.Rect(barGap/2, y, width-barGap/2, y+lineHeight), ink, image.Point{}, draw.Src)
	}
	for size := 48; size > 0; size-- {
		face, err := tf(float64(size), font.HintingFull)
		if err != nil {
			return nil, err
		}
		d := font.Drawer{Dst: img, Src: ink, Face: face}
		if e.Number > 0 && size == 48 {
			number := fmt.Sprintf("%02d", e.Number)
			w, b := measure(face, number)
			d.Dot = fixed.P(width-w-margin, margin+(b.Max.Y-b.Min.Y).Ceil())
			d.DrawString(number)
		}
		w, b := measure(face, e.Title)
		if w <= width-2*margin {
			d.Dot = fixed.P((width-w)/2, height/2+(b.Max.Y-b.Min.Y).Ceil()/3)
			d.DrawString(e.Title)
			face.Close()
			return img, nil
		}
		face.Close()
	}
	return nil, locale.Error(i18n.Message{
		ID:          "title-too-long-for-video",
		Description: "The title of the episode does not fit in the picture.",
		Other:       "title too long for video",
	})
}

type picture struct {
	background, frame *image.RGBA
	gradient          [maxHeight][barWidth * 4]byte
	bars              []heights
}

// ArtworkPreview uses fixed levels so profile colours can be compared
// against the actual title and background without a recording.
func (e Episode) ArtworkPreview() (*image.RGBA, error) {
	bars := heights{
		182, 141, 224, 109, 161, 193, 131, 102, 90, 121, 96, 145, 73, 86, 58, 75,
		84, 63, 109, 75, 48, 64, 80, 42, 36, 55, 41, 61, 33, 26, 38, 20,
	}
	p, err := e.picture([]heights{bars})
	if err != nil {
		return nil, err
	}
	return p.draw(0), nil
}

func (e Episode) picture(bars []heights) (*picture, error) {
	bg, err := e.backdrop()
	if err != nil {
		return nil, err
	}
	p := &picture{background: bg, frame: image.NewRGBA(bg.Bounds()), bars: bars}
	barsColour := profileColour(e.BarColour)
	for i := range p.gradient {
		level := uint8((1 - float64(i)/maxHeight*0.5) * 255)
		scale := func(v byte) byte { return byte(float64(v) * (float64(level) / 255)) }
		r, g, b := scale(barsColour.R), scale(barsColour.G), scale(barsColour.B)
		for j := range barWidth {
			copy(p.gradient[i][j*4:], []byte{r, g, b, 255})
		}
	}
	return p, nil
}

func (p *picture) draw(n int) *image.RGBA {
	img := p.frame
	copy(img.Pix, p.background.Pix)
	for i, h := range p.bars[n] {
		x := width/2 + barGap/2 + i*(barWidth+barGap)
		// Mirror the same scanline on both sides of the title and centre.
		for dy := lineHeight; dy < int(h); dy++ {
			line := p.gradient[dy*maxHeight/int(h)][:]
			for _, y := range []int{maxHeight - 1 - dy, height - maxHeight + dy} {
				copy(img.Pix[img.PixOffset(x, y):], line)
				copy(img.Pix[img.PixOffset(width-x-barWidth, y):], line)
			}
		}
	}
	return img
}

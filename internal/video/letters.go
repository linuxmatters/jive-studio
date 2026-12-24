package video

import (
	"bytes"
	"image"
	"strings"
	"sync"
	"unicode"

	outline "github.com/go-text/typesetting/font"
	"github.com/go-text/typesetting/font/opentype"
	"golang.org/x/image/font"
	"golang.org/x/image/math/fixed"
	"golang.org/x/image/vector"

	"github.com/linuxmatters/jive-studio/internal/fonts"
)

// The readers for the video fonts cannot open Noto Sans CJK, or set the weight
// of a variable font.
func parseOutlines(data []byte) *outline.Font {
	face, err := outline.ParseTTF(bytes.NewReader(data))
	if err != nil {
		panic(err)
	}
	return face.Font
}

var (
	sans = sync.OnceValue(func() *outline.Font { return parseOutlines(fonts.Sans) })
	cjk  = map[string]func() *outline.Font{
		"ja": sync.OnceValue(func() *outline.Font { return parseOutlines(fonts.CJK("ja")) }),
		"ko": sync.OnceValue(func() *outline.Font { return parseOutlines(fonts.CJK("ko")) }),
		"zh": sync.OnceValue(func() *outline.Font { return parseOutlines(fonts.CJK("zh")) }),
	}
)

// complete adds the letters of text that a font lacks. When it lacks none, the
// font draws exactly as before.
func complete(primary faceAt, has func(rune) bool, text, language string, weight float32) faceAt {
	missing := strings.Map(func(r rune) rune {
		if has(r) || unicode.IsSpace(r) || unicode.IsControl(r) {
			return -1
		}
		return r
	}, text)
	if missing == "" {
		return primary
	}
	spare := []*outline.Font{sans()}
	if strings.ContainsFunc(missing, func(r rune) bool { _, ok := spare[0].NominalGlyph(r); return !ok }) {
		load := cjk[language]
		if load == nil {
			load = cjk["ja"]
		}
		spare = append(spare, load())
	}
	return func(size float64, hint font.Hinting) (font.Face, error) {
		face, err := primary(size, hint)
		if err != nil {
			return nil, err
		}
		l := &letters{Face: face, has: has, size: size}
		for _, f := range spare {
			of := outline.NewFace(f)
			of.SetVariations([]outline.Variation{{Tag: opentype.MustNewTag("wght"), Value: weight}})
			l.spare = append(l.spare, of)
		}
		return l, nil
	}
}

// Letters draws each letter with the first font that has it.
type letters struct {
	font.Face
	has   func(rune) bool
	size  float64
	spare []*outline.Face
}

func (l *letters) find(r rune) (*outline.Face, outline.GID, float32) {
	if !l.has(r) {
		for _, f := range l.spare {
			if gid, ok := f.NominalGlyph(r); ok {
				return f, gid, float32(l.size) / float32(f.Upem())
			}
		}
	}
	return nil, 0, 0
}

func toFixed(v float32) fixed.Int26_6 { return fixed.Int26_6(v * 64) }

func (l *letters) GlyphAdvance(r rune) (fixed.Int26_6, bool) {
	f, gid, scale := l.find(r)
	if f == nil {
		return l.Face.GlyphAdvance(r)
	}
	return toFixed(f.HorizontalAdvance(gid) * scale), true
}

func (l *letters) GlyphBounds(r rune) (fixed.Rectangle26_6, fixed.Int26_6, bool) {
	f, gid, scale := l.find(r)
	if f == nil {
		return l.Face.GlyphBounds(r)
	}
	box, _ := f.GlyphExtents(gid)
	return fixed.Rectangle26_6{
		Min: fixed.Point26_6{X: toFixed(box.XBearing * scale), Y: toFixed(-box.YBearing * scale)},
		Max: fixed.Point26_6{X: toFixed((box.XBearing + box.Width) * scale), Y: toFixed(-(box.YBearing + box.Height) * scale)},
	}, toFixed(f.HorizontalAdvance(gid) * scale), true
}

func (l *letters) Kern(a, b rune) fixed.Int26_6 {
	if l.has(a) && l.has(b) {
		return l.Face.Kern(a, b)
	}
	return 0
}

func (l *letters) Glyph(dot fixed.Point26_6, r rune) (image.Rectangle, image.Image, image.Point, fixed.Int26_6, bool) {
	f, gid, scale := l.find(r)
	if f == nil {
		return l.Face.Glyph(dot, r)
	}
	bounds, advance, _ := l.GlyphBounds(r)
	area := bounds.Add(dot)
	dst := image.Rect(area.Min.X.Floor(), area.Min.Y.Floor(), area.Max.X.Ceil(), area.Max.Y.Ceil())
	mask := image.NewAlpha(image.Rectangle{Max: dst.Size()})
	if shape, ok := f.GlyphDataOutline(gid); ok && !dst.Empty() {
		x0 := float32(dot.X)/64 - float32(dst.Min.X)
		y0 := float32(dot.Y)/64 - float32(dst.Min.Y)
		at := func(p opentype.SegmentPoint) (float32, float32) { return x0 + p.X*scale, y0 - p.Y*scale }
		z := vector.NewRasterizer(dst.Dx(), dst.Dy())
		for _, s := range shape.Segments {
			ax, ay := at(s.Args[0])
			bx, by := at(s.Args[1])
			cx, cy := at(s.Args[2])
			switch s.Op {
			case opentype.SegmentOpMoveTo:
				z.ClosePath()
				z.MoveTo(ax, ay)
			case opentype.SegmentOpLineTo:
				z.LineTo(ax, ay)
			case opentype.SegmentOpQuadTo:
				z.QuadTo(ax, ay, bx, by)
			case opentype.SegmentOpCubeTo:
				z.CubeTo(ax, ay, bx, by, cx, cy)
			}
		}
		z.ClosePath()
		z.Draw(mask, mask.Bounds(), image.Opaque, image.Point{})
	}
	return dst, mask, image.Point{}, advance, true
}

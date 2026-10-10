// Package contactimage renders the public contact address as SVG outlines, without text nodes.
package contactimage

import (
	"fmt"
	"strings"

	"golang.org/x/image/font"
	"golang.org/x/image/font/gofont/goregular"
	"golang.org/x/image/font/sfnt"
	"golang.org/x/image/math/fixed"
)

// Render produces a scalable image with no address in its markup or metadata.
func Render(address string) ([]byte, error) {
	f, err := sfnt.Parse(goregular.TTF)
	if err != nil {
		return nil, err
	}
	var buffer sfnt.Buffer
	var path strings.Builder
	x := fixed.I(2)
	const size = fixed.Int26_6(20 * 64)
	for _, char := range address {
		glyph, err := f.GlyphIndex(&buffer, char)
		if err != nil {
			return nil, err
		}
		segments, err := f.LoadGlyph(&buffer, glyph, size, nil)
		if err != nil {
			return nil, err
		}
		for _, segment := range segments {
			var op string
			var count int
			switch segment.Op {
			case sfnt.SegmentOpMoveTo:
				op, count = "M", 1
			case sfnt.SegmentOpLineTo:
				op, count = "L", 1
			case sfnt.SegmentOpQuadTo:
				op, count = "Q", 2
			case sfnt.SegmentOpCubeTo:
				op, count = "C", 3
			}
			path.WriteString(op)
			for _, point := range segment.Args[:count] {
				fmt.Fprintf(&path, "%.2f %.2f ", float64(point.X+x)/64, float64(point.Y)/64+23)
			}
		}
		advance, err := f.GlyphAdvance(&buffer, glyph, size, font.HintingNone)
		if err != nil {
			return nil, err
		}
		x += advance
	}
	width := (x + fixed.I(2)).Ceil()
	return []byte(fmt.Sprintf(`<svg xmlns="http://www.w3.org/2000/svg" viewBox="0 0 %d 30" width="%d" height="30"><path d="%s"/></svg>`, width, width, path.String())), nil
}

// Labels provides a spoken equivalent without an email-shaped string in public HTML.
func Labels(address string) map[string]string {
	return map[string]string{
		"fr": strings.NewReplacer("@", " arobase ", ".", " point ").Replace(address),
		"en": strings.NewReplacer("@", " at ", ".", " dot ").Replace(address),
	}
}

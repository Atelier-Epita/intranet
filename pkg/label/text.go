package label

import (
	"fmt"
	"html"
	"math"
	"strings"
	"sync"
	"unicode/utf8"

	"golang.org/x/image/font"
	"golang.org/x/image/font/gofont/goregular"
	"golang.org/x/image/font/sfnt"
	"golang.org/x/image/math/fixed"
)

var regular = sync.OnceValue(func() *sfnt.Font {
	f, err := sfnt.Parse(goregular.TTF)
	if err != nil {
		panic(err)
	} // Embedded, immutable font data.
	return f
})

func textWidth(text string, size float64) float64 {
	var buffer sfnt.Buffer
	var width fixed.Int26_6
	for _, r := range text {
		glyph, err := regular().GlyphIndex(&buffer, r)
		if err != nil {
			return float64(utf8.RuneCountInString(text)) * size
		}
		advance, err := regular().GlyphAdvance(&buffer, glyph, fixed.Int26_6(size*64), font.HintingNone)
		if err != nil {
			return float64(utf8.RuneCountInString(text)) * size
		}
		width += advance
	}
	return float64(width) / 64
}

// code never shortens the identifier. textLength also prevents font substitution from clipping it.
func code(b *strings.Builder, value string, x, y, width, maxSize float64, centered bool) {
	n := float64(max(1, utf8.RuneCountInString(value)))
	size := math.Min(maxSize, (width-4)/(n*0.62))
	if centered {
		x += (width - n*size*0.62) / 2
	}
	fmt.Fprintf(b, `<text data-part="code" x="%.2f" y="%.2f" font-family="monospace" font-weight="bold" font-size="%.2f" textLength="%.2f" lengthAdjust="spacingAndGlyphs">%s</text>`,
		x, y, size, n*size*0.62, html.EscapeString(value))
}

func paragraph(b *strings.Builder, value string, x, y, width, size float64, maxLines int) {
	for i, line := range wrap(value, width-4, size, maxLines) {
		fmt.Fprintf(b, `<text x="%.2f" y="%.2f" font-family="Arial,Helvetica,sans-serif" font-size="%.2f" textLength="%.2f" lengthAdjust="spacingAndGlyphs">%s</text>`,
			x, y+float64(i)*size*1.22, size, textWidth(line, size), html.EscapeString(line))
	}
}

// wrap uses measured glyph widths, splits long unbroken names and ellipsizes only the final line.
func wrap(value string, width, size float64, maxLines int) []string {
	runes := []rune(strings.Join(strings.Fields(value), " "))
	var out []string
	for len(runes) > 0 && len(out) < maxLines {
		n, space, used := 0, 0, 0.0
		for n < len(runes) {
			advance := textWidth(string(runes[n]), size)
			if used+advance > width {
				break
			}
			used += advance
			if runes[n] == ' ' {
				space = n
			}
			n++
		}
		if n == len(runes) {
			return append(out, string(runes))
		}
		if len(out) == maxLines-1 {
			for n > 0 && textWidth(string(runes[:n])+"…", size) > width {
				n--
			}
			return append(out, strings.TrimSpace(string(runes[:n]))+"…")
		}
		if space > 0 {
			n = space
		}
		n = max(1, n)
		out = append(out, strings.TrimSpace(string(runes[:n])))
		runes = []rune(strings.TrimSpace(string(runes[n:])))
	}
	return out
}

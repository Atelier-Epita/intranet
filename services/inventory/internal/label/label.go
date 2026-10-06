// Package label renders item labels: a QR code (URL of the item) and human readable text, as SVG.
package label

import (
	"fmt"
	"html"
	"strings"

	qrcode "github.com/skip2/go-qrcode"
)

// Content is what a label shows.
type Content struct {
	Code string // short code, e.g. "A-0001Z"
	Name string
	Site string
	URL  string // QR code payload
}

// Label size in SVG units (1 unit = 0.1 mm, 62 × 29 mm tape).
const (
	width  = 620
	height = 290
	margin = 15
	qrSize = height - 2*margin
)

// wrap splits s into at most n lines of max runes each, ellipsizing the rest.
func wrap(s string, max, n int) []string {
	var lines []string
	cur := ""
	for _, w := range strings.Fields(s) {
		switch {
		case cur == "":
			cur = w
		case len([]rune(cur))+1+len([]rune(w)) <= max:
			cur += " " + w
		default:
			lines, cur = append(lines, cur), w
		}
	}
	if cur != "" {
		lines = append(lines, cur)
	}
	for i, l := range lines {
		if r := []rune(l); len(r) > max {
			lines[i] = string(r[:max-1]) + "…"
		}
	}
	if len(lines) > n {
		r := []rune(lines[n-1])
		lines = append(lines[:n-1], string(r[:min(len(r), max-1)])+"…")
	}
	return lines
}

// SVG renders the label.
func SVG(c Content) ([]byte, error) {
	q, err := qrcode.New(c.URL, qrcode.Medium)
	if err != nil {
		return nil, fmt.Errorf("label: qr: %w", err)
	}
	q.DisableBorder = true
	bmp := q.Bitmap()
	n := len(bmp)
	var b strings.Builder
	fmt.Fprintf(&b, `<svg xmlns="http://www.w3.org/2000/svg" width="62mm" height="29mm" viewBox="0 0 %d %d">`, width, height)
	fmt.Fprintf(&b, `<title>%s</title><rect width="100%%" height="100%%" fill="#fff"/>`, html.EscapeString(c.Code))
	fmt.Fprintf(&b, `<g transform="translate(%d %d) scale(%.4f)" fill="#000" shape-rendering="crispEdges"><path d="`,
		margin, margin, float64(qrSize)/float64(n))
	for y, row := range bmp {
		for x, dark := range row {
			if dark {
				fmt.Fprintf(&b, "M%d %dh1v1h-1z", x, y)
			}
		}
	}
	b.WriteString(`"/></g>`)
	tx := qrSize + 2*margin + 10
	fmt.Fprintf(&b, `<text x="%d" y="80" font-family="monospace" font-size="56" font-weight="bold">%s</text>`,
		tx, html.EscapeString(c.Code))
	for i, line := range wrap(c.Name, 18, 3) {
		fmt.Fprintf(&b, `<text x="%d" y="%d" font-family="sans-serif" font-size="30">%s</text>`,
			tx, 140+i*36, html.EscapeString(line))
	}
	if c.Site != "" {
		fmt.Fprintf(&b, `<text x="%d" y="%d" font-family="sans-serif" font-size="22" fill="#444">%s</text>`,
			tx, height-margin-5, html.EscapeString(c.Site))
	}
	b.WriteString(`</svg>`)
	return []byte(b.String()), nil
}

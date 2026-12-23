// Package label renders physical stickers with a QR code, a complete short code and item details.
package label

import (
	"fmt"
	"html"
	"net/url"
	"strings"

	qrcode "github.com/skip2/go-qrcode"
)

// Content is the item data included when the selected label has space for it.
type Content struct {
	Template string
	Code     string
	Name     string
	Site     string
	URL      string
	Brand    string
	Model    string
	Category string
	Serial   string
	Location string
	// Checklist is only printed by the checklist template, in this order.
	Checklist []Check
}

// Check is one line of a checklist.
type Check struct {
	Text string
	// State is one of the State constants; anything else is drawn as StateTodo.
	State string
	// Level indents the line under the previous ones, 0 for the first level.
	Level int
}

// SVG renders a monochrome sticker at its actual millimetre dimensions.
func SVG(c Content) ([]byte, error) {
	t, err := Resolve(c.Template)
	if err != nil {
		return nil, err
	}
	q, err := qrcode.New(c.URL, qrcode.Medium)
	if err != nil {
		return nil, fmt.Errorf("label: qr: %w", err)
	}
	// Keep the standard four-module white quiet zone inside the allocated QR square.
	bitmap := q.Bitmap()
	module := float64(t.qrSize) / float64(len(bitmap))
	if module < 3 { // 0.3 mm: do not silently produce unreadable miniature QR codes.
		return nil, ErrQRTooDense
	}
	var b strings.Builder
	fmt.Fprintf(&b, `<svg xmlns="http://www.w3.org/2000/svg" width="%dmm" height="%dmm" viewBox="0 0 %d %d" data-template="%s" fill="#000">`,
		t.WidthMM, t.HeightMM, t.WidthMM*10, t.HeightMM*10, t.ID)
	fmt.Fprintf(&b, `<title>%s — %s</title><rect width="100%%" height="100%%" fill="#fff"/>`, html.EscapeString(c.Code), html.EscapeString(c.Name))
	fmt.Fprintf(&b, `<g data-part="qr" data-modules="%d" transform="translate(%d %d) scale(%.6f)" shape-rendering="crispEdges"><path d="`,
		len(bitmap), t.qrX, t.qrY, module)
	for y, row := range bitmap {
		for x, dark := range row {
			if dark {
				fmt.Fprintf(&b, "M%d %dh1v1h-1z", x, y)
			}
		}
	}
	b.WriteString(`"/></g>`)
	renderContent(&b, t.ID, c)
	b.WriteString(`</svg>`)
	return []byte(b.String()), nil
}

func renderContent(b *strings.Builder, template string, c Content) {
	switch template {
	case "mini":
		code(b, c.Code, 10, 190, 180, 24, true)
	case "small":
		code(b, c.Code, 210, 45, 180, 27, false)
		paragraph(b, c.Name, 210, 82, 180, 21, 2)
		logo(b, 210, 130, 125)
	case "medium":
		logo(b, 300, 15, 140)
		code(b, c.Code, 300, 132, 305, 45, false)
		paragraph(b, c.Name, 300, 177, 305, 25, 2)
		paragraph(b, joined(c.Site, c.Location), 300, 265, 305, 19, 1)
	case "large":
		logo(b, 470, 20, 225)
		paragraph(b, c.Name, 470, 181, 410, 30, 3)
		lines := []string{joined(c.Site, c.Category), joined(c.Brand, c.Model), c.Location}
		if c.Serial != "" {
			lines = append(lines, "S/N : "+c.Serial)
		}
		y := 305.0
		for _, line := range lines {
			if strings.TrimSpace(line) != "" {
				paragraph(b, line, 470, y, 410, 23, 1)
				y += 38
			}
		}
		code(b, c.Code, 20, 475, 400, 44, true)
		if u, err := url.Parse(c.URL); err == nil {
			paragraph(b, u.Host, 470, 475, 410, 20, 1)
		}
	case ChecklistTemplate:
		checklist(b, c)
	}
}

func joined(values ...string) string {
	var parts []string
	for _, value := range values {
		if v := strings.TrimSpace(value); v != "" {
			parts = append(parts, v)
		}
	}
	return strings.Join(parts, " · ")
}

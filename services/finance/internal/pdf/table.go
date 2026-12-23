package pdf

import (
	"strings"

	"github.com/Atelier-Epita/intranet/services/finance/internal/layout"
	"github.com/Atelier-Epita/intranet/services/finance/internal/money"
)

// columns of the lines table (widths in mm, total 180).
var columns = []struct {
	title string
	w     float64
	align string
}{
	{"Désignation", 74, "L"}, {"Qté", 18, "R"}, {"PU HT", 25, "R"}, {"Remise", 15, "R"},
	{"TVA", 15, "R"}, {"Total HT", 33, "R"},
}

const (
	lineHeight = 4.2
	textHeight = 3.4
	rowMargin  = 1.6
	indent     = 4.0 // per level of the tree
)

func (r *renderer) tableHeader() {
	f := r.f
	r.font("B", 8)
	f.SetFillColor(238, 238, 238)
	for i, c := range columns {
		ln := 0
		if i == len(columns)-1 {
			ln = 1
		}
		f.CellFormat(c.w, 6, c.title, "B", ln, c.align, true, 0, "")
	}
	r.font("", 8.5)
}

func (r *renderer) table() {
	r.tableHeader()
	// The numbers are only printed when something refers to them, in a column as wide as the longest.
	width := 0.0
	if r.layout.Numbered {
		for _, row := range append(append([]layout.Row{}, r.layout.Rows...), r.layout.Options...) {
			width = max(width, r.f.GetStringWidth(row.Number)+3)
		}
	}
	for _, row := range r.layout.Rows {
		r.row(row, width)
	}
	if len(r.layout.Options) == 0 {
		return
	}
	if r.ensure(20) { // the heading stays with its first line
		r.tableHeader()
	}
	r.font("B", 9)
	r.f.SetY(r.f.GetY() + 2)
	r.f.CellFormat(width+74, 6, "Options", "", 1, "L", false, 0, "")
	r.font("", 8.5)
	for _, row := range r.layout.Options {
		r.row(row, width)
	}
}

// row prints a line: its designation and texts in the first column, its amounts in the others.
func (r *renderer) row(row layout.Row, numbers float64) {
	f, l := r.f, row.Line
	left := numbers + indent*float64(row.Level)
	w := columns[0].w - left
	desc := f.SplitText(l.Description, w)
	var texts []string
	if len(row.Texts) > 0 {
		r.font("", 7.5)
		for _, t := range row.Texts {
			texts = append(texts, f.SplitText(t, w)...)
		}
		r.font("", 8.5)
	}

	qty := money.Quantity(l.Quantity)
	if l.Unit != "" {
		qty += " " + l.Unit
	}
	discount := ""
	if l.DiscountBP > 0 {
		discount = money.Rate(l.DiscountBP)
	}
	cells := []string{"", qty, money.EUR(l.UnitPriceCents), discount, money.Rate(l.VATRateBP), money.EUR(l.NetCents)}
	for {
		h := float64(max(1, len(desc)))*lineHeight + float64(len(texts))*textHeight + rowMargin
		if page := bottom - margin - 10; h <= page {
			if r.ensure(h) {
				r.tableHeader()
			}
			r.part(cells, desc, texts, left, h, row.Number)
			return
		}
		// Longer than a page: what fits on this one is printed first.
		if r.ensure(6 * lineHeight) {
			r.tableHeader()
		}
		room := bottom - f.GetY() - rowMargin
		n := min(len(desc), int(room/lineHeight))
		room -= float64(max(n, 1)) * lineHeight
		m := 0
		if n == len(desc) {
			m = min(len(texts), int(room/textHeight))
		}
		r.part(cells, desc[:n], texts[:m], left, bottom-f.GetY(), row.Number)
		desc, texts, cells, row.Number = desc[n:], texts[m:], make([]string, len(cells)), ""
	}
}

// part prints one page of a row, h millimetres high.
func (r *renderer) part(cells, desc, texts []string, left, h float64, number string) {
	f := r.f
	y := f.GetY()
	if number != "" && left > 0 {
		f.SetTextColor(110, 110, 110)
		f.SetXY(margin, y+0.8)
		f.CellFormat(left, lineHeight, number, "", 0, "L", false, 0, "")
		f.SetTextColor(0, 0, 0)
	}
	cells[0] = strings.Join(desc, "\n")
	x := margin
	for i, c := range columns {
		w := c.w
		if i == 0 {
			w -= left
			f.SetXY(x+left, y+0.8)
		} else {
			f.SetXY(x, y+0.8)
		}
		f.MultiCell(w, lineHeight, cells[i], "", c.align, false)
		x += c.w
	}
	if len(texts) > 0 {
		r.font("", 7.5)
		f.SetTextColor(90, 90, 90)
		f.SetXY(margin+left, y+0.8+float64(len(desc))*lineHeight)
		for _, t := range texts {
			f.SetX(margin + left)
			f.CellFormat(columns[0].w-left, textHeight, t, "", 2, "L", false, 0, "")
		}
		f.SetTextColor(0, 0, 0)
		r.font("", 8.5)
	}
	f.SetDrawColor(225, 225, 225)
	f.Line(margin, y+h, margin+width, y+h)
	f.SetY(y + h)
}

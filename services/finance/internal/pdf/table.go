package pdf

import (
	"strings"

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
	f := r.f
	r.tableHeader()
	const lh = 4.2
	for _, l := range r.d.Lines {
		desc := f.SplitText(l.Description, columns[0].w)
		h := float64(max(1, len(desc)))*lh + 1.6
		if r.ensure(h) {
			r.tableHeader()
		}
		y := f.GetY()
		qty := money.Quantity(l.Quantity)
		if l.Unit != "" {
			qty += " " + l.Unit
		}
		discount := ""
		if l.DiscountBP > 0 {
			discount = money.Rate(l.DiscountBP)
		}
		cells := []string{strings.Join(desc, "\n"), qty, money.EUR(l.UnitPriceCents), discount, money.Rate(l.VATRateBP), money.EUR(l.NetCents)}
		x := margin
		for i, c := range columns {
			f.SetXY(x, y+0.8)
			f.MultiCell(c.w, lh, cells[i], "", c.align, false)
			x += c.w
		}
		f.SetDrawColor(225, 225, 225)
		f.Line(margin, y+h, margin+width, y+h)
		f.SetY(y + h)
	}
}

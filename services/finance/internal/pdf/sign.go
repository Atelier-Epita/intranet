package pdf

import (
	"github.com/Atelier-Epita/intranet/pkg/signing"
	"github.com/Atelier-Epita/intranet/services/finance/internal/doc"
)

const (
	pageW = 210.0
	pageH = 297.0
	// signBlock is the height of the signature zones.
	signBlock = 48.0
)

// Zone is the place where one person signs.
type Zone struct {
	Label string
	Name  string
}

// RenderForSignature renders d with one signature zone per signer at its end, and returns the
// signers with the Documenso fields of their zone. At most two zones fit side by side.
func RenderForSignature(d doc.Document, zones ...Zone) ([]byte, []signing.Signer, error) {
	var signers []signing.Signer
	b, err := render(d, func(r *renderer) { signers = r.zones(zones) })
	return b, signers, err
}

func (r *renderer) zones(zones []Zone) []signing.Signer {
	f := r.f
	r.ensure(signBlock)
	f.Ln(4)
	top := f.GetY()
	page := f.PageNo()
	out := make([]signing.Signer, len(zones))
	const w = width/2 - 4
	for i, z := range zones {
		x := margin + float64(i)*width/2
		f.SetXY(x, top)
		r.font("B", 9)
		f.CellFormat(w, 5, z.Label, "", 2, "L", false, 0, "")
		r.font("", 8.5)
		f.CellFormat(w, 4.5, plain(z.Name), "", 2, "L", false, 0, "")
		box := top + 10.5
		f.SetDrawColor(160, 160, 160)
		f.Rect(x, box, w, 22, "D")
		f.Rect(x, box+23, w, 8, "D")
		out[i] = signing.Signer{Name: z.Name, Fields: []signing.Field{
			field(signing.FieldSignature, page, x+1, box+1, w-2, 20),
			field(signing.FieldDate, page, x+1, box+24, w-2, 6),
		}}
	}
	return out
}

// field converts millimetres to percents of the page.
func field(typ string, page int, x, y, w, h float64) signing.Field {
	return signing.Field{Type: typ, Page: page, X: x / pageW * 100, Y: y / pageH * 100, Width: w / pageW * 100, Height: h / pageH * 100}
}

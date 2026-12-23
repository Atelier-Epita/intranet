package agreement

import (
	"bytes"
	"context"
	"fmt"
	"io"
	"time"

	"github.com/go-pdf/fpdf"
	"github.com/pdfcpu/pdfcpu/pkg/api"
	"github.com/pdfcpu/pdfcpu/pkg/pdfcpu/model"

	"github.com/Atelier-Epita/intranet/pkg/pdfx"
	"github.com/Atelier-Epita/intranet/pkg/signing"
)

// A4 page of the signature, in millimetres.
const (
	pageW  = 210.0
	pageH  = 297.0
	margin = 20.0
	boxW   = 100.0
)

// page is what the signature page says.
type page struct {
	Title   string
	Version int
	SHA256  string
	Name    string
	Date    time.Time
}

// withSignaturePage appends the signature page p to the PDF src; it returns the document with the
// fields to sign.
func withSignaturePage(ctx context.Context, src []byte, p page) ([]byte, []signing.Field, error) {
	conf := model.NewStatelessConfiguration()
	n, err := api.PageCount(ctx, bytes.NewReader(src), conf)
	if err != nil {
		return nil, nil, fmt.Errorf("agreement: read pdf: %w", err)
	}
	last, fields, err := signaturePage(p, n+1)
	if err != nil {
		return nil, nil, err
	}
	var out bytes.Buffer
	if err := api.MergeRaw(ctx, []io.ReadSeeker{bytes.NewReader(src), bytes.NewReader(last)}, &out, false, model.NewStatelessConfiguration()); err != nil {
		return nil, nil, fmt.Errorf("agreement: append signature page: %w", err)
	}
	return out.Bytes(), fields, nil
}

func signaturePage(p page, number int) ([]byte, []signing.Field, error) {
	f := fpdf.New("P", "mm", "A4", "")
	f.AddUTF8FontFromBytes(pdfx.Family, "", pdfx.Regular)
	f.AddUTF8FontFromBytes(pdfx.Family, "B", pdfx.Bold)
	f.SetMargins(margin, margin, margin)
	f.SetAutoPageBreak(false, margin)
	f.SetCreationDate(p.Date)
	f.SetModificationDate(p.Date)
	f.AddPage()
	font := func(style string, size float64) { f.SetFont(pdfx.Family, style, size) }
	font("B", 16)
	f.CellFormat(0, 10, "Signature", "", 1, "L", false, 0, "")
	font("", 10.5)
	f.Ln(3)
	f.MultiCell(0, 6, fmt.Sprintf("Je soussigné(e) %s déclare avoir lu et accepté le document «\u00a0%s\u00a0», version\u00a0%d, reproduit dans les pages précédentes.",
		p.Name, p.Title, p.Version), "", "L", false)
	f.Ln(4)
	row := func(label, value string) {
		font("B", 9.5)
		f.CellFormat(32, 6, label, "", 0, "L", false, 0, "")
		font("", 9.5)
		f.MultiCell(0, 6, value, "", "L", false)
	}
	row("Document", p.Title)
	row("Version", fmt.Sprint(p.Version))
	row("Membre", p.Name)
	row("Établi le", p.Date.Format("02/01/2006"))
	f.Ln(8)
	font("B", 9.5)
	f.CellFormat(0, 6, "Signature du membre", "", 1, "L", false, 0, "")
	top := f.GetY() + 1
	f.SetDrawColor(160, 160, 160)
	f.Rect(margin, top, boxW, 32, "D")
	f.Rect(margin, top+34, boxW, 9, "D")
	font("", 7)
	f.SetTextColor(110, 110, 110)
	f.SetXY(margin, pageH-margin)
	f.CellFormat(0, 4, "Empreinte SHA-256 du document : "+p.SHA256, "", 0, "L", false, 0, "")
	var buf bytes.Buffer
	if err := f.Output(&buf); err != nil {
		return nil, nil, fmt.Errorf("agreement: signature page: %w", err)
	}
	field := func(typ string, y, h float64) signing.Field {
		return signing.Field{Type: typ, Page: number, X: (margin + 1) / pageW * 100, Y: y / pageH * 100, Width: (boxW - 2) / pageW * 100, Height: h / pageH * 100}
	}
	return buf.Bytes(), []signing.Field{field(signing.FieldSignature, top+1, 30), field(signing.FieldDate, top+35, 7)}, nil
}

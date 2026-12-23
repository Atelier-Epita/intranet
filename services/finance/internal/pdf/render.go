// Package pdf renders invoices and credit notes as A4 PDF documents in pure Go
// (go-pdf/fpdf) with the DejaVu Sans fonts of pkg/pdfx.
// Output is deterministic for a given document (dates come from the document).
package pdf

import (
	"bytes"
	"fmt"
	"strings"
	"time"

	"github.com/go-pdf/fpdf"

	"github.com/Atelier-Epita/intranet/pkg/pdfx"
	"github.com/Atelier-Epita/intranet/services/finance/internal/doc"
	"github.com/Atelier-Epita/intranet/services/finance/internal/layout"
	"github.com/Atelier-Epita/intranet/services/finance/internal/money"
)

var (
	regular = pdfx.Regular
	bold    = pdfx.Bold
)

// Producer is the PDF producer name (also written in the XMP metadata).
const Producer = "Atelier Intranet finance"

const (
	family  = "DejaVu"
	margin  = 15.0
	width   = 180.0 // printable width (A4 210 mm − 2 margins)
	bottom  = 272.0 // last usable ordinate before the footer
	lineGap = 4.6
)

type renderer struct {
	f      *fpdf.Fpdf
	d      doc.Document
	layout layout.Layout
}

// Render returns the PDF bytes of d.
func Render(d doc.Document) ([]byte, error) { return render(d, nil) }

// render draws d, then end (when set) after the mentions and pictures.
func render(d doc.Document, end func(*renderer)) ([]byte, error) {
	d = printable(d)
	f := fpdf.New("P", "mm", "A4", "")
	f.SetCompression(true)
	f.SetCatalogSort(true)
	f.AddUTF8FontFromBytes(family, "", regular)
	f.AddUTF8FontFromBytes(family, "B", bold)
	f.SetMargins(margin, margin, margin)
	f.SetAutoPageBreak(false, margin)
	f.SetCreationDate(d.IssueDate)
	f.SetModificationDate(d.IssueDate)
	f.SetTitle(strings.TrimSpace(d.Title+" "+d.Number), true)
	f.SetAuthor(d.Seller.Name, true)
	f.SetCreator(Producer, true)
	f.SetProducer(Producer, true)
	f.SetLang("fr-FR")
	f.AliasNbPages("{nb}")
	r := &renderer{f: f, d: d, layout: printableLayout(d.Layout())}
	f.SetFooterFunc(r.footer)
	f.AddPage()
	r.watermark()
	r.header()
	r.parties()
	r.table()
	r.totals()
	r.mentions()
	r.pictures()
	if end != nil {
		end(r)
	}
	var buf bytes.Buffer
	if err := f.Output(&buf); err != nil {
		return nil, fmt.Errorf("pdf: render: %w", err)
	}
	return buf.Bytes(), nil
}

func (r *renderer) font(style string, size float64) { r.f.SetFont(family, style, size) }

// ensure starts a new page when h millimetres do not fit.
func (r *renderer) ensure(h float64) bool {
	if r.f.GetY()+h <= bottom {
		return false
	}
	r.f.AddPage()
	r.watermark()
	return true
}

func (r *renderer) watermark() {
	if !r.d.Draft {
		return
	}
	f := r.f
	f.TransformBegin()
	f.TransformRotate(35, 105, 150)
	f.SetTextColor(225, 225, 225)
	r.font("B", 72)
	f.Text(35, 170, "BROUILLON")
	f.TransformEnd()
	f.SetTextColor(0, 0, 0)
}

func (r *renderer) footer() {
	f := r.f
	f.SetY(-12)
	r.font("", 7.5)
	f.SetTextColor(110, 110, 110)
	left := r.d.Seller.Name
	if r.d.Seller.SIRET != "" {
		left += " · SIRET " + r.d.Seller.SIRET
	}
	f.CellFormat(width/2, 4, left, "", 0, "L", false, 0, "")
	f.CellFormat(width/2, 4, fmt.Sprintf("%s %s · page %d/{nb}", r.d.Title, r.d.Number, f.PageNo()), "", 0, "R", false, 0, "")
	f.SetTextColor(0, 0, 0)
}

func day(t time.Time) string { return t.Format("02/01/2006") }

func (r *renderer) header() {
	f, d := r.f, r.d
	f.SetXY(margin, margin)
	r.font("B", 13)
	f.CellFormat(100, 6, d.Seller.Name, "", 2, "L", false, 0, "")
	r.font("", 8.5)
	lines := d.Seller.AddressLines()
	if d.Seller.SIRET != "" {
		lines = append(lines, "SIRET "+d.Seller.SIRET)
	}
	if d.Seller.VATNumber != "" {
		lines = append(lines, "N° TVA intracommunautaire "+d.Seller.VATNumber)
	}
	if d.Seller.Email != "" {
		lines = append(lines, d.Seller.Email)
	}
	for _, l := range lines {
		f.CellFormat(100, lineGap, l, "", 2, "L", false, 0, "")
	}
	end := f.GetY()
	f.SetXY(margin+100, margin)
	r.font("B", 18)
	f.CellFormat(80, 9, d.Title, "", 2, "R", false, 0, "")
	r.font("", 9)
	info := []string{}
	if d.Number != "" {
		info = append(info, "N° "+d.Number)
	}
	info = append(info, "Date : "+day(d.IssueDate))
	if !d.DueDate.IsZero() {
		info = append(info, "Échéance : "+day(d.DueDate))
	}
	if d.ServiceDate != "" {
		info = append(info, "Date de livraison/prestation : "+d.ServiceDate)
	}
	if d.PrecedingNumber != "" {
		info = append(info, "Avoir sur la facture "+d.PrecedingNumber+" du "+day(d.PrecedingDate))
	}
	for _, l := range info {
		f.SetX(margin + 100)
		f.CellFormat(80, lineGap+0.4, l, "", 2, "R", false, 0, "")
	}
	f.SetY(max(end, f.GetY()) + 6)
}

func (r *renderer) parties() {
	f, b := r.f, r.d.Buyer
	y := f.GetY()
	lines := append([]string{b.Name}, b.AddressLines()...)
	if b.SIREN != "" || b.SIRET != "" {
		lines = append(lines, "SIREN "+b.SIRENOrSIRET())
	}
	if b.VATNumber != "" {
		lines = append(lines, "N° TVA "+b.VATNumber)
	}
	h := 7 + float64(len(lines))*lineGap
	f.SetDrawColor(180, 180, 180)
	f.Rect(margin+95, y, 85, h, "D")
	f.SetXY(margin+97, y+1.5)
	r.font("B", 8)
	f.CellFormat(80, 4, "Client", "", 2, "L", false, 0, "")
	r.font("", 9)
	for _, l := range lines {
		f.SetX(margin + 97)
		f.CellFormat(81, lineGap, l, "", 2, "L", false, 0, "")
	}
	f.SetY(y + h + 4)
	if r.d.Subject != "" {
		r.font("B", 10)
		f.MultiCell(width, 5, "Objet : "+r.d.Subject, "", "L", false)
		f.Ln(2)
	}
}

func (r *renderer) totals() {
	f, d := r.f, r.d
	rows := [][2]string{{"Total HT", money.EUR(d.Totals.NetCents)}}
	for _, b := range d.Totals.Breakdown {
		rows = append(rows, [2]string{fmt.Sprintf("TVA %s sur %s", money.Rate(b.RateBP), money.EUR(b.BaseCents)), money.EUR(b.VATCents)})
	}
	rows = append(rows, [2]string{"Total TVA", money.EUR(d.Totals.VATCents)}, [2]string{"Total TTC", money.EUR(d.Totals.GrossCents)})
	if d.PaidCents != 0 {
		rows = append(rows, [2]string{"Déjà réglé", money.EUR(d.PaidCents)}, [2]string{"Net à payer", money.EUR(d.DueCents())})
	}
	r.ensure(float64(len(rows))*5.5 + 4)
	f.Ln(3)
	for i, row := range rows {
		style := ""
		if i == len(rows)-1 || row[0] == "Total TTC" {
			style = "B"
		}
		r.font(style, 9)
		f.SetX(margin + 85)
		f.CellFormat(60, 5.5, row[0], "", 0, "R", false, 0, "")
		f.CellFormat(35, 5.5, row[1], "", 1, "R", false, 0, "")
	}
}

func (r *renderer) mentions() {
	f, d := r.f, r.d
	paras := []string{}
	if d.Notes != "" {
		paras = append(paras, d.Notes)
	}
	if d.VATExemptionReason != "" {
		paras = append(paras, "Exonération de TVA : "+d.VATExemptionReason)
	}
	if d.IBAN != "" && d.TypeCode == doc.TypeInvoice {
		paras = append(paras, strings.TrimSpace("Règlement par virement : IBAN "+d.IBAN+" "+bic(d.BIC)))
	}
	for _, m := range d.Mentions {
		paras = append(paras, m.Text)
	}
	f.Ln(5)
	r.font("", 7.5)
	for _, p := range paras {
		n := len(f.SplitText(p, width))
		r.ensure(float64(n)*3.6 + 1)
		f.MultiCell(width, 3.6, p, "", "L", false)
		f.Ln(1)
	}
}

func bic(b string) string {
	if b == "" {
		return ""
	}
	return "· BIC " + b
}

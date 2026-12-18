// Package document renders the borrowing sheet signed by the borrower: an A4 PDF listing the
// items, the due date and the borrower commitment, with the zone where Documenso places the
// signature fields. The text is French (signed legal content).
package document

import (
	"bytes"
	"fmt"
	"strings"
	"time"
	_ "time/tzdata" // Europe/Paris in distroless images.

	"github.com/go-pdf/fpdf"

	"github.com/Atelier-Epita/intranet/pkg/pdfx"
)

// Page geometry (mm).
const (
	pageW   = 210.0
	pageH   = 297.0
	margin  = 15.0
	width   = pageW - 2*margin
	bottom  = pageH - 20
	lineGap = 5.0
	// signBlock is the height kept on the last page for the signature zone.
	signBlock = 52.0
)

// Producer is written in the PDF metadata.
const Producer = "Atelier Intranet borrowing"

// Commitment is the borrower commitment printed above the signature.
const Commitment = "Je reconnais avoir reçu le matériel listé ci-dessus en bon état de fonctionnement. " +
	"Je m'engage à l'utiliser avec soin, sous ma responsabilité, et à le restituer complet au plus tard " +
	"à la date de retour prévue, dans l'état où je l'ai reçu. Je signale sans délai toute panne, perte ou " +
	"dégradation. Aucune caution n'est demandée."

var paris = mustLocation("Europe/Paris")

func mustLocation(name string) *time.Location {
	loc, err := time.LoadLocation(name)
	if err != nil {
		return time.UTC
	}
	return loc
}

// Line is a borrowed item.
type Line struct {
	Name      string
	ShortCode string
}

// Sheet is the content of a borrowing sheet document.
type Sheet struct {
	ID           string
	Site         string
	BorrowerName string
	External     bool
	ProjectID    string
	Purpose      string
	CreatedAt    time.Time
	DueAt        time.Time
	Lines        []Line
}

// Field is a signature field in percent of the page (Documenso coordinates).
type Field struct {
	Type   string
	Page   int
	X      float64
	Y      float64
	Width  float64
	Height float64
}

// Rendered is a PDF and the fields its signer fills.
type Rendered struct {
	PDF    []byte
	Fields []Field
}

// Reference is the short sheet number printed on the document.
func Reference(id string) string {
	if len(id) <= 8 {
		return strings.ToUpper(id)
	}
	return strings.ToUpper(id[len(id)-8:])
}

func stamp(t time.Time) string { return t.In(paris).Format("02/01/2006 à 15:04") }

type renderer struct {
	f *fpdf.Fpdf
	s Sheet
}

// Render returns the document of s and the signer fields. Output is deterministic for s.
func Render(s Sheet) (Rendered, error) {
	f := fpdf.New("P", "mm", "A4", "")
	f.SetCompression(true)
	f.SetCatalogSort(true)
	f.AddUTF8FontFromBytes(pdfx.Family, "", pdfx.Regular)
	f.AddUTF8FontFromBytes(pdfx.Family, "B", pdfx.Bold)
	f.SetMargins(margin, margin, margin)
	f.SetAutoPageBreak(false, margin)
	f.SetCreationDate(s.CreatedAt)
	f.SetModificationDate(s.CreatedAt)
	f.SetTitle("Fiche d'emprunt "+Reference(s.ID), true)
	f.SetCreator(Producer, true)
	f.SetProducer(Producer, true)
	f.SetLang("fr-FR")
	f.AliasNbPages("{nb}")
	r := &renderer{f: f, s: s}
	f.SetFooterFunc(r.footer)
	f.AddPage()
	r.header()
	r.summary()
	r.items()
	fields := r.signature()
	if err := f.Error(); err != nil {
		return Rendered{}, fmt.Errorf("document: render sheet: %w", err)
	}
	var buf bytes.Buffer
	if err := f.Output(&buf); err != nil {
		return Rendered{}, fmt.Errorf("document: write sheet: %w", err)
	}
	return Rendered{PDF: buf.Bytes(), Fields: fields}, nil
}

func (r *renderer) font(style string, size float64) { r.f.SetFont(pdfx.Family, style, size) }

func (r *renderer) header() {
	f := r.f
	r.font("B", 18)
	f.CellFormat(width*0.6, 9, "Fiche d'emprunt", "", 0, "L", false, 0, "")
	r.font("", 10)
	f.CellFormat(width*0.4, 9, "N° "+Reference(r.s.ID), "", 1, "R", false, 0, "")
	f.SetTextColor(90, 90, 90)
	f.CellFormat(width, 5, "L'Atelier — site "+r.s.Site, "", 1, "L", false, 0, "")
	f.SetTextColor(0, 0, 0)
	f.Ln(4)
}

func (r *renderer) row(label, value string) {
	if value == "" {
		return
	}
	r.font("B", 10)
	r.f.CellFormat(42, lineGap+1, label, "", 0, "L", false, 0, "")
	r.font("", 10)
	r.f.MultiCell(width-42, lineGap+1, value, "", "L", false)
}

func (r *renderer) summary() {
	kind := "Membre"
	if r.s.External {
		kind = "Personne extérieure"
	}
	r.row("Emprunteur", r.s.BorrowerName+" ("+kind+")")
	r.row("Établie le", stamp(r.s.CreatedAt))
	r.row("Retour prévu le", stamp(r.s.DueAt))
	if r.s.ProjectID != "" {
		r.row("Projet", r.s.ProjectID)
	}
	r.row("Motif", r.s.Purpose)
	r.f.Ln(4)
}

func (r *renderer) tableHead() {
	f := r.f
	r.font("B", 10)
	f.SetFillColor(238, 238, 238)
	f.CellFormat(12, 7, "#", "B", 0, "C", true, 0, "")
	f.CellFormat(width-52, 7, "Objet", "B", 0, "L", true, 0, "")
	f.CellFormat(40, 7, "Code", "B", 1, "L", true, 0, "")
	r.font("", 10)
}

func (r *renderer) items() {
	f := r.f
	r.font("B", 12)
	f.CellFormat(width, 7, fmt.Sprintf("Matériel emprunté (%d)", len(r.s.Lines)), "", 1, "L", false, 0, "")
	r.tableHead()
	for i, l := range r.s.Lines {
		if f.GetY()+7 > bottom {
			f.AddPage()
			r.tableHead()
		}
		f.CellFormat(12, 7, fmt.Sprintf("%d", i+1), "B", 0, "C", false, 0, "")
		f.CellFormat(width-52, 7, truncate(r.f, l.Name, width-54), "B", 0, "L", false, 0, "")
		f.CellFormat(40, 7, l.ShortCode, "B", 1, "L", false, 0, "")
	}
	f.Ln(5)
}

// signature prints the commitment and the signature zone, on a new page when the current one is
// too full, and returns the Documenso fields placed in it.
func (r *renderer) signature() []Field {
	f := r.f
	r.font("", 9.5)
	lines := f.SplitText(Commitment, width)
	need := float64(len(lines))*lineGap + signBlock
	if f.GetY()+need > bottom {
		f.AddPage()
	}
	f.MultiCell(width, lineGap, Commitment, "", "L", false)
	f.Ln(4)
	top := f.GetY()
	r.font("B", 10)
	f.CellFormat(width/2, 6, "Signature de l'emprunteur", "", 0, "L", false, 0, "")
	f.CellFormat(width/2, 6, "Date", "", 1, "L", false, 0, "")
	box := top + 7
	f.SetDrawColor(160, 160, 160)
	f.Rect(margin, box, width/2-5, 30, "D")
	f.Rect(margin+width/2, box, width/2, 12, "D")
	r.font("", 8)
	f.SetXY(margin, box+31)
	f.CellFormat(width/2, 4, r.s.BorrowerName, "", 0, "L", false, 0, "")
	page := f.PageNo()
	return []Field{
		pct("SIGNATURE", page, margin+1, box+1, width/2-7, 28),
		pct("DATE", page, margin+width/2+1, box+1, width/2-2, 10),
	}
}

func pct(typ string, page int, x, y, w, h float64) Field {
	return Field{Type: typ, Page: page, X: round(x / pageW * 100), Y: round(y / pageH * 100),
		Width: round(w / pageW * 100), Height: round(h / pageH * 100)}
}

func round(v float64) float64 { return float64(int(v*100+0.5)) / 100 }

func (r *renderer) footer() {
	f := r.f
	f.SetY(-15)
	r.font("", 8)
	f.SetTextColor(110, 110, 110)
	f.CellFormat(width/2, 5, "Fiche "+Reference(r.s.ID)+" — signée électroniquement", "", 0, "L", false, 0, "")
	f.CellFormat(width/2, 5, fmt.Sprintf("Page %d/{nb}", f.PageNo()), "", 0, "R", false, 0, "")
	f.SetTextColor(0, 0, 0)
}

// truncate shortens s with an ellipsis to fit w millimetres.
func truncate(f *fpdf.Fpdf, s string, w float64) string {
	if f.GetStringWidth(s) <= w {
		return s
	}
	rs := []rune(s)
	for len(rs) > 1 && f.GetStringWidth(string(rs)+"…") > w {
		rs = rs[:len(rs)-1]
	}
	return string(rs) + "…"
}

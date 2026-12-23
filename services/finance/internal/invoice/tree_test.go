package invoice_test

import (
	"bytes"
	"image/color"
	"testing"
	"time"

	"github.com/Atelier-Epita/intranet/services/finance/internal/esign"
	"github.com/Atelier-Epita/intranet/services/finance/internal/invoice"
	"github.com/Atelier-Epita/intranet/services/finance/internal/layout"
	"github.com/Atelier-Epita/intranet/services/finance/internal/money"
	"github.com/Atelier-Epita/intranet/services/finance/internal/testenv"
)

func treeDraft(t *testing.T, e *testenv.Env, p *layout.Print) invoice.Invoice {
	t.Helper()
	ctx := testenv.As(testenv.Treasurer)
	inv, err := e.Invoices.Prepare(ctx, invoice.Input{SiteID: "paris", CustomerID: e.Company(t).ID, Lines: e.TreeLines(3), Print: p})
	if err == nil {
		inv, err = e.Invoices.Create(ctx, inv)
	}
	if err != nil {
		t.Fatal(err)
	}
	return inv
}

// TestPrintOnlyChangesThePDF: totals and Factur-X data are the same in both layouts.
func TestPrintOnlyChangesThePDF(t *testing.T) {
	e := testenv.New(t)
	ctx := testenv.As(testenv.Treasurer)
	inv := treeDraft(t, e, nil)
	if inv.Print != layout.Default() || inv.Lines[1].Personalization[0].Files[0].Name != "dessin-dos.png" {
		t.Fatalf("draft %+v", inv)
	}
	var pdfs, xmls [][]byte
	for _, p := range []layout.Print{{}, {Options: layout.OptionsSummary, Images: true}, {Options: layout.OptionsSummary}} {
		inv.Print = p
		pdf, xml, err := e.Invoices.FacturX(ctx, inv)
		if err != nil {
			t.Fatal(err)
		}
		pdfs, xmls = append(pdfs, pdf), append(xmls, xml)
	}
	if !bytes.Equal(xmls[0], xmls[1]) || !bytes.Equal(xmls[0], xmls[2]) || bytes.Equal(pdfs[0], pdfs[1]) {
		t.Error("the layout must change the PDF only")
	}
	for i, want := range []int{2, 2, 0} { // each picture once, though three articles use it
		if n := bytes.Count(pdfs[i], []byte("/Subtype /Image")); n != want {
			t.Errorf("layout %d: %d pictures", i, n)
		}
	}
}

func TestPrintIsKeptAndCopied(t *testing.T) {
	e := testenv.New(t)
	ctx := testenv.As(testenv.Treasurer)
	summary := layout.Print{Options: layout.OptionsSummary, Images: true}
	inv := treeDraft(t, e, &summary)
	for _, l := range inv.Lines { // the files are on the draft: no need to read them again
		for _, p := range l.Personalization {
			for _, f := range p.Files {
				delete(e.Files.Stored, f.ID)
			}
		}
	}
	in := invoice.Input{SiteID: "paris", CustomerID: inv.CustomerID, Lines: append([]money.Line{}, inv.Lines...)}
	inv, err := e.Invoices.Update(ctx, inv, in)
	if err != nil || inv.Print != summary {
		t.Fatalf("update without print: %v %+v", err, inv.Print)
	}
	in.Print = &layout.Print{Options: "list"}
	if _, err := e.Invoices.Update(ctx, inv, in); code(err) != "validation_failed" {
		t.Fatalf("unknown layout: %v", err)
	}
	if inv, err = e.Invoices.Issue(ctx, inv); err != nil || inv.PDF.State != invoice.PDFReady {
		t.Fatalf("a deleted picture must not block the archive: %v %+v", err, inv.PDF)
	}
	cn, err := e.Invoices.CreditNote(ctx, inv, invoice.CreditInput{})
	if err != nil || cn.Print != summary || len(cn.Lines) != len(inv.Lines) || cn.Lines[1].ParentID != cn.Lines[0].ID {
		t.Fatalf("credit note %v %+v", err, cn)
	}
	stolen := e.Files.AddPicture("secret.png", 9, 9, color.Black)
	e.Files.Private = map[string]bool{stolen.ID: true}
	lines := []money.Line{testenv.Line("x", 1, 100, 2000)}
	lines[0].Personalization = []money.Personalization{{Key: "a", Label: "A", Type: money.TypeImage, Files: []money.File{stolen}}}
	if _, err := e.Invoices.CreditNote(ctx, inv, invoice.CreditInput{Lines: lines}); code(err) != "validation_failed" {
		t.Errorf("credit note with an unreadable file: %v", err)
	}
	in.Print, in.Lines = nil, lines
	if _, err := e.Invoices.Update(ctx, cn, in); code(err) != "validation_failed" {
		t.Errorf("update with an unreadable file: %v", err)
	}
}

// TestArchiveWaitsForPictures: an outage of files defers the archive rather than losing a picture,
// but not forever.
func TestArchiveWaitsForPictures(t *testing.T) {
	e := testenv.New(t)
	ctx := testenv.As(testenv.Treasurer)
	inv := treeDraft(t, e, nil)
	e.Files.FailContent = true
	inv, err := e.Invoices.Issue(ctx, inv)
	if err != nil || inv.PDF.State != invoice.PDFPending || inv.PDF.Attempts != 1 || len(e.Files.Uploads) != 0 {
		t.Fatalf("issue %v %+v", err, inv.PDF)
	}
	if b, err := e.Invoices.PDF(ctx, inv); err != nil || bytes.Contains(b, []byte("/Subtype /Image")) {
		t.Errorf("the PDF must be printed without its pictures: %v", err)
	}
	if _, err := e.Invoices.RequestSignature(ctx, inv, esign.Input{}); code(err) != "unavailable" {
		t.Errorf("signing an incomplete document: %v", err)
	}
	late := inv
	late.PDF = &invoice.PDF{State: invoice.PDFPending, Attempts: 8}
	if late, err = e.Invoices.Archive(ctx, late); err != nil || late.PDF.State != invoice.PDFReady {
		t.Errorf("the archive must end: %v", err)
	}

	e.Files.FailContent = false
	other := treeDraft(t, e, nil)
	if other, err = e.Invoices.Issue(ctx, other); err != nil || other.PDF.State != invoice.PDFReady {
		t.Fatalf("issue %v %+v", err, other.PDF)
	}
	archived := e.Files.Uploads[len(e.Files.Uploads)-1].Data
	other.Lines[1].Description = "changed" // proves that the archived file is served
	if b, err := e.Invoices.PDF(ctx, other); err != nil || !bytes.Equal(b, archived) {
		t.Errorf("the archived file must be served: %v", err)
	}
	e.Clock.Advance(time.Minute)
	e.Files.Fail = true
	if b, err := e.Invoices.PDF(ctx, other); err != nil || len(b) == 0 {
		t.Errorf("without the archive: %v", err)
	}
}

package quote_test

import (
	"image/color"
	"testing"

	"github.com/Atelier-Epita/intranet/pkg/signing"
	"github.com/Atelier-Epita/intranet/services/finance/internal/esign"
	"github.com/Atelier-Epita/intranet/services/finance/internal/layout"
	"github.com/Atelier-Epita/intranet/services/finance/internal/money"
	"github.com/Atelier-Epita/intranet/services/finance/internal/quote"
	"github.com/Atelier-Epita/intranet/services/finance/internal/testenv"
)

// TestTreeToInvoice follows a tree from the quote to the invoice, for a user who can no longer read
// the files.
func TestTreeToInvoice(t *testing.T) {
	e := testenv.New(t)
	ctx := testenv.As(testenv.Treasurer)
	summary := layout.Print{Options: layout.OptionsSummary, Personalization: true, Images: true}
	in := quote.Input{SiteID: "paris", CustomerID: e.Company(t).ID, ValidUntil: "2026-11-07", Lines: e.TreeLines(3), Print: &summary}
	q, err := e.Quotes.Prepare(ctx, in)
	if err == nil {
		q, err = e.Quotes.Create(ctx, q)
	}
	if err != nil {
		t.Fatal(err)
	}
	stolen := e.Files.AddPicture("secret.png", 9, 9, color.Black)
	e.Files.Private = map[string]bool{stolen.ID: true}
	for id := range e.Files.Stored {
		e.Files.Private[id] = true
	}
	in.Print, in.Lines = nil, append([]money.Line{}, q.Lines...)
	if q, err = e.Quotes.Update(ctx, q, in); err != nil || q.Print != summary {
		t.Fatalf("update %v %+v", err, q.Print)
	}
	bad := in
	bad.Lines = []money.Line{testenv.Line("x", 1, 1, 2000)}
	bad.Lines[0].Personalization = []money.Personalization{{Key: "a", Label: "A", Type: money.TypeFile, Files: []money.File{stolen}}}
	if _, err := e.Quotes.Update(ctx, q, bad); code(err) != "validation_failed" {
		t.Fatalf("unreadable file: %v", err)
	}
	if _, err := e.Quotes.Prepare(ctx, bad); code(err) != "validation_failed" {
		t.Fatalf("unreadable file on a new quote: %v", err)
	}
	bad = in
	bad.Print = &layout.Print{Options: "x"}
	if _, err := e.Quotes.Update(ctx, q, bad); code(err) != "validation_failed" {
		t.Fatalf("unknown layout: %v", err)
	}
	if q, err = e.Quotes.ChangeStatus(ctx, q, quote.StatusSent); err != nil {
		t.Fatal(err)
	}
	e.Files.FailContent = true
	if _, err := e.Quotes.Render(ctx, q); err != nil {
		t.Fatalf("an outage of files blocks the PDF: %v", err)
	}
	if _, err := e.Quotes.RequestSignature(ctx, q, esign.Input{}); code(err) != "unavailable" {
		t.Fatalf("signing an incomplete quote: %v", err)
	}
	e.Files.FailContent = false
	if q, err = e.Quotes.RequestSignature(ctx, q, esign.Input{}); err != nil {
		t.Fatal(err)
	}
	e.Signatures.Close(q.Signing.EnvelopeID, signing.StatusCompleted)
	if q, err = e.Quotes.RefreshSignature(ctx, q); err != nil {
		t.Fatal(err)
	}
	q, inv, err := e.Quotes.Convert(ctx, q)
	if err != nil || inv.Print != summary || inv.Totals.NetCents != q.Totals.NetCents || len(inv.Lines) != len(q.Lines) {
		t.Fatalf("convert %v %+v", err, inv)
	}
	if l := inv.Lines[1]; l.ID != q.Lines[1].ID || l.ParentID != inv.Lines[0].ID || l.Personalization[0].Files[0].Name != "dessin-dos.png" {
		t.Errorf("line %+v", l)
	}
}

// TestConvertOldQuote: quotes without layout nor line IDs still convert.
func TestConvertOldQuote(t *testing.T) {
	e := testenv.New(t)
	ctx := testenv.As(testenv.Treasurer)
	q := quote.Quote{ID: "01J9ZQ3V5W6X7Y8Z9A0B1C2D3E", Version: 1, SiteID: "paris", CustomerID: e.Company(t).ID, Status: quote.StatusSigned,
		Lines: []money.Line{testenv.Line("Table", 1, 100, 2000)}}
	if _, err := e.Store.Quotes.InsertOne(ctx, q); err != nil {
		t.Fatal(err)
	}
	if _, inv, err := e.Quotes.Convert(ctx, q); err != nil || inv.Print != layout.Default() || inv.Lines[0].ID == "" {
		t.Fatalf("convert %v %+v", err, inv)
	}
}

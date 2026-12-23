package pdf_test

import (
	"bytes"
	"strings"
	"testing"

	"github.com/Atelier-Epita/intranet/services/finance/internal/doc"
	"github.com/Atelier-Epita/intranet/services/finance/internal/money"
	"github.com/Atelier-Epita/intranet/services/finance/internal/pdf"
	"github.com/Atelier-Epita/intranet/services/finance/internal/testenv"
)

func TestRender(t *testing.T) {
	d := testenv.Document()
	a, err := pdf.Render(d)
	if err != nil {
		t.Fatal(err)
	}
	if !bytes.HasPrefix(a, []byte("%PDF-")) || !bytes.Contains(a, []byte("%%EOF")) {
		t.Fatal("not a PDF")
	}
	b, err := pdf.Render(d)
	if err != nil || !bytes.Equal(a, b) {
		t.Fatal("rendering is not deterministic")
	}
}

func TestRenderVariants(t *testing.T) {
	d := testenv.Document()
	d.Draft, d.TypeCode, d.Title, d.Number, d.PaidCents = true, doc.TypeInvoice, "FACTURE", "", 1000
	for range 6 { // force page breaks
		d.Lines = append(d.Lines, d.Lines...)
	}
	d.Totals = money.Compute(d.Lines)
	d.Mentions = append(d.Mentions, doc.Note{Code: doc.NoteLegal, Text: strings.Repeat("Mention très longue. ", 80)})
	out, err := pdf.Render(d)
	if err != nil {
		t.Fatal(err)
	}
	if n := bytes.Count(out, []byte("/Type /Page\n")); n < 2 {
		t.Fatalf("%d pages", n)
	}
}

func TestRenderCreditNote(t *testing.T) {
	c := testenv.Document()
	c.TypeCode, c.Title, c.PrecedingNumber, c.PrecedingDate = doc.TypeCreditNote, "AVOIR", "F-PARIS-2026-0001", c.IssueDate
	c.BIC, c.Seller.VATNumber, c.Buyer.SIRET = "", "", ""
	if _, err := pdf.Render(c); err != nil {
		t.Fatal(err)
	}
}

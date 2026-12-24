package invoice_test

import (
	"bytes"
	"context"
	"strings"
	"testing"
	"time"

	"go.mongodb.org/mongo-driver/v2/bson"

	"github.com/Atelier-Epita/intranet/pkg/authzclient"
	"github.com/Atelier-Epita/intranet/pkg/docstore"
	"github.com/Atelier-Epita/intranet/pkg/mongox"

	"github.com/Atelier-Epita/intranet/services/finance/internal/invoice"
	"github.com/Atelier-Epita/intranet/services/finance/internal/ledger"
	"github.com/Atelier-Epita/intranet/services/finance/internal/money"
	"github.com/Atelier-Epita/intranet/services/finance/internal/testenv"
)

func TestCreditNotes(t *testing.T) {
	e := testenv.New(t)
	c := e.Company(t)
	ctx := testenv.As(testenv.Treasurer)
	inv := e.Issued(t, c.ID) // 141.76 TTC
	if _, err := e.Invoices.CreditNote(ctx, e.Draft(t, c.ID, ""), invoice.CreditInput{}); code(err) != "not_creditable" {
		t.Fatalf("draft credited: %v", err)
	}
	// Partial credit note: one line of 50.00 HT at 20 %.
	partial, err := e.Invoices.CreditNote(ctx, inv, invoice.CreditInput{Lines: []money.Line{testenv.Line("Remise geste commercial", 1, 5000, 2000)}, Reason: "Retard"})
	if err != nil {
		t.Fatal(err)
	}
	if partial.Kind != invoice.KindCreditNote || partial.CreditedNumber != inv.Number || partial.Totals.GrossCents != 6000 {
		t.Fatalf("partial %+v", partial)
	}
	partial, err = e.Invoices.Issue(ctx, partial)
	if err != nil {
		t.Fatal(err)
	}
	if partial.Number != "A-PARIS-2026-0001" || partial.DueDate != "" {
		t.Fatalf("credit note %s due %s", partial.Number, partial.DueDate)
	}
	orig, _ := e.Invoices.Load(ctx, inv.ID)
	if orig.CreditedCents != 6000 || orig.Status != invoice.StatusPartiallyPaid || orig.DueCents() != 8176 {
		t.Fatalf("original %+v", orig)
	}
	// A full credit note now exceeds what is left.
	if _, err := e.Invoices.CreditNote(ctx, orig, invoice.CreditInput{}); code(err) != "credit_exceeds_invoice" {
		t.Fatalf("exceeding: %v", err)
	}
	// Two drafts each within the limit cannot both be issued.
	l := []money.Line{testenv.Line("Annulation", 1, 6000, 2000)}
	a, _ := e.Invoices.CreditNote(ctx, orig, invoice.CreditInput{Lines: l})
	b, _ := e.Invoices.CreditNote(ctx, orig, invoice.CreditInput{Lines: l})
	if _, err := e.Invoices.Issue(ctx, a); err != nil {
		t.Fatal(err)
	}
	if _, err := e.Invoices.Issue(ctx, b); code(err) != "credit_exceeds_invoice" {
		t.Fatalf("second credit: %v", err)
	}
	orig, _ = e.Invoices.Load(ctx, inv.ID)
	if orig.Status != invoice.StatusPartiallyPaid || orig.DueCents() != 976 {
		t.Fatalf("after second credit %+v", orig)
	}
	// Credit note entries reverse the sale: customer credited, sales and VAT debited.
	entries, _ := mongox.Find[ledger.Entry](context.Background(), e.Store.Journal, bson.D{{Key: "source.id", Value: partial.ID}})
	if len(entries) != 1 || !entries[0].Balanced() || entries[0].Lines[0].CreditCents != 6000 || entries[0].Lines[0].Account != "411000" {
		t.Fatalf("credit entry %+v", entries)
	}
	// The PDF of the credit note references the invoice.
	d, err := e.Invoices.Document(ctx, partial)
	if err != nil || d.PrecedingNumber != inv.Number || d.TypeCode != "381" {
		t.Fatalf("document %+v %v", d, err)
	}
}

func TestPayments(t *testing.T) {
	e := testenv.New(t)
	c := e.Company(t)
	inv := e.Issued(t, c.ID)
	pay := func(id string, amount int64) (invoice.Invoice, error) {
		var out invoice.Invoice
		err := e.Store.TxEffects(testenv.As(testenv.Treasurer), func(ctx context.Context) (docstore.Effects, error) {
			var eff docstore.Effects
			var err error
			out, eff, err = e.Invoices.ApplyPayment(ctx, id, amount, "2026-10-08")
			return eff, err
		})
		return out, err
	}
	if out, err := pay(inv.ID, 10000); err != nil || out.Status != invoice.StatusPartiallyPaid {
		t.Fatalf("partial %v %+v", err, out.Status)
	}
	if _, err := pay(inv.ID, 5000); code(err) != "overpayment" {
		t.Fatalf("overpay: %v", err)
	}
	if out, err := pay(inv.ID, 4176); err != nil || out.Status != invoice.StatusPaid || out.DueCents() != 0 {
		t.Fatalf("full %v %+v", err, out)
	}
	draft := e.Draft(t, c.ID, "")
	if _, err := pay(draft.ID, 1); code(err) != "invoice_not_issued" {
		t.Fatalf("draft payment: %v", err)
	}
	if _, err := pay("01J00000000000000000000000", 1); code(err) != "invoice_not_found" {
		t.Fatalf("missing: %v", err)
	}
}

func TestIndividualBuyerSealed(t *testing.T) {
	e := testenv.New(t)
	p := e.Individual(t)
	inv := e.Issued(t, p.ID)
	if inv.Buyer.Name == "Élodie Martin" || !inv.Buyer.Sealed {
		t.Fatal("buyer identity stored in clear")
	}
	d, err := e.Invoices.Document(testenv.As(testenv.Treasurer), inv)
	if err != nil || d.Buyer.Name != "Élodie Martin" || d.Buyer.City != "Lyon" {
		t.Fatalf("document buyer %+v %v", d.Buyer, err)
	}
	for _, raw := range e.Raw(t, "") {
		if bytes.Contains(raw, []byte("Martin")) || bytes.Contains(raw, []byte("elodie@")) {
			t.Fatalf("PII in outbox: %s", raw)
		}
	}
	entries, _ := mongox.Find[ledger.Entry](context.Background(), e.Store.Journal, bson.D{})
	if entries[0].Lines[0].AuxLabel != "Client particulier "+p.AccountCode {
		t.Fatalf("aux label %q", entries[0].Lines[0].AuxLabel)
	}
	for _, m := range inv.Mentions {
		if m.Code == "PMT" && !strings.Contains(m.Text, "non applicable") {
			t.Fatal("recovery fee claimed from an individual")
		}
	}
}

func TestDraftEditingAndPreview(t *testing.T) {
	e := testenv.New(t)
	c := e.Company(t)
	ctx := testenv.As(testenv.Treasurer)
	inv := e.Draft(t, c.ID, "")
	inv, err := e.Invoices.Update(ctx, inv, invoice.Input{SiteID: "paris", CustomerID: c.ID, Lines: []money.Line{testenv.Line("Autre", 3, 1000, 1000)}})
	if err != nil || inv.Totals.GrossCents != 3300 || inv.Version != 2 {
		t.Fatalf("update %v %+v", err, inv.Totals)
	}
	if _, err := e.Invoices.Update(ctx, inv, invoice.Input{SiteID: "Bad Site"}); code(err) != "validation_failed" {
		t.Fatalf("invalid: %v", err)
	}
	stale := inv
	stale.Version = 1
	if _, err := e.Invoices.Update(ctx, stale, invoice.Input{SiteID: "paris"}); code(err) != "concurrent_modification" {
		t.Fatalf("stale: %v", err)
	}
	b, err := e.Invoices.Preview(ctx, inv)
	if err != nil || !bytes.HasPrefix(b, []byte("%PDF")) {
		t.Fatalf("preview %v", err)
	}
	list, err := e.Invoices.List(ctx, invoice.Filter{Scope: authzclient.Scope{Sites: []string{"paris"}}, Site: "paris", Statuses: []string{invoice.StatusDraft}}, "", 10)
	if err != nil || len(list) != 1 {
		t.Fatalf("list %v %d", err, len(list))
	}
	if err := e.Invoices.Delete(ctx, inv); err != nil {
		t.Fatal(err)
	}
	if _, err := e.Invoices.Load(ctx, inv.ID); code(err) != "invoice_not_found" {
		t.Fatalf("deleted: %v", err)
	}
}

func TestArchiveRetry(t *testing.T) {
	e := testenv.New(t)
	c := e.Company(t)
	e.Files.Fail = true
	inv := e.Issued(t, c.ID)
	if inv.PDF.State != invoice.PDFPending || inv.PDF.Attempts != 1 || inv.Number == "" {
		t.Fatalf("pending %+v", inv.PDF)
	}
	e.Files.Fail = false
	if n, _ := e.Invoices.ArchivePending(context.Background()); n != 0 {
		t.Fatal("retried before the backoff")
	}
	e.Clock.Set(e.Clock.Now().Add(time.Hour))
	if n, err := e.Invoices.ArchivePending(context.Background()); err != nil || n != 1 {
		t.Fatalf("retry %d %v", n, err)
	}
	out, _ := e.Invoices.Load(context.Background(), inv.ID)
	if out.PDF.State != invoice.PDFReady || out.PDF.SHA256 == "" || len(e.Published(t, "finance.invoice.v1", invoice.EventArchived)) != 1 {
		t.Fatalf("archived %+v", out.PDF)
	}
}

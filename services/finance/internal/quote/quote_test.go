package quote_test

import (
	"bytes"
	"context"
	"testing"
	"time"

	"github.com/Atelier-Epita/intranet/pkg/authzclient"
	"github.com/Atelier-Epita/intranet/pkg/ids"
	"github.com/Atelier-Epita/intranet/pkg/problem"
	"github.com/Atelier-Epita/intranet/pkg/signing"
	"github.com/Atelier-Epita/intranet/services/finance/internal/esign"
	"github.com/Atelier-Epita/intranet/services/finance/internal/invoice"
	"github.com/Atelier-Epita/intranet/services/finance/internal/money"
	"github.com/Atelier-Epita/intranet/services/finance/internal/quote"
	"github.com/Atelier-Epita/intranet/services/finance/internal/template"
	"github.com/Atelier-Epita/intranet/services/finance/internal/testenv"
)

func code(err error) string { return problem.From(err).Code }

func TestQuoteLifecycle(t *testing.T) {
	e := testenv.New(t)
	c := e.Company(t)
	ctx := testenv.As(testenv.Treasurer)
	in := quote.Input{SiteID: "paris", Subject: "Mobilier", ValidUntil: "2026-11-07",
		Lines: []money.Line{testenv.Line("Table", 2, 15000, 2000)}}
	q, err := e.Quotes.Prepare(ctx, in)
	if err == nil {
		q, err = e.Quotes.Create(ctx, q)
	}
	if err != nil || q.Number != "D-PARIS-2026-0001" || q.Totals.GrossCents != 36000 {
		t.Fatalf("create %v %+v", err, q)
	}
	if _, err := e.Quotes.ChangeStatus(ctx, q, quote.StatusSent); code(err) != "validation_failed" {
		t.Fatalf("send without customer: %v", err)
	}
	in.CustomerID = c.ID
	if q, err = e.Quotes.Update(ctx, q, in); err != nil {
		t.Fatal(err)
	}
	pdf, err := e.Quotes.Render(ctx, q)
	if err != nil || !bytes.HasPrefix(pdf, []byte("%PDF")) {
		t.Fatalf("render %v", err)
	}
	if _, _, err := e.Quotes.Convert(ctx, q); code(err) != "quote_not_signed" {
		t.Fatalf("convert draft: %v", err)
	}
	if q, err = e.Quotes.ChangeStatus(ctx, q, quote.StatusSent); err != nil {
		t.Fatal(err)
	}
	if _, err := e.Quotes.Update(ctx, q, in); code(err) != "quote_not_draft" {
		t.Fatalf("edit sent: %v", err)
	}
	if _, err := e.Quotes.ChangeStatus(ctx, q, "bogus"); code(err) != "validation_failed" {
		t.Fatal("bogus status")
	}
	if _, err := e.Quotes.ChangeStatus(ctx, q, quote.StatusSent); code(err) != "invalid_transition" {
		t.Fatal("sent → sent")
	}
	if _, err := e.Quotes.ChangeStatus(ctx, q, quote.StatusSigned); code(err) != "signature_required" {
		t.Fatalf("signed by hand: %v", err)
	}
	if q, err = e.Quotes.RequestSignature(ctx, q, esign.Input{}); err != nil {
		t.Fatal(err)
	}
	e.Signatures.Close(q.Signing.EnvelopeID, signing.StatusCompleted)
	if q, err = e.Quotes.RefreshSignature(ctx, q); err != nil {
		t.Fatal(err)
	}
	q, inv, err := e.Quotes.Convert(ctx, q)
	if err != nil || q.InvoiceID != inv.ID || inv.QuoteID != q.ID || inv.Totals.GrossCents != 36000 || inv.CustomerID != c.ID {
		t.Fatalf("convert %v %+v %+v", err, q, inv)
	}
	if _, _, err := e.Quotes.Convert(ctx, q); code(err) != "quote_converted" {
		t.Fatalf("convert twice: %v", err)
	}
	if _, err := e.Invoices.Load(ctx, inv.ID); err != nil {
		t.Fatal(err)
	}
	if err := e.Quotes.Delete(ctx, q); code(err) != "quote_not_draft" {
		t.Fatal("deleted a signed quote")
	}
	list, err := e.Quotes.List(ctx, quote.Filter{Scope: authzclient.Scope{All: true}, Customer: c.ID}, "", 5)
	if err != nil || len(list) != 1 {
		t.Fatalf("list %v %d", err, len(list))
	}
	for query, want := range map[string]int{"acme": 1, "mobil": 1, "D-PARIS-2026-0001": 1, "zzz": 0} {
		f := quote.Filter{Scope: authzclient.Scope{All: true}, Query: query, Statuses: []string{quote.StatusSigned, quote.StatusSent}}
		if list, err := e.Quotes.List(ctx, f, "", 5); err != nil || len(list) != want {
			t.Fatalf("search %q: %v %d", query, err, len(list))
		}
	}
	if list, _ := e.Quotes.List(ctx, quote.Filter{Scope: authzclient.Scope{All: true}, Statuses: []string{quote.StatusDraft}}, "", 5); len(list) != 0 {
		t.Fatal("status filter")
	}
	// The converted invoice is searchable by subject.
	if invs, err := e.Invoices.List(ctx, invoice.Filter{Scope: authzclient.Scope{All: true}, Query: "mobilier"}, "", 5); err != nil || len(invs) != 1 {
		t.Fatalf("converted invoice search %v %d", err, len(invs))
	}
	if len(e.Published(t, "finance.quote.v1", quote.EventConverted)) != 1 {
		t.Fatal("conversion not published")
	}
}

func TestQuoteValidationAndExpiry(t *testing.T) {
	e := testenv.New(t)
	c := e.Company(t)
	ctx := testenv.As(testenv.Treasurer)
	if _, err := e.Quotes.Prepare(ctx, quote.Input{SiteID: "paris", ValidUntil: "2020-01-01"}); problem.From(err).Fields["valid_until"] == "" {
		t.Fatalf("past validity: %v", err)
	}
	q, _ := e.Quotes.Prepare(ctx, quote.Input{SiteID: "paris", CustomerID: c.ID, ValidUntil: "2026-10-10",
		Lines: []money.Line{testenv.Line("x", 1, 100, 2000)}})
	q, _ = e.Quotes.Create(ctx, q)
	draft, _ := e.Quotes.Prepare(ctx, quote.Input{SiteID: "paris", ValidUntil: "2026-10-10"})
	draft, _ = e.Quotes.Create(ctx, draft)
	if _, err := e.Quotes.ChangeStatus(ctx, q, quote.StatusSent); err != nil {
		t.Fatal(err)
	}
	e.Clock.Set(e.Clock.Now().Add(5 * 24 * time.Hour))
	if n, err := e.Quotes.ExpireDue(testenv.Service()); err != nil || n != 1 {
		t.Fatalf("expire %d %v", n, err)
	}
	if q, _ = e.Quotes.Load(context.Background(), q.ID); q.Status != quote.StatusExpired {
		t.Fatalf("status %s", q.Status)
	}
	if err := e.Quotes.Delete(ctx, draft); err != nil {
		t.Fatal(err)
	}
	if _, err := e.Quotes.Load(ctx, draft.ID); code(err) != "quote_not_found" {
		t.Fatal("deleted quote loaded")
	}
	if _, err := e.Quotes.Load(ctx, "nope"); code(err) != "quote_not_found" {
		t.Fatal("bad id")
	}
}

func TestOrderLink(t *testing.T) {
	e := testenv.New(t)
	ctx := testenv.As(testenv.Treasurer)
	order := ids.New()
	in := quote.Input{SiteID: "paris", Subject: "Commande", ValidUntil: "2026-11-07", OrderID: "bad",
		Lines: []money.Line{testenv.Line("Polo", 2, 1500, 2000),
			{Kind: money.KindAdjustment, Description: "Remise", Quantity: -1000, UnitPriceCents: 300, VATRateBP: 2000}}}
	if _, err := e.Quotes.Prepare(ctx, in); code(err) != "validation_failed" {
		t.Fatalf("bad order id: %v", err)
	}
	in.OrderID = order
	q, err := e.Quotes.Prepare(ctx, in)
	if err == nil {
		q, err = e.Quotes.Create(ctx, q)
	}
	if err != nil || q.OrderID != order || q.Totals.NetCents != 2700 {
		t.Fatalf("create %v %+v", err, q)
	}
	in.OrderID = ""
	if q, err = e.Quotes.Update(ctx, q, in); err != nil || q.OrderID != order {
		t.Fatalf("update keeps the order: %v %+v", err, q)
	}
	list, err := e.Quotes.List(ctx, quote.Filter{Scope: authzclient.Scope{All: true}, Order: order}, "", 5)
	if err != nil || len(list) != 1 {
		t.Fatalf("filter by order %v %d", err, len(list))
	}
	inv, err := e.Invoices.Prepare(ctx, invoice.Input{SiteID: "paris", Subject: "Acompte", OrderID: order,
		Lines: []money.Line{testenv.Line("Acompte", 1, 1000, 2000)}})
	if err == nil {
		inv, err = e.Invoices.Create(ctx, inv)
	}
	if err != nil || inv.OrderID != order {
		t.Fatalf("invoice %v %+v", err, inv)
	}
	invs, err := e.Invoices.List(ctx, invoice.Filter{Scope: authzclient.Scope{All: true}, Order: order}, "", 5)
	if err != nil || len(invs) != 1 {
		t.Fatalf("invoices by order %v %d", err, len(invs))
	}
}

// TestTemplateVersion: a sent quote keeps the template it was sent with.
func TestTemplateVersion(t *testing.T) {
	e := testenv.New(t)
	ctx := testenv.As(testenv.Treasurer)
	q, err := e.Quotes.Prepare(ctx, quote.Input{SiteID: "paris", CustomerID: e.Company(t).ID, ValidUntil: "2026-11-07",
		Lines: []money.Line{testenv.Line("Table", 2, 15000, 2000)}})
	if err == nil {
		q, err = e.Quotes.Create(ctx, q)
	}
	if err == nil {
		q, err = e.Quotes.ChangeStatus(ctx, q, quote.StatusSent)
	}
	if err != nil {
		t.Fatal(err)
	}
	render := func(q quote.Quote) []byte {
		t.Helper()
		out, err := e.Quotes.Render(ctx, q)
		if err != nil {
			t.Fatal(err)
		}
		return out
	}
	before := render(q)
	e.Clock.Advance(time.Minute)
	b := template.Builtin()
	b["main.typ"] = append(b["main.typ"], []byte("\nAutre version")...)
	if _, err := e.Templates.Publish(ctx, b, ""); err != nil {
		t.Fatal(err)
	}
	if !bytes.Equal(before, render(q)) {
		t.Error("a sent quote changed with the template")
	}
	if q, err = e.Quotes.ChangeStatus(ctx, q, quote.StatusDraft); err == nil {
		q, err = e.Quotes.ChangeStatus(ctx, q, quote.StatusSent)
	}
	if err != nil || bytes.Equal(before, render(q)) {
		t.Errorf("sent again: the current template must be used (%v)", err)
	}
}

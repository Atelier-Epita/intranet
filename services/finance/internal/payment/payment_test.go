package payment_test

import (
	"context"
	"net/http"
	"reflect"
	"testing"

	"go.mongodb.org/mongo-driver/v2/bson"
	"go.mongodb.org/mongo-driver/v2/mongo"

	"github.com/Atelier-Epita/intranet/pkg/audit"
	"github.com/Atelier-Epita/intranet/pkg/authzclient"
	"github.com/Atelier-Epita/intranet/pkg/mongox"
	"github.com/Atelier-Epita/intranet/pkg/outbox"
	"github.com/Atelier-Epita/intranet/pkg/problem"
	"github.com/Atelier-Epita/intranet/services/finance/internal/invoice"
	"github.com/Atelier-Epita/intranet/services/finance/internal/ledger"
	"github.com/Atelier-Epita/intranet/services/finance/internal/payment"
	"github.com/Atelier-Epita/intranet/services/finance/internal/testenv"
)

func code(err error) string { return problem.From(err).Code }

func TestValidation(t *testing.T) {
	e := testenv.New(t)
	ctx := testenv.As(testenv.Treasurer)
	id := "01J9ZQ3V5W6X7Y8Z9A0B1C2D3E"
	cases := map[string]payment.Input{
		"site_id":      {SiteID: "Paris!", Date: "2026-10-07", Method: "transfer", AmountCents: 1, Allocations: []payment.Allocation{{Kind: "invoice", ID: id, AmountCents: 1}}},
		"date":         {SiteID: "paris", Date: "07/10/2026", Method: "transfer", AmountCents: 1, Allocations: []payment.Allocation{{Kind: "invoice", ID: id, AmountCents: 1}}},
		"method":       {SiteID: "paris", Date: "2026-10-07", Method: "bitcoin", AmountCents: 1, Allocations: []payment.Allocation{{Kind: "invoice", ID: id, AmountCents: 1}}},
		"amount_cents": {SiteID: "paris", Date: "2026-10-07", Method: "transfer", Allocations: []payment.Allocation{{Kind: "invoice", ID: id, AmountCents: 1}}},
		"fees_cents":   {SiteID: "paris", Date: "2026-10-07", Method: "transfer", AmountCents: 1, FeesCents: 1, Allocations: []payment.Allocation{{Kind: "purchase", ID: id, AmountCents: 1}}},
		"allocations":  {SiteID: "paris", Date: "2026-10-07", Method: "transfer", AmountCents: 5, Incoming: true, Allocations: []payment.Allocation{{Kind: "invoice", ID: id, AmountCents: 4}}},
	}
	for field, in := range cases {
		if _, err := e.Payments.Record(ctx, in); problem.From(err).Fields[field] == "" {
			t.Errorf("%s: %v", field, err)
		}
	}
}

func TestSumUpGroupedPayout(t *testing.T) {
	e := testenv.New(t)
	c := e.Company(t)
	ctx := testenv.As(testenv.Treasurer)
	a := e.Issued(t, c.ID, testenv.Line("Badge", 1, 1000, 2000))    // 12.00
	b := e.Issued(t, c.ID, testenv.Line("Stickers", 2, 1000, 2000)) // 24.00
	// SumUp pays 35.10 for 36.00 of sales (0.90 commission).
	p, err := e.Payments.Record(ctx, payment.Input{SiteID: "paris", Date: "2026-10-08", Method: "sumup", Incoming: true,
		AmountCents: 3510, FeesCents: 90, Reference: "SUMUP-42",
		Allocations: []payment.Allocation{{Kind: payment.KindInvoice, ID: a.ID, AmountCents: 1200}, {Kind: payment.KindInvoice, ID: b.ID, AmountCents: 2400}}})
	if err != nil {
		t.Fatal(err)
	}
	for _, id := range []string{a.ID, b.ID} {
		if inv, _ := e.Invoices.Load(ctx, id); inv.Status != invoice.StatusPaid {
			t.Fatalf("invoice %s %s", inv.Number, inv.Status)
		}
	}
	entries, _ := mongox.Find[ledger.Entry](context.Background(), e.Store.Journal, bson.D{{Key: "source.id", Value: p.ID}})
	if len(entries) != 1 || !entries[0].Balanced() || entries[0].Journal != "BQ" || entries[0].Lines[1].Account != "627000" {
		t.Fatalf("bank entry %+v", entries)
	}
	if got, err := e.Payments.Load(ctx, p.ID); err != nil || got.FeesCents != 90 {
		t.Fatalf("load %v", err)
	}
	if l, _ := e.Payments.List(ctx, payment.Filter{Scope: authzclient.Scope{Sites: []string{"paris"}}, Site: "paris", Document: a.ID}, "", 10); len(l) != 1 || l[0].ProjectID != "" {
		t.Fatal("list by document")
	}
	if l, _ := e.Payments.List(ctx, payment.Filter{Scope: authzclient.Scope{Projects: []string{a.ID}}}, "", 10); len(l) != 0 {
		t.Fatal("project scope leaks site payments")
	}
	if _, err := e.Payments.Load(ctx, "nope"); code(err) != "payment_not_found" {
		t.Fatal("missing payment")
	}
	// Mismatches roll everything back.
	other := e.Issued(t, c.ID)
	_, err = e.Payments.Record(ctx, payment.Input{SiteID: "lyon", Date: "2026-10-08", Method: "transfer", Incoming: true, AmountCents: 100,
		Allocations: []payment.Allocation{{Kind: payment.KindInvoice, ID: other.ID, AmountCents: 100}}})
	if code(err) != "allocation_mismatch" {
		t.Fatalf("site mismatch: %v", err)
	}
	if inv, _ := e.Invoices.Load(ctx, other.ID); inv.PaidCents != 0 {
		t.Fatal("mismatch not rolled back")
	}
}

// TestFailedPaymentRollsBack: when the audit record, written last, is refused, nothing of the
// payment remains: settled invoice, payment, journal entry and number, event.
func TestFailedPaymentRollsBack(t *testing.T) {
	e := testenv.New(t)
	ctx := testenv.As(testenv.Treasurer)
	inv := e.Issued(t, e.Company(t).ID)
	in := payment.Input{SiteID: "paris", Date: "2026-10-08", Method: "transfer", Incoming: true, AmountCents: 1000,
		Allocations: []payment.Allocation{{Kind: payment.KindInvoice, ID: inv.ID, AmountCents: 1000}}}
	rejectAudit := func(validator bson.M) {
		t.Helper()
		if err := e.DB.RunCommand(ctx, bson.D{{Key: "collMod", Value: outbox.Collection}, {Key: "validator", Value: validator}}).Err(); err != nil {
			t.Fatal(err)
		}
	}
	state := func() map[string][]bson.M {
		t.Helper()
		out := map[string][]bson.M{}
		for _, c := range []*mongo.Collection{e.Store.Invoices, e.Store.Payments, e.Store.Journal, e.Store.Counters, e.DB.Collection(outbox.Collection)} {
			docs, err := mongox.Find[bson.M](ctx, c, bson.D{})
			if err != nil {
				t.Fatal(err)
			}
			out[c.Name()] = docs
		}
		return out
	}
	before := state()
	rejectAudit(bson.M{"topic": bson.M{"$ne": audit.Topic}})
	if _, err := e.Payments.Record(ctx, in); problem.From(err).Status != http.StatusServiceUnavailable {
		t.Fatalf("payment without audit: %v", err)
	}
	for name, docs := range state() {
		if !reflect.DeepEqual(docs, before[name]) {
			t.Errorf("%s changed: %d documents, %d before", name, len(docs), len(before[name]))
		}
	}
	rejectAudit(bson.M{})
	if _, err := e.Payments.Record(ctx, in); err != nil {
		t.Fatalf("same payment once audited: %v", err)
	}
}

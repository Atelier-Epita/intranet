package purchase_test

import (
	"context"
	"encoding/json"
	"testing"

	"go.mongodb.org/mongo-driver/v2/bson"

	"github.com/Atelier-Epita/intranet/pkg/authzclient"
	"github.com/Atelier-Epita/intranet/pkg/problem"
	"github.com/Atelier-Epita/intranet/services/finance/internal/ledger"
	"github.com/Atelier-Epita/intranet/services/finance/internal/money"
	"github.com/Atelier-Epita/intranet/services/finance/internal/party"
	"github.com/Atelier-Epita/intranet/services/finance/internal/payment"
	"github.com/Atelier-Epita/intranet/services/finance/internal/purchase"
	"github.com/Atelier-Epita/intranet/services/finance/internal/store"
	"github.com/Atelier-Epita/intranet/services/finance/internal/testenv"
)

const item = "01J9ZQ3V5W6X7Y8Z9A0B1C2D3E"

func code(err error) string { return problem.From(err).Code }

func request(t *testing.T, e *testenv.Env, supplierID string) purchase.Purchase {
	t.Helper()
	ctx := testenv.As(testenv.Member)
	p, err := e.Purchases.Prepare(ctx, purchase.Input{SiteID: "paris", SupplierID: supplierID, Title: "Filament PLA",
		Lines: []purchase.Line{
			{Line: money.Line{Description: "PLA 1 kg", Quantity: 3000, Unit: "kg", UnitPriceCents: 1999, VATRateBP: 2000, DiscountBP: 1000}, ItemID: item},
			{Line: money.Line{Description: "Port", Quantity: 1000, UnitPriceCents: 590, VATRateBP: 2000}},
		}})
	if err == nil {
		p, err = e.Purchases.Create(ctx, p)
	}
	if err != nil {
		t.Fatal(err)
	}
	return p
}

func TestWorkflow(t *testing.T) {
	e := testenv.New(t)
	ctx := testenv.As(testenv.Treasurer)
	sup, err := e.Suppliers.Create(ctx, party.Input{Kind: party.KindCompany, Name: "Filaments SA"})
	if err != nil {
		t.Fatal(err)
	}
	p := request(t, e, "")
	if p.Status != purchase.StatusRequested || p.Totals.NetCents != 5397+590 || p.RequestedBy != testenv.Member {
		t.Fatalf("request %+v", p)
	}
	if _, err := e.Purchases.Receive(ctx, p, purchase.ReceiveInput{}); code(err) != "invalid_transition" {
		t.Fatalf("receive before approval: %v", err)
	}
	p, err = e.Purchases.Update(testenv.As(testenv.Member), p, purchase.Input{SupplierID: sup.ID, Title: "Filament PLA",
		Lines: []purchase.Line{{Line: money.Line{Description: "PLA 1 kg", Quantity: 3000, Unit: "kg", UnitPriceCents: 1999, VATRateBP: 2000, DiscountBP: 1000}, ItemID: item}}})
	if err != nil {
		t.Fatal(err)
	}
	if p, err = e.Purchases.Move(ctx, p, purchase.StatusApproved, purchase.Decision{Comment: "OK"}); err != nil || p.ApprovedBy != testenv.Treasurer {
		t.Fatalf("approve %v", err)
	}
	if _, err := e.Purchases.Update(ctx, p, purchase.Input{}); code(err) != "purchase_locked" {
		t.Fatal("edited after approval")
	}
	if p, err = e.Purchases.Move(ctx, p, purchase.StatusOrdered, purchase.Decision{}); err != nil {
		t.Fatal(err)
	}
	if _, err := e.Purchases.AttachInvoice(ctx, p, purchase.InvoiceInput{Reference: "FAC-1", Date: "2026-10-07"}); code(err) != "invalid_transition" {
		t.Fatalf("invoice before reception: %v", err)
	}
	if p, err = e.Purchases.Receive(ctx, p, purchase.ReceiveInput{Lines: []purchase.ReceiveLine{{LineID: "1", QuantityMilli: 1000}}}); err != nil {
		t.Fatal(err)
	}
	if p.Status != purchase.StatusPartiallyReceived || p.Lines[0].ReceivedMilli != 1000 || !p.Committed() || p.ReceivedAt != nil {
		t.Fatalf("partial %+v", p)
	}
	if _, err := e.Purchases.AttachInvoice(ctx, p, purchase.InvoiceInput{Reference: "FAC-1", Date: "2026-10-07"}); code(err) != "invalid_transition" {
		t.Fatalf("invoice before full reception: %v", err)
	}
	if p, err = e.Purchases.Receive(ctx, p, purchase.ReceiveInput{}); err != nil || p.Status != purchase.StatusReceived || len(p.Receipts) != 2 {
		t.Fatalf("rest %v %+v", err, p)
	}
	if _, err := e.Purchases.Receive(ctx, p, purchase.ReceiveInput{}); code(err) != "invalid_transition" {
		t.Fatal("received twice")
	}
	evs := e.Published(t, "finance.purchase.v1", purchase.EventReceived)
	if len(evs) != 2 {
		t.Fatalf("received events %+v", evs)
	}
	// 3 kg at 19.99 − 10 % = 53.97 net → 17.99 per kg; 1 kg then the 2 remaining.
	for i, want := range []int64{1000, 2000} {
		var data purchase.ReceivedData
		if json.Unmarshal(evs[i].Data, &data) != nil || len(data.Lines) != 1 || data.ReceiptSeq != i+1 {
			t.Fatalf("received event %+v", data)
		}
		if l := data.Lines[0]; l.ItemID != item || l.Quantity != float64(want)/1000 || l.QuantityMilli != want || l.UnitCostCents != 1799 || l.LineID != "1" {
			t.Fatalf("received line %+v", l)
		}
	}
	if _, err := e.Purchases.AttachInvoice(ctx, p, purchase.InvoiceInput{}); problem.From(err).Fields["reference"] == "" {
		t.Fatal("invoice validation")
	}
	if p, err = e.Purchases.AttachInvoice(ctx, p, purchase.InvoiceInput{Reference: "FAC-1", Date: "2026-10-07"}); err != nil {
		t.Fatal(err)
	}
	entries, _ := store.Find[ledger.Entry](context.Background(), e.Store.Journal, bson.D{{Key: "source.id", Value: p.ID}})
	if len(entries) != 1 || !entries[0].Balanced() || entries[0].Journal != "AC" {
		t.Fatalf("purchase entry %+v", entries)
	}
	if !p.Committed() || p.Status != purchase.StatusInvoiced || p.SupplierCode != sup.AccountCode {
		t.Fatalf("invoiced %+v", p)
	}
	pay := payment.Input{SiteID: "paris", Date: "2026-10-08", Method: "transfer", AmountCents: p.GrossCents,
		Allocations: []payment.Allocation{{Kind: payment.KindPurchase, ID: p.ID, AmountCents: p.GrossCents}}}
	if _, err := e.Payments.Record(ctx, pay); err != nil {
		t.Fatal(err)
	}
	if _, err := e.Payments.Record(ctx, pay); code(err) != "allocation_mismatch" {
		t.Fatalf("paid twice: %v", err)
	}
	if got, _ := e.Purchases.Load(ctx, p.ID); got.Status != purchase.StatusPaid || len(got.Parents()) != 1 {
		t.Fatalf("paid %+v", got)
	}
	for _, query := range []string{"sa", "fac 1"} { // supplier name, supplier invoice reference
		got, err := e.Purchases.List(ctx, purchase.Filter{Scope: authzclient.Scope{All: true}, Query: query}, "", 10)
		if err != nil || len(got) != 1 {
			t.Fatalf("search %q: %v %d", query, err, len(got))
		}
	}
}

func TestReceiveValidation(t *testing.T) {
	e := testenv.New(t)
	ctx := testenv.As(testenv.Treasurer)
	p := request(t, e, "")
	p, err := e.Purchases.Move(ctx, p, purchase.StatusApproved, purchase.Decision{})
	if err != nil {
		t.Fatal(err)
	}
	bad := purchase.ReceiveInput{Lines: []purchase.ReceiveLine{{LineID: "9", QuantityMilli: 1}, {LineID: "1", QuantityMilli: 3001},
		{LineID: "2", QuantityMilli: 1}, {LineID: "2", QuantityMilli: 1}}}
	f := problem.From(func() error { _, err := e.Purchases.Receive(ctx, p, bad); return err }()).Fields
	if f["lines[0].line_id"] == "" || f["lines[1].quantity_milli"] == "" || f["lines[3].line_id"] == "" || f["lines[2].line_id"] != "" {
		t.Fatalf("fields %v", f)
	}
	zero := purchase.ReceiveInput{Lines: []purchase.ReceiveLine{{LineID: "1", QuantityMilli: 0}}}
	if _, err := e.Purchases.Receive(ctx, p, zero); problem.From(err).Fields["lines"] == "" {
		t.Fatal("empty receipt")
	}
	p, err = e.Purchases.Receive(ctx, p, purchase.ReceiveInput{Lines: []purchase.ReceiveLine{{LineID: "2", QuantityMilli: 1000}}})
	if err != nil || p.Status != purchase.StatusPartiallyReceived {
		t.Fatal(err)
	}
	evs := e.Published(t, "finance.purchase.v1", purchase.EventReceived)
	var data purchase.ReceivedData
	if len(evs) != 1 || json.Unmarshal(evs[0].Data, &data) != nil || len(data.Lines) != 0 {
		t.Fatalf("line without item published %+v", data)
	}
	if (purchase.Purchase{}).Received().ReceiptSeq != 0 {
		t.Fatal("no receipt")
	}
}

func TestRefuseCancelAndList(t *testing.T) {
	e := testenv.New(t)
	ctx := testenv.As(testenv.Treasurer)
	a, b := request(t, e, ""), request(t, e, "")
	if _, err := e.Purchases.Move(ctx, a, purchase.StatusRefused, purchase.Decision{Comment: "Budget épuisé"}); err != nil {
		t.Fatal(err)
	}
	if b, err := e.Purchases.Move(ctx, b, purchase.StatusCancelled, purchase.Decision{}); err != nil || b.Committed() {
		t.Fatal(err)
	}
	mine, err := e.Purchases.List(ctx, purchase.Filter{UserID: testenv.Member, Mine: true}, "", 10)
	if err != nil || len(mine) != 2 {
		t.Fatalf("mine %v %d", err, len(mine))
	}
	own, _ := e.Purchases.List(testenv.As(testenv.Member), purchase.Filter{UserID: testenv.Member}, "", 10)
	none, _ := e.Purchases.List(ctx, purchase.Filter{UserID: testenv.Stranger, Statuses: []string{purchase.StatusRefused}}, "", 10)
	all, _ := e.Purchases.List(ctx, purchase.Filter{Scope: authzclient.Scope{Sites: []string{"paris"}}, Statuses: []string{purchase.StatusRefused}}, "", 10)
	if len(own) != 2 || len(none) != 0 || len(all) != 1 {
		t.Fatalf("lists %d %d %d", len(own), len(none), len(all))
	}
	scope := authzclient.Scope{Sites: []string{"paris"}}
	for query, want := range map[string]int{"filament": 2, "pla": 2, "zzz": 0} {
		if got, err := e.Purchases.List(ctx, purchase.Filter{Scope: scope, Query: query}, "", 10); err != nil || len(got) != want {
			t.Fatalf("search %q: %v %d", query, err, len(got))
		}
	}
	if got, _ := e.Purchases.List(ctx, purchase.Filter{Scope: scope, Statuses: []string{purchase.StatusRefused, purchase.StatusCancelled}}, "", 10); len(got) != 2 {
		t.Fatalf("statuses %d", len(got))
	}
	if _, err := e.Purchases.Load(ctx, "x"); code(err) != "purchase_not_found" {
		t.Fatal("bad id")
	}
	if _, err := e.Purchases.Prepare(ctx, purchase.Input{SiteID: "paris", Title: "x", Account: "401000"}); problem.From(err).Fields["account"] == "" {
		t.Fatal("account validation")
	}
	adj := purchase.Line{Line: money.Line{Kind: money.KindAdjustment, Description: "Remise", Quantity: -1000, UnitPriceCents: 10, VATRateBP: 2000}}
	if _, err := e.Purchases.Prepare(ctx, purchase.Input{SiteID: "paris", Title: "x", Lines: []purchase.Line{adj}}); problem.From(err).Fields["lines[0].kind"] != "oneof" {
		t.Fatal("adjustment line on a purchase")
	}
}

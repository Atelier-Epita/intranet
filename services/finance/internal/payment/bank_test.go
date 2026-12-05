package payment_test

import (
	"context"
	"encoding/json"
	"testing"

	"github.com/twmb/franz-go/pkg/kgo"

	"github.com/Atelier-Epita/intranet/pkg/cloudevent"
	"github.com/Atelier-Epita/intranet/services/finance/internal/invoice"
	"github.com/Atelier-Epita/intranet/services/finance/internal/payment"
	"github.com/Atelier-Epita/intranet/services/finance/internal/purchase"
	"github.com/Atelier-Epita/intranet/services/finance/internal/testenv"
)

func record(t *testing.T, typ string, data any) *kgo.Record {
	t.Helper()
	ev, err := cloudevent.New(context.Background(), "bank-sync", typ, "tx", data)
	if err != nil {
		t.Fatal(err)
	}
	b, _ := json.Marshal(ev)
	return &kgo.Record{Topic: "bank.transaction.v1", Value: b}
}

func tx(id string, amount int64, remittance string) map[string]any {
	return map[string]any{"transaction_id": id, "account_id": "acc1", "site_id": "paris", "amount_cents": amount,
		"currency": "EUR", "booking_date": "2026-10-09", "counterparty": "ACME", "remittance": remittance}
}

func TestBankMatching(t *testing.T) {
	e := testenv.New(t)
	c := e.Company(t)
	ctx := testenv.As(testenv.Treasurer)
	a := e.Issued(t, c.ID)                                        // F-PARIS-2026-0001, 141.76
	b := e.Issued(t, c.ID, testenv.Line("Autre", 1, 50000, 2000)) // F-PARIS-2026-0002, 600.00
	h := payment.Handler(e.Payments, testenv.Logger())
	recs := []*kgo.Record{
		{Value: []byte("garbage")},
		record(t, "bank.connection.created", map[string]any{}),
		record(t, payment.EventImported, map[string]any{"transaction_id": ""}),
		record(t, payment.EventImported, tx("t-amount", 14176, "VIR ACME")),
		record(t, payment.EventImported, tx("t-number", 30000, "Reglement facture f paris 2026 0002 acompte")),
		record(t, payment.EventImported, tx("t-none", 999, "???")),
		record(t, payment.EventImported, tx("t-amount", 14176, "duplicate delivery")),
	}
	for _, r := range recs {
		if err := h(context.Background(), r); err != nil {
			t.Fatal(err)
		}
	}
	byAmount, err := e.Payments.LoadTransaction(ctx, "t-amount")
	if err != nil || byAmount.Status != payment.TxSuggested || len(byAmount.Suggestions) != 1 || byAmount.Suggestions[0].ID != a.ID {
		t.Fatalf("amount suggestion %+v %v", byAmount, err)
	}
	byNumber, _ := e.Payments.LoadTransaction(ctx, "t-number")
	if len(byNumber.Suggestions) != 1 || byNumber.Suggestions[0].ID != b.ID || byNumber.Suggestions[0].AmountCents != 30000 {
		t.Fatalf("number suggestion %+v", byNumber.Suggestions)
	}
	none, _ := e.Payments.LoadTransaction(ctx, "t-none")
	if none.Status != payment.TxNew {
		t.Fatalf("no suggestion %+v", none)
	}
	if _, err := e.Payments.Confirm(ctx, none, nil, ""); code(err) != "validation_failed" {
		t.Fatalf("confirm without suggestion: %v", err)
	}
	p, err := e.Payments.Confirm(ctx, byAmount, nil, "")
	if err != nil || p.BankTransactionID != "t-amount" {
		t.Fatalf("confirm %v", err)
	}
	if inv, _ := e.Invoices.Load(ctx, a.ID); inv.Status != invoice.StatusPaid {
		t.Fatalf("invoice %s", inv.Status)
	}
	if _, err := e.Payments.Confirm(ctx, byAmount, nil, ""); code(err) != "transaction_not_open" {
		t.Fatalf("double confirm: %v", err)
	}
	if _, err := e.Payments.Confirm(ctx, byNumber, nil, ""); err != nil {
		t.Fatal(err)
	}
	if inv, _ := e.Invoices.Load(ctx, b.ID); inv.Status != invoice.StatusPartiallyPaid || inv.PaidCents != 30000 {
		t.Fatalf("partial %+v", inv)
	}
	if err := e.Payments.Ignore(ctx, none); err != nil {
		t.Fatal(err)
	}
	if err := e.Payments.Ignore(ctx, none); code(err) != "transaction_not_open" {
		t.Fatal("ignore twice")
	}
	list, _ := e.Payments.ListTransactions(ctx, payment.TxFilter{Sites: []string{"paris"}, Status: payment.TxReconciled}, "", 10)
	if len(list) != 2 {
		t.Fatalf("reconciled %d", len(list))
	}
	if _, err := e.Payments.LoadTransaction(ctx, "missing"); code(err) != "transaction_not_found" {
		t.Fatal("missing transaction")
	}
}

func TestOutgoingSuggestions(t *testing.T) {
	e := testenv.New(t)
	ctx := testenv.As(testenv.Treasurer)
	p, _ := e.Purchases.Prepare(ctx, purchase.Input{SiteID: "paris", Title: "Vis", Lines: []purchase.Line{{Line: testenv.Line("Vis", 1, 1000, 2000)}}})
	p, _ = e.Purchases.Create(ctx, p)
	if _, err := e.Store.Purchases.UpdateOne(context.Background(), map[string]any{"_id": p.ID}, map[string]any{"$set": map[string]any{"status": purchase.StatusInvoiced}}); err != nil {
		t.Fatal(err)
	}
	sg, err := e.Payments.Suggest(ctx, payment.Transaction{SiteID: "paris", AmountCents: -1200, Currency: "EUR"})
	if err != nil || len(sg) != 1 || sg[0].Kind != payment.KindPurchase {
		t.Fatalf("outgoing %+v %v", sg, err)
	}
	out := payment.Input{SiteID: "paris", Date: "2026-10-09", Method: "transfer", AmountCents: 1200,
		Allocations: []payment.Allocation{{Kind: payment.KindPurchase, ID: p.ID, AmountCents: 1200}}}
	in := out
	in.Incoming = true
	if _, err := e.Payments.Record(ctx, in); code(err) != "allocation_mismatch" {
		t.Fatalf("incoming purchase payment: %v", err)
	}
	if _, err := e.Payments.Record(ctx, out); err != nil {
		t.Fatal(err)
	}
	if p, _ = e.Purchases.Load(ctx, p.ID); p.Status != purchase.StatusPaid {
		t.Fatalf("purchase %s", p.Status)
	}
	if sg, _ := e.Payments.Suggest(ctx, payment.Transaction{SiteID: "paris", AmountCents: 100, Currency: "USD"}); len(sg) != 0 {
		t.Fatal("foreign currency matched")
	}
}

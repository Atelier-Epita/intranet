package payment_test

import (
	"bytes"
	"context"
	"encoding/base64"
	"testing"

	"go.mongodb.org/mongo-driver/v2/bson"

	"github.com/Atelier-Epita/intranet/pkg/cryptox"
	"github.com/Atelier-Epita/intranet/pkg/testkit"
	"github.com/Atelier-Epita/intranet/services/finance/internal/invoice"
	"github.com/Atelier-Epita/intranet/services/finance/internal/money"
	"github.com/Atelier-Epita/intranet/services/finance/internal/payment"
	"github.com/Atelier-Epita/intranet/services/finance/internal/testenv"
)

// stored returns the raw document of a bank transaction.
func stored(t *testing.T, e *testenv.Env, id string) []byte {
	t.Helper()
	raw, err := e.Store.Transactions.FindOne(context.Background(), bson.D{{Key: "_id", Value: id}}).Raw()
	if err != nil {
		t.Fatal(err)
	}
	return raw
}

// TestTextsSealed: the texts of an event (sealed, or in clear from an older bank-sync) are sealed at rest and still
// match by name, counterparty history and category.
func TestTextsSealed(t *testing.T) {
	e := testenv.New(t)
	ctx := testenv.As(testenv.Treasurer)
	h := payment.Handler(e.Payments, testkit.Logger())
	// The KEK was changed since the event was published.
	former, err := cryptox.NewAESKEK(bytes.Repeat([]byte{1}, 32))
	if err != nil {
		t.Fatal(err)
	}
	e.Payments.KEK = e.KEK.WithDecryptOnly(former)
	wrapped, err := former.Wrap([]byte(`{"counterparty":"Jeanne Dupont","remittance":"Loyer atelier"}`))
	if err != nil {
		t.Fatal(err)
	}
	sealed := tx("t-sealed", 1234, "")
	delete(sealed, "counterparty")
	delete(sealed, "remittance")
	sealed["texts"] = former.ID() + ":" + base64.StdEncoding.EncodeToString(wrapped)
	clear := tx("t-clear", 777, "Loyer atelier")
	clear["counterparty"] = "Jeanne Dupont"
	if err := h(context.Background(), record(t, payment.EventImported, sealed)); err != nil {
		t.Fatal(err)
	}
	first, err := e.Payments.LoadTransaction(ctx, "t-sealed")
	if err != nil || first.Counterparty != "Jeanne Dupont" || first.Remittance != "Loyer atelier" {
		t.Fatalf("opened %+v %v", first, err)
	}
	if err := e.Payments.SetCategory(ctx, first, "frais-divers"); err != nil {
		t.Fatal(err)
	}
	if err := h(context.Background(), record(t, payment.EventImported, clear)); err != nil {
		t.Fatal(err)
	}
	list, err := e.Payments.ListTransactions(ctx, payment.TxFilter{Site: "paris"}, "", 10)
	if err != nil || len(list) != 2 {
		t.Fatalf("list %v %v", list, err)
	}
	for _, got := range list {
		if got.Counterparty != "Jeanne Dupont" || got.Remittance != "Loyer atelier" {
			t.Errorf("listed %+v", got)
		}
		if raw := bytes.ToLower(stored(t, e, got.ID)); bytes.Contains(raw, []byte("dupont")) || bytes.Contains(raw, []byte("loyer")) {
			t.Errorf("%s stored in clear", got.ID)
		}
		if got.ID == "t-clear" && got.Category != "frais-divers" {
			t.Errorf("history of the counterparty lost: %+v", got)
		}
	}
	broken := tx("t-broken", 1, "")
	broken["texts"] = e.KEK.ID() + ":" + base64.StdEncoding.EncodeToString([]byte("another key"))
	if err := h(context.Background(), record(t, payment.EventImported, broken)); err == nil {
		t.Error("an event sealed with another key is lost")
	}
}

// TestSealStored: the transactions stored in clear stay readable, and are sealed at start-up.
func TestSealStored(t *testing.T) {
	e := testenv.New(t)
	ctx := testenv.As(testenv.Treasurer)
	old := payment.Transaction{ID: "old", AccountID: "acc1", SiteID: "paris", AmountCents: 100, Currency: "EUR", BookingDate: "2026-03-01",
		Counterparty: "Jeanne Dupont", CounterpartyKey: "jeanne dupont", Remittance: "Loyer\natelier", Status: payment.TxNew}
	if _, err := e.Store.Transactions.InsertMany(context.Background(), []payment.Transaction{old, {ID: "empty", SiteID: "paris"}}); err != nil {
		t.Fatal(err)
	}
	for _, want := range []int{1, 0} {
		if got, err := e.Payments.LoadTransaction(ctx, "old"); err != nil || got.Counterparty != old.Counterparty || got.Remittance != old.Remittance {
			t.Fatalf("read %+v %v", got, err)
		}
		if n, err := e.Payments.SealStored(ctx); err != nil || n != want {
			t.Fatalf("sealed %d %v, want %d", n, err, want)
		}
	}
	if raw := bytes.ToLower(stored(t, e, "old")); bytes.Contains(raw, []byte("dupont")) || bytes.Contains(raw, []byte("loyer")) {
		t.Fatal("still in clear")
	}
}

// TestReconcileOnlyWhatTheBankMoved: a payment differing from its bank transaction, or a foreign currency, is refused.
func TestReconcileOnlyWhatTheBankMoved(t *testing.T) {
	e := testenv.New(t)
	ctx := testenv.As(testenv.Treasurer)
	inv := e.Issued(t, e.Company(t).ID)
	h := payment.Handler(e.Payments, testkit.Logger())
	usd := tx("usd", 1000, "")
	usd["currency"] = "USD"
	for _, d := range []map[string]any{tx("in", 1000, ""), tx("out", -1000, ""), usd} {
		if err := h(context.Background(), record(t, payment.EventImported, d)); err != nil {
			t.Fatal(err)
		}
	}
	pay := func(id, date string, amount int64) error {
		_, err := e.Payments.Record(ctx, payment.Input{SiteID: "paris", Date: date, Method: "transfer", Incoming: true, AmountCents: amount, BankTransactionID: id,
			Allocations: []payment.Allocation{{Kind: payment.KindInvoice, ID: inv.ID, AmountCents: amount}}})
		return err
	}
	for _, tc := range []struct {
		id, date string
		amount   int64
		want     string
	}{
		{"in", "2026-10-09", 999, "transaction_mismatch"},
		{"in", "2026-10-08", 1000, "transaction_mismatch"},
		{"out", "2026-10-09", 1000, "transaction_mismatch"},
		{"usd", "2026-10-09", 1000, "currency_not_supported"},
	} {
		if err := pay(tc.id, tc.date, tc.amount); code(err) != tc.want {
			t.Errorf("%+v: %v", tc, err)
		}
	}
	foreign, _ := e.Payments.LoadTransaction(ctx, "usd")
	if _, err := e.Payments.Confirm(ctx, foreign, []payment.Allocation{{Kind: payment.KindInvoice, ID: inv.ID, AmountCents: 1000}}, ""); code(err) != "currency_not_supported" {
		t.Errorf("confirm: %v", err)
	}
	if err := pay("in", "2026-10-09", 1000); err != nil {
		t.Error(err)
	}
}

// TestRefundWithinWhatWasPaid: credit notes only refund what the customer paid in excess, all together.
func TestRefundWithinWhatWasPaid(t *testing.T) {
	e := testenv.New(t)
	ctx := testenv.As(testenv.Treasurer)
	settle := func(id string, amount int64, incoming bool) error {
		_, err := e.Payments.Record(ctx, payment.Input{SiteID: "paris", Date: "2026-10-09", Method: "transfer", Incoming: incoming, AmountCents: amount,
			Allocations: []payment.Allocation{{Kind: payment.KindInvoice, ID: id, AmountCents: amount}}})
		return err
	}
	inv := e.Issued(t, e.Company(t).ID, testenv.Line("A", 1, 50000, 2000)) // 600.00
	if err := settle(inv.ID, 40000, true); err != nil {
		t.Fatal(err)
	}
	inv, _ = e.Invoices.Load(ctx, inv.ID)
	credit := func(cents int64) string {
		t.Helper()
		cn, err := e.Invoices.CreditNote(ctx, inv, creditOf(cents))
		if err == nil {
			cn, err = e.Invoices.Issue(ctx, cn)
		}
		if err != nil {
			t.Fatal(err)
		}
		inv, _ = e.Invoices.Load(ctx, inv.ID)
		return cn.ID
	}
	unpaid := credit(10000) // 120.00: still less than what is due
	if err := settle(unpaid, 1, false); code(err) != "refund_exceeds_payment" {
		t.Fatalf("refund of an unpaid part: %v", err)
	}
	rest := credit(40000) // 480.00: everything is credited, 400.00 were paid
	if err := settle(rest, 40001, false); code(err) != "refund_exceeds_payment" {
		t.Fatalf("refund above what was paid: %v", err)
	}
	if err := settle(rest, 35000, false); err != nil {
		t.Fatal(err)
	}
	if err := settle(unpaid, 5001, false); code(err) != "refund_exceeds_payment" {
		t.Fatalf("second note above the rest: %v", err)
	}
	if err := settle(unpaid, 5000, false); err != nil {
		t.Fatal(err)
	}
}

func creditOf(cents int64) invoice.CreditInput {
	return invoice.CreditInput{Lines: []money.Line{testenv.Line("Remise", 1, cents, 2000)}}
}

// TestTextsBoundToTheirTransaction: the sealed text of a transaction cannot be moved to another one of the account.
func TestTextsBoundToTheirTransaction(t *testing.T) {
	e := testenv.New(t)
	ctx := testenv.As(testenv.Treasurer)
	h := payment.Handler(e.Payments, testkit.Logger())
	for id, text := range map[string]string{"t-one": "Loyer", "t-two": "Don"} {
		if err := h(context.Background(), record(t, payment.EventImported, tx(id, 100, text))); err != nil {
			t.Fatal(err)
		}
	}
	moved := bson.Raw(stored(t, e, "t-one")).Lookup("remittance").StringValue()
	if !cryptox.Sealed(moved) {
		t.Fatalf("stored in clear: %q", moved)
	}
	if _, err := e.Store.Transactions.UpdateOne(ctx, bson.D{{Key: "_id", Value: "t-two"}},
		bson.D{{Key: "$set", Value: bson.D{{Key: "remittance", Value: moved}}}}); err != nil {
		t.Fatal(err)
	}
	if got, err := e.Payments.LoadTransaction(ctx, "t-two"); err == nil {
		t.Fatalf("a moved text was opened: %+v", got)
	}
}

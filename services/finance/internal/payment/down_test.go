package payment_test

import (
	"testing"

	"github.com/Atelier-Epita/intranet/services/finance/internal/payment"
	"github.com/Atelier-Epita/intranet/services/finance/internal/testenv"
)

// TestStoreDown checks that a store outage surfaces as an error instead of a panic.
func TestStoreDown(t *testing.T) {
	e := testenv.New(t)
	ctx := testenv.As(testenv.Treasurer)
	c := e.Company(t)
	inv := e.Issued(t, c.ID)
	tr := payment.Transaction{ID: "t1", AccountID: "a", SiteID: "paris", AmountCents: 1000, Currency: "EUR",
		BookingDate: "2026-10-09", Counterparty: "ACME", Remittance: "x"}
	if err0 := e.Payments.Ingest(ctx, tr); err0 != nil {
		t.Fatal(err0)
	}
	tr, err0 := e.Payments.LoadTransaction(ctx, "t1")
	if err0 != nil {
		t.Fatal(err0)
	}
	e.Store.Client.Disconnect(ctx) //nolint:errcheck
	var err error
	check := func(name string) {
		t.Helper()
		if err == nil {
			t.Errorf("%s: want error with the store down", name)
		}
	}
	_, err = e.Payments.Load(ctx, "x")
	check("Load")
	_, err = e.Payments.List(ctx, payment.Filter{}, "", 10)
	check("List")
	_, err = e.Payments.LoadTransaction(ctx, "x")
	check("LoadTransaction")
	_, err = e.Payments.ListTransactions(ctx, payment.TxFilter{}, "", 10)
	check("ListTransactions")
	_, err = e.Payments.Reclassify(ctx, "paris", "", 10)
	check("Reclassify")
	_, err = e.Payments.Provisional(ctx, []string{"x"})
	check("Provisional")
	err = e.Payments.Ingest(ctx, payment.Transaction{ID: "t2", SiteID: "paris", AmountCents: 1, Currency: "EUR", BookingDate: "2026-10-09"})
	check("Ingest")
	_, err = e.Payments.Confirm(ctx, tr, []payment.Allocation{{Kind: payment.KindInvoice, ID: inv.ID, AmountCents: 1000}}, "transfer")
	check("Confirm")
	err = e.Payments.Ignore(ctx, tr)
	check("Ignore")
	err = e.Payments.SetCategory(ctx, tr, "sous-traitance")
	check("SetCategory")
	_, err = e.Payments.Suggest(ctx, tr)
	check("Suggest")
	_, err = e.Payments.Record(ctx, payment.Input{SiteID: "paris", Date: "2026-10-09", Method: "transfer", Incoming: true, AmountCents: 1000,
		Allocations: []payment.Allocation{{Kind: payment.KindInvoice, ID: inv.ID, AmountCents: 1000}}})
	check("Record")
}

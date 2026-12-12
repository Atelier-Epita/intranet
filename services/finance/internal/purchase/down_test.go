package purchase_test

import (
	"testing"

	"github.com/Atelier-Epita/intranet/services/finance/internal/money"
	"github.com/Atelier-Epita/intranet/services/finance/internal/party"
	"github.com/Atelier-Epita/intranet/services/finance/internal/purchase"
	"github.com/Atelier-Epita/intranet/services/finance/internal/settings"
	"github.com/Atelier-Epita/intranet/services/finance/internal/testenv"
)

// TestStoreDown checks that a store outage surfaces as an error instead of a panic.
func TestStoreDown(t *testing.T) {
	e := testenv.New(t)
	ctx := testenv.As(testenv.Treasurer)
	sup, err0 := e.Suppliers.Create(ctx, party.Input{Kind: party.KindCompany, Name: "Filaments SA"})
	if err0 != nil {
		t.Fatal(err0)
	}
	in := purchase.Input{SiteID: "paris", SupplierID: sup.ID, Title: "PLA",
		Lines: []purchase.Line{{Line: money.Line{Description: "PLA", Quantity: 1000, UnitPriceCents: 1200, VATRateBP: 2000}}}}
	p, err0 := e.Purchases.Prepare(ctx, in)
	if err0 == nil {
		p, err0 = e.Purchases.Create(ctx, p)
	}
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
	_, err = e.Purchases.Load(ctx, "x")
	check("Load")
	_, err = e.Purchases.List(ctx, purchase.Filter{}, "", 10)
	check("List")
	_, _, err = e.Purchases.Settle(ctx, settings.Defaults(), "x", "paris", 100, false)
	check("Settle")
	_, err = e.Purchases.Create(ctx, p)
	check("Create")
	_, err = e.Purchases.Update(ctx, p, in)
	check("Update")
	_, err = e.Purchases.Move(ctx, p, purchase.StatusApproved, purchase.Decision{})
	check("Move")
	_, err = e.Purchases.Receive(ctx, p, purchase.ReceiveInput{})
	check("Receive")
	_, err = e.Purchases.AttachInvoice(ctx, p, purchase.InvoiceInput{Reference: "F", Date: "2026-10-07"})
	check("AttachInvoice")
}

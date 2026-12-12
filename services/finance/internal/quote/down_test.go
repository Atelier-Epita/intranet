package quote_test

import (
	"testing"

	"github.com/Atelier-Epita/intranet/services/finance/internal/money"
	"github.com/Atelier-Epita/intranet/services/finance/internal/quote"
	"github.com/Atelier-Epita/intranet/services/finance/internal/testenv"
)

// TestStoreDown checks that a store outage surfaces as an error instead of a panic.
func TestStoreDown(t *testing.T) {
	e := testenv.New(t)
	ctx := testenv.As(testenv.Treasurer)
	c := e.Company(t)
	in := quote.Input{SiteID: "paris", Subject: "S", ValidUntil: "2026-11-07", CustomerID: c.ID,
		Lines: []money.Line{testenv.Line("Table", 2, 15000, 2000)}}
	q, err0 := e.Quotes.Prepare(ctx, in)
	if err0 == nil {
		q, err0 = e.Quotes.Create(ctx, q)
	}
	if err0 != nil {
		t.Fatal(err0)
	}
	acc, err0 := e.Quotes.ChangeStatus(ctx, q, quote.StatusSent)
	if err0 == nil {
		acc, err0 = e.Quotes.ChangeStatus(ctx, acc, quote.StatusAccepted)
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
	_, err = e.Quotes.Load(ctx, "x")
	check("Load")
	_, err = e.Quotes.List(ctx, quote.Filter{}, "", 10)
	check("List")
	_, err = e.Quotes.ExpireDue(ctx)
	check("ExpireDue")
	_, err = e.Quotes.Create(ctx, q)
	check("Create")
	_, err = e.Quotes.Update(ctx, q, in)
	check("Update")
	_, err = e.Quotes.ChangeStatus(ctx, q, quote.StatusSent)
	check("ChangeStatus")
	_, _, err = e.Quotes.Convert(ctx, acc)
	check("Convert")
	if e.Quotes.Delete(ctx, q) == nil {
		t.Error("Delete: want error")
	}
}

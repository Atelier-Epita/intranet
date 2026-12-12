package expense_test

import (
	"testing"

	"github.com/Atelier-Epita/intranet/services/finance/internal/expense"
	"github.com/Atelier-Epita/intranet/services/finance/internal/settings"
	"github.com/Atelier-Epita/intranet/services/finance/internal/testenv"
)

// TestStoreDown checks that a store outage surfaces as an error instead of a panic.
func TestStoreDown(t *testing.T) {
	e := testenv.New(t)
	ctx := testenv.As(testenv.Treasurer)
	member := testenv.As(testenv.Member)
	in := expense.Input{SiteID: "paris", Title: "Courses", Date: "2026-10-05", Category: "supplies", AmountCents: 2400, VATCents: 400,
		ReceiptFileIDs: []string{"01J9ZQ3V5W6X7Y8Z9A0B1C2D3E"}}
	x, err0 := e.Expenses.Prepare(member, in)
	if err0 == nil {
		x, err0 = e.Expenses.Create(member, x)
	}
	if err0 != nil {
		t.Fatal(err0)
	}
	sub, err0 := e.Expenses.Submit(member, x)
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
	_, err = e.Expenses.Load(ctx, "x")
	check("Load")
	_, err = e.Expenses.List(ctx, expense.Filter{}, "", 10)
	check("List")
	_, _, err = e.Expenses.Settle(ctx, settings.Defaults(), "x", "paris", 100, false)
	check("Settle")
	_, err = e.Expenses.Create(member, x)
	check("Create")
	_, err = e.Expenses.Update(member, x, in)
	check("Update")
	_, err = e.Expenses.Submit(member, x)
	check("Submit")
	_, err = e.Expenses.Decide(ctx, sub, true, "ok")
	check("Decide")
	if e.Expenses.Delete(member, x) == nil {
		t.Error("Delete: want error")
	}
}

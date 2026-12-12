package budget_test

import (
	"testing"

	"github.com/Atelier-Epita/intranet/services/finance/internal/budget"
	"github.com/Atelier-Epita/intranet/services/finance/internal/testenv"
)

// TestStoreDown checks that a store outage surfaces as an error instead of a panic.
func TestStoreDown(t *testing.T) {
	e := testenv.New(t)
	ctx := testenv.As(testenv.Treasurer)
	in := budget.Input{SiteID: "paris", ProjectID: "01J9ZQ3V5W6X7Y8Z9A0B1C2D3E", Name: "Robot", FiscalYear: 2026, AmountCents: 100000}
	b, err0 := e.Budgets.Prepare(ctx, in)
	if err0 == nil {
		b, err0 = e.Budgets.Create(ctx, b)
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
	_, err = e.Budgets.Load(ctx, "x")
	check("Load")
	_, err = e.Budgets.List(ctx, budget.Filter{}, "", 10)
	check("List")
	_, err = e.Budgets.Top(ctx, budget.Filter{}, 3)
	check("Top")
	e.Budgets.CurrentYear(ctx)
	_, err = e.Budgets.Create(ctx, b)
	check("Create")
	_, err = e.Budgets.Update(ctx, b, in)
	check("Update")
	if e.Budgets.Delete(ctx, b) == nil {
		t.Error("Delete: want error")
	}
}

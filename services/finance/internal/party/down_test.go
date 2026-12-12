package party_test

import (
	"testing"

	"github.com/Atelier-Epita/intranet/services/finance/internal/party"
	"github.com/Atelier-Epita/intranet/services/finance/internal/testenv"
)

// TestStoreDown checks that a store outage surfaces as an error instead of a panic.
func TestStoreDown(t *testing.T) {
	e := testenv.New(t)
	ctx := testenv.As(testenv.Treasurer)
	cust := e.Company(t)
	e.Store.Client.Disconnect(ctx) //nolint:errcheck
	var err error
	check := func(name string) {
		t.Helper()
		if err == nil {
			t.Errorf("%s: want error with the store down", name)
		}
	}
	_, err = e.Customers.Load(ctx, "x")
	check("Load")
	_, err = e.Customers.List(ctx, party.Filter{}, "", 10)
	check("List")
	_, err = e.Customers.Create(ctx, party.Input{Kind: party.KindCompany, Name: "X"})
	check("Create")
	_, err = e.Customers.Update(ctx, cust, party.Input{Kind: party.KindCompany, Name: "Y"})
	check("Update")
	check2 := e.Customers.Delete(ctx, cust)
	if check2 == nil {
		t.Error("Delete: want error")
	}
}

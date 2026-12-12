package summary_test

import (
	"testing"

	"github.com/Atelier-Epita/intranet/pkg/authzclient"
	"github.com/Atelier-Epita/intranet/services/finance/internal/summary"
	"github.com/Atelier-Epita/intranet/services/finance/internal/testenv"
)

// TestStoreDown checks that a store outage surfaces as an error instead of a panic.
func TestStoreDown(t *testing.T) {
	e := testenv.New(t)
	ctx := testenv.As(testenv.Treasurer)
	e.Store.Client.Disconnect(ctx) //nolint:errcheck
	var err error
	check := func(name string) {
		t.Helper()
		if err == nil {
			t.Errorf("%s: want error with the store down", name)
		}
	}
	all := authzclient.Scope{All: true}
	s := &summary.Service{Store: e.Store}
	_, err = s.Unpaid(ctx, all, "", "2026-10-07")
	check("Unpaid")
	_, err = s.PendingPurchases(ctx, all, "")
	check("PendingPurchases")
	_, err = s.PendingExpenses(ctx, all, "", testenv.Treasurer)
	check("PendingExpenses")
	_, err = s.Cashflow(ctx, all, "", "2026-10-07", 3)
	check("Cashflow")
	_, err = s.Aging(ctx, all, "", "2026-10-07")
	check("Aging")
	_, err = s.SpendByCategory(ctx, all, "", "2026-10-07", 3)
	check("SpendByCategory")
}

package budget_test

import (
	"context"
	"testing"

	"github.com/Atelier-Epita/intranet/pkg/authzclient"
	"github.com/Atelier-Epita/intranet/services/finance/internal/budget"
	"github.com/Atelier-Epita/intranet/services/finance/internal/expense"
	"github.com/Atelier-Epita/intranet/services/finance/internal/testenv"
)

func TestTop(t *testing.T) {
	e := testenv.New(t)
	ctx := testenv.As(testenv.Treasurer)
	mk := func(name string, amount int64) budget.Budget {
		b, err := e.Budgets.Prepare(ctx, budget.Input{SiteID: "paris", Name: name, FiscalYear: 2026, AmountCents: amount})
		if err == nil {
			b, err = e.Budgets.Create(ctx, b)
		}
		if err != nil {
			t.Fatal(err)
		}
		return b
	}
	small, large, zero, idle := mk("Petit", 5000), mk("Grand", 1000000), mk("Sans montant", 0), mk("Inactif", 1000)
	member := testenv.As(testenv.Member)
	for _, b := range []budget.Budget{small, large, zero} {
		x, err := e.Expenses.Prepare(member, expense.Input{SiteID: "paris", BudgetID: b.ID, Title: "Taxi", Date: "2026-10-05",
			Category: "transport", AmountCents: 2400})
		if err == nil {
			x, err = e.Expenses.Create(member, x)
		}
		if err == nil {
			x, err = e.Expenses.Submit(member, x)
		}
		if err == nil {
			_, err = e.Expenses.Decide(ctx, x, true, "")
		}
		if err != nil {
			t.Fatal(err)
		}
	}
	if y := e.Budgets.CurrentYear(context.Background()); y != 2026 {
		t.Fatalf("year %d", y)
	}
	top, err := e.Budgets.Top(context.Background(), budget.Filter{Scope: authzclient.Scope{All: true}, Year: 2026}, 3)
	if err != nil || len(top) != 3 || top[0].ID != zero.ID || top[1].ID != small.ID || top[2].ID != large.ID {
		t.Fatalf("top %v %+v", err, top)
	}
	all, _ := e.Budgets.Top(context.Background(), budget.Filter{Scope: authzclient.Scope{All: true}}, 10)
	if len(all) != 4 || all[3].ID != idle.ID {
		t.Fatalf("all %+v", all)
	}
	if b := (budget.Budget{SiteID: "paris", ProjectID: "P"}); len(b.Parents()) != 2 {
		t.Fatal("parents")
	}
}

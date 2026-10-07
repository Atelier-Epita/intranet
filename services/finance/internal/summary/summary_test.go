package summary_test

import (
	"context"
	"testing"
	"time"

	"github.com/Atelier-Epita/intranet/pkg/authzclient"
	"github.com/Atelier-Epita/intranet/services/finance/internal/budget"
	"github.com/Atelier-Epita/intranet/services/finance/internal/expense"
	"github.com/Atelier-Epita/intranet/services/finance/internal/money"
	"github.com/Atelier-Epita/intranet/services/finance/internal/payment"
	"github.com/Atelier-Epita/intranet/services/finance/internal/purchase"
	"github.com/Atelier-Epita/intranet/services/finance/internal/summary"
	"github.com/Atelier-Epita/intranet/services/finance/internal/testenv"
)

var (
	paris = authzclient.Scope{Sites: []string{"paris"}}
	lyon  = authzclient.Scope{Sites: []string{"lyon"}}
)

func TestUnpaid(t *testing.T) {
	e := testenv.New(t)
	ctx := testenv.As(testenv.Treasurer)
	c := e.Company(t)
	a := e.Issued(t, c.ID, testenv.Line("Stickers", 1, 1000, 2000)) // 12.00, due 2026-11-06
	e.Issued(t, c.ID, testenv.Line("Affiches", 2, 1000, 2000))      // 24.00
	e.Draft(t, c.ID, "")
	if _, err := e.Payments.Record(ctx, payment.Input{SiteID: "paris", Date: "2026-10-08", Method: "virement", Incoming: true,
		AmountCents: 500, Allocations: []payment.Allocation{{Kind: payment.KindInvoice, ID: a.ID, AmountCents: 500}}}); err != nil {
		t.Fatal(err)
	}
	s := &summary.Service{Store: e.Store}
	bg := context.Background()
	u, err := s.Unpaid(bg, paris, "", "2026-10-07")
	if err != nil || u.TotalCents != 700+2400 || u.Count != 2 || u.OverdueCount != 0 {
		t.Fatalf("unpaid %+v %v", u, err)
	}
	if u, _ = s.Unpaid(bg, paris, "paris", "2026-11-07"); u.OverdueCount != 2 {
		t.Fatalf("overdue %+v", u)
	}
	if u, _ = s.Unpaid(bg, lyon, "", "2026-11-07"); u != (summary.Unpaid{}) {
		t.Fatalf("other site %+v", u)
	}
	if u, _ = s.Unpaid(bg, paris, "lyon", "2026-11-07"); u.Count != 0 {
		t.Fatalf("site filter %+v", u)
	}
}

func TestPendingAndTopBudgets(t *testing.T) {
	e := testenv.New(t)
	member, treasurer := testenv.As(testenv.Member), testenv.As(testenv.Treasurer)
	line := money.Line{Description: "PLA", Quantity: 1000, UnitPriceCents: 10000, VATRateBP: 2000}
	for range 2 {
		p, err := e.Purchases.Prepare(member, purchase.Input{SiteID: "paris", Title: "Filament", Lines: []purchase.Line{{Line: line}}})
		if err == nil {
			_, err = e.Purchases.Create(member, p)
		}
		if err != nil {
			t.Fatal(err)
		}
	}
	in := expense.Input{SiteID: "paris", Title: "Taxi", Date: "2026-10-05", Category: "transport", AmountCents: 2400}
	for _, ctx := range []context.Context{member, treasurer} {
		x, err := e.Expenses.Prepare(ctx, in)
		if err == nil {
			x, err = e.Expenses.Create(ctx, x)
		}
		if err == nil {
			_, err = e.Expenses.Submit(ctx, x)
		}
		if err != nil {
			t.Fatal(err)
		}
	}
	s := &summary.Service{Store: e.Store}
	bg := context.Background()
	if n, err := s.PendingPurchases(bg, paris, "paris"); err != nil || n != 2 {
		t.Fatalf("purchases %d %v", n, err)
	}
	if n, _ := s.PendingPurchases(bg, lyon, ""); n != 0 {
		t.Fatal("purchases of another site")
	}
	if n, err := s.PendingExpenses(bg, paris, "", testenv.Treasurer); err != nil || n != 1 {
		t.Fatalf("expenses without own %d %v", n, err)
	}

	mk := func(name string, amount int64) budget.Budget {
		b, err := e.Budgets.Prepare(treasurer, budget.Input{SiteID: "paris", Name: name, FiscalYear: 2026, AmountCents: amount})
		if err == nil {
			b, err = e.Budgets.Create(treasurer, b)
		}
		if err != nil {
			t.Fatal(err)
		}
		return b
	}
	small, large, empty := mk("Petit", 10000), mk("Grand", 1000000), mk("Vide", 0)
	for _, b := range []budget.Budget{small, large} {
		p, _ := e.Purchases.Prepare(member, purchase.Input{SiteID: "paris", BudgetID: b.ID, Title: "Achat", Lines: []purchase.Line{{Line: line}}})
		p, _ = e.Purchases.Create(member, p)
		if _, err := e.Purchases.Move(treasurer, p, purchase.StatusApproved, purchase.Decision{}); err != nil {
			t.Fatal(err)
		}
	}
	if y := e.Budgets.CurrentYear(bg); y != 2026 {
		t.Fatalf("year %d", y)
	}
	e.Clock.Set(time.Date(2026, 10, 8, 0, 0, 0, 0, time.UTC))
	top, err := e.Budgets.Top(bg, budget.Filter{Scope: paris, Year: 2026}, 2)
	if err != nil || len(top) != 2 || top[0].ID != small.ID || top[1].ID != large.ID {
		t.Fatalf("top %v %+v", err, top)
	}
	all, _ := e.Budgets.Top(bg, budget.Filter{Scope: paris, Year: 2026}, 10)
	if len(all) != 3 || all[2].ID != empty.ID {
		t.Fatalf("all %+v", all)
	}
}

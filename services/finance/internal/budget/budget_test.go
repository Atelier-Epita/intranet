package budget_test

import (
	"testing"

	"github.com/Atelier-Epita/intranet/pkg/authzclient"
	"github.com/Atelier-Epita/intranet/pkg/problem"
	"github.com/Atelier-Epita/intranet/services/finance/internal/budget"
	"github.com/Atelier-Epita/intranet/services/finance/internal/expense"
	"github.com/Atelier-Epita/intranet/services/finance/internal/invoice"
	"github.com/Atelier-Epita/intranet/services/finance/internal/purchase"
	"github.com/Atelier-Epita/intranet/services/finance/internal/testenv"
)

const project = "01J9ZQ3V5W6X7Y8Z9A0B1C2D3E"

func TestConsumption(t *testing.T) {
	e := testenv.New(t)
	ctx := testenv.As(testenv.Treasurer)
	b, err := e.Budgets.Prepare(ctx, budget.Input{SiteID: "paris", ProjectID: project, Name: "Robot", FiscalYear: 2026, AmountCents: 100000})
	if err == nil {
		b, err = e.Budgets.Create(ctx, b)
	}
	if err != nil {
		t.Fatal(err)
	}
	// Committed purchase of the project (100.00 HT), a pending one (ignored) and an approved claim (20.00 HT).
	p, _ := e.Purchases.Prepare(ctx, purchase.Input{SiteID: "paris", ProjectID: project, Title: "Moteurs",
		Lines: []purchase.Line{purchase.LineOf(testenv.Line("Moteur", 2, 5000, 2000))}})
	p, _ = e.Purchases.Create(ctx, p)
	if _, err := e.Purchases.Move(ctx, p, purchase.StatusApproved, purchase.Decision{}); err != nil {
		t.Fatal(err)
	}
	pending, _ := e.Purchases.Prepare(ctx, purchase.Input{SiteID: "paris", ProjectID: project, Title: "Autre",
		Lines: []purchase.Line{purchase.LineOf(testenv.Line("x", 1, 99999, 2000))}})
	_, _ = e.Purchases.Create(ctx, pending)
	x, _ := e.Expenses.Prepare(testenv.As(testenv.Member), expense.Input{SiteID: "paris", BudgetID: b.ID, Title: "Vis", Date: "2026-10-01",
		Category: "equipment", AmountCents: 2400, VATCents: 400})
	x, _ = e.Expenses.Create(ctx, x)
	x, _ = e.Expenses.Submit(ctx, x)
	if _, err := e.Expenses.Decide(ctx, x, true, ""); err != nil {
		t.Fatal(err)
	}
	// Project revenue: an issued invoice of the project.
	c := e.Company(t)
	inv, err := e.Invoices.Issue(ctx, e.Draft(t, c.ID, project))
	if err != nil || inv.Status != invoice.StatusIssued {
		t.Fatal(err)
	}
	got, err := e.Budgets.Load(ctx, b.ID)
	if err != nil {
		t.Fatal(err)
	}
	want := budget.Consumption{CommittedCents: 12000, RevenueCents: 12200, RemainingCents: 88000}
	if *got.Consumption != want {
		t.Fatalf("consumption %+v, want %+v", *got.Consumption, want)
	}
	list, err := e.Budgets.List(ctx, budget.Filter{Scope: authzclient.Scope{All: true}, Site: "paris", Project: project, Year: 2026}, "", 10)
	if err != nil || len(list) != 1 || list[0].Consumption == nil {
		t.Fatalf("list %v %d", err, len(list))
	}
	if got, err = e.Budgets.Update(ctx, got, budget.Input{Name: "Robot v2", FiscalYear: 2026, AmountCents: 5}); err != nil || got.SiteID != "paris" {
		t.Fatal(err)
	}
	if err := e.Budgets.Delete(ctx, got); err != nil {
		t.Fatal(err)
	}
	if _, err := e.Budgets.Load(ctx, b.ID); problem.From(err).Code != "budget_not_found" {
		t.Fatal("deleted budget loaded")
	}
	if _, err := e.Budgets.Prepare(ctx, budget.Input{SiteID: "?", FiscalYear: 1}); len(problem.From(err).Fields) != 3 {
		t.Fatalf("validation %v", err)
	}
}

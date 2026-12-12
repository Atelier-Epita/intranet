package expense_test

import (
	"testing"

	"github.com/Atelier-Epita/intranet/pkg/problem"
	"github.com/Atelier-Epita/intranet/services/finance/internal/expense"
	"github.com/Atelier-Epita/intranet/services/finance/internal/settings"
	"github.com/Atelier-Epita/intranet/services/finance/internal/testenv"
)

func TestExpenseRejections(t *testing.T) {
	e := testenv.New(t)
	ctx := testenv.As(testenv.Member)
	if _, _, err := e.Expenses.Settle(ctx, settings.Defaults(), "missing", "paris", 1, false); problem.From(err).Status != 404 {
		t.Fatalf("settle unknown: %v", err)
	}
	if _, err := e.Expenses.Load(ctx, "missing"); problem.From(err).Status != 404 {
		t.Fatalf("load unknown: %v", err)
	}
	if _, err := e.Expenses.Update(ctx, expense.Expense{Status: expense.StatusDraft}, expense.Input{}); err == nil {
		t.Fatal("update invalid")
	}
}

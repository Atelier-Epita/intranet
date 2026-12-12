package settings

import "testing"

func TestExpenseAccount(t *testing.T) {
	s := Defaults()
	if got := s.ExpenseAccount("meals"); got != "625700" {
		t.Fatalf("meals %s", got)
	}
	if got := s.ExpenseAccount("unknown"); got != s.Accounts.Purchases {
		t.Fatalf("fallback %s", got)
	}
}

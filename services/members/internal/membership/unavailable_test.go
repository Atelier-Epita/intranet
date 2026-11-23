package membership_test

import (
	"context"
	"testing"

	"github.com/Atelier-Epita/intranet/services/members/internal/testenv"
)

func TestStoreUnavailable(t *testing.T) {
	e := testenv.New(t)
	ms := e.Membership
	ctx, cancel := context.WithCancel(testenv.As("admin"))
	cancel()
	calls := map[string]func() error{
		"list statuses": func() error { _, err := ms.ListStatuses(ctx, "", 10); return err },
		"delete status": func() error { return ms.DeleteStatus(ctx, "nope") },
		"list terms":    func() error { _, err := ms.ListTerms(ctx, "m1", "", 10); return err },
		"list mandates": func() error { _, err := ms.ListMandates(ctx, "m1", "", 10); return err },
		"ensure term":   func() error { return ms.EnsureCurrentTerm(ctx, "m1", "active") },
	}
	for name, call := range calls {
		t.Run(name, func(t *testing.T) {
			if err := call(); code(err) != "unavailable" {
				t.Fatalf("got %v, want unavailable", err)
			}
		})
	}
	if n, err := ms.Renew(ctx); err == nil || n != 0 {
		t.Fatalf("renew: %d %v", n, err)
	}
	if err := ms.Seed(ctx); err == nil {
		t.Fatal("seed on a canceled context must fail")
	}
}

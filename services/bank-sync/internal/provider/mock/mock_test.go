package mock

import (
	"context"
	"errors"
	"strings"
	"testing"
	"time"

	"github.com/Atelier-Epita/intranet/services/bank-sync/internal/provider"
)

func TestMock(t *testing.T) {
	m := New()
	now := time.Date(2026, 10, 7, 0, 0, 0, 0, time.UTC)
	m.Now = func() time.Time { return now }
	ctx := context.Background()
	if m.Name() != Name || m.Revoke(ctx, provider.Session{}) != nil {
		t.Fatal("name")
	}
	st, err := m.Start(ctx, provider.Start{ConnectionID: "C1"})
	if err != nil || st.Session.Secret != "mock-C1" || !st.Session.ExpiresAt.Equal(now.AddDate(0, 0, ConsentDays)) {
		t.Fatalf("direct %+v %v", st, err)
	}
	if _, err := m.Start(ctx, provider.Start{Institution: provider.Institution{Name: "LCL"}}); !errors.Is(err, provider.ErrInput) {
		t.Fatal("redirect without URL")
	}
	for _, cb := range []string{"https://x/cb", "https://x/cb?a=1"} {
		st, err = m.Start(ctx, provider.Start{ConnectionID: "C2", State: "s", RedirectURL: cb, Institution: provider.Institution{Name: "LCL"}})
		if err != nil || !strings.HasPrefix(st.AuthURL, cb) || !strings.Contains(st.AuthURL, "code=mock-C2") {
			t.Fatalf("redirect %+v %v", st, err)
		}
	}
	if _, err := m.Complete(ctx, "x"); !errors.Is(err, provider.ErrCredentials) {
		t.Fatal("bad code")
	}
	s, err := m.Complete(ctx, "mock-C2")
	if err != nil || s.Secret != "mock-C2" {
		t.Fatal("complete")
	}
	if _, err := m.Accounts(ctx, provider.Session{Secret: "x"}); !errors.Is(err, provider.ErrCredentials) {
		t.Fatal("bad session")
	}
	a1, _ := m.Accounts(ctx, s)
	a2, _ := m.Accounts(ctx, s)
	if len(a1) != 2 || a1[0].IBAN != a2[0].IBAN || len(a1[0].IBAN) != 27 || a1[0].Balance.AmountCents <= 0 {
		t.Fatalf("accounts %+v", a1)
	}
	from := now.AddDate(0, -1, 0)
	t1, _ := m.Transactions(ctx, s, a1[0].Ref, from, now)
	t2, _ := m.Transactions(ctx, s, a1[0].Ref, from.AddDate(0, 0, 10), now)
	if len(t1) == 0 || len(t2) >= len(t1) || t1[len(t1)-1].ID != t2[len(t2)-1].ID {
		t.Fatalf("deterministic %d %d", len(t1), len(t2))
	}
	seen := map[string]bool{}
	for _, tx := range t1 {
		if seen[tx.ID] || tx.AmountCents == 0 || tx.Currency != "EUR" {
			t.Fatalf("tx %+v", tx)
		}
		seen[tx.ID] = true
	}
}

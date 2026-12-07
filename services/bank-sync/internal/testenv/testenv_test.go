package testenv

import (
	"context"
	"testing"
	"time"

	"github.com/Atelier-Epita/intranet/pkg/arn"
	"github.com/Atelier-Epita/intranet/pkg/authzclient"
	"github.com/Atelier-Epita/intranet/pkg/problem"
	"github.com/Atelier-Epita/intranet/services/bank-sync/internal/bank"
	"github.com/Atelier-Epita/intranet/services/bank-sync/internal/provider"
)

func TestAuthz(t *testing.T) {
	a := NewAuthz()
	target := arn.New("finance", "paris", "account", "A1")
	a.Grant("u1", "p", authzclient.Scope{Sites: []string{"paris"}})
	a.Grant("*", "q", authzclient.Scope{IDs: []string{"A1"}})
	if err := a.Check(context.Background(), "p", target); problem.From(err).Status != 401 {
		t.Fatal("anonymous")
	}
	if a.Check(As("u1"), "p", target) != nil || a.Check(As("u9"), "q", target) != nil || a.Check(As("u9"), "p", target) == nil {
		t.Fatal("scopes")
	}
	if s, _ := a.Lookup(As("u1"), "p"); len(s.Sites) != 1 {
		t.Fatal("lookup")
	}
	a.Err = problem.Forbidden("step up")
	if a.Check(As("u1"), "p", target) == nil {
		t.Fatal("forced error")
	}
	a.Fail = true
	if a.Check(As("u1"), "p", target) == nil {
		t.Fatal("fail check")
	}
	if _, err := a.Lookup(As("u1"), "p"); err == nil {
		t.Fatal("fail lookup")
	}
	if len(a.Targets) != 6 {
		t.Fatalf("targets %v", a.Targets)
	}
}

func TestFakeAndEnv(t *testing.T) {
	e := New(t)
	ctx := Service()
	f := e.Fake
	if f.Name() != FakeName {
		t.Fatal("name")
	}
	if _, err := f.Complete(ctx, "ko"); err == nil {
		t.Fatal("bad code")
	}
	if s, err := f.Complete(ctx, "ok"); err != nil || s.Secret != "session-secret" {
		t.Fatalf("complete %+v %v", s, err)
	}
	if st, err := f.Start(ctx, provider.Start{State: "s"}); err != nil || st.AuthURL == "" || f.LastStart.State != "s" {
		t.Fatalf("start %+v %v", st, err)
	}
	f.Accs = []provider.Account{{Ref: "r"}}
	if accs, _ := f.Accounts(ctx, provider.Session{}); len(accs) != 1 {
		t.Fatal("accounts")
	}
	if _, err := f.Transactions(ctx, provider.Session{}, "r", time.Time{}, time.Time{}); err != nil || len(f.Windows) != 1 {
		t.Fatal("transactions")
	}
	f.TxErr = provider.ErrConsent
	if _, err := f.Transactions(ctx, provider.Session{}, "r", time.Time{}, time.Time{}); err == nil {
		t.Fatal("transactions error")
	}
	if f.Revoke(ctx, provider.Session{Secret: "s"}) != nil || f.Revoked[0] != "s" {
		t.Fatal("revoke")
	}
	c := e.Connect(t, "paris")
	if e.Reload(t, c.ID).Status != bank.StatusActive || len(e.Published(t, bank.ConnectionTopic, bank.EventCreated)) != 1 ||
		len(e.Audits(t, "bank.connection.create")) != 1 || len(e.RawOutbox(t)) != 2 {
		t.Fatal("env helpers")
	}
	before := e.Clock.Now()
	e.Clock.Advance(time.Hour)
	if !e.Clock.Now().Equal(before.Add(time.Hour)) || Logger() == nil {
		t.Fatal("clock")
	}
}

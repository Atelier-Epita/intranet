package testenv

import (
	"context"
	"testing"
	"time"

	"github.com/Atelier-Epita/intranet/pkg/arn"
	"github.com/Atelier-Epita/intranet/pkg/authzclient"
	"github.com/Atelier-Epita/intranet/pkg/principal"
	"github.com/Atelier-Epita/intranet/pkg/problem"
)

func TestAuthz(t *testing.T) {
	a := NewAuthz()
	ev := arn.New("events", "paris", "event", "E1")
	proj := arn.New("projects", "paris", "project", "P1")
	a.Grant("u1", "events.event.update", authzclient.Scope{Sites: []string{"paris"}})
	a.Grant("u2", "events.event.update", authzclient.Scope{Projects: []string{"P1"}})
	a.Grant("*", "events.event.read_private", authzclient.Scope{IDs: []string{"E1"}})
	a.Grant("u3", "events.event.manage_all", authzclient.Scope{All: true})
	ctx := context.Background()
	if err := a.Check(ctx, "events.event.update", ev); problem.From(err).Status != 401 {
		t.Fatal("anonymous")
	}
	if a.Check(As("u1"), "events.event.update", ev) != nil || a.Check(As("u2"), "events.event.update", ev, proj) != nil ||
		a.Check(As("u2"), "events.event.update", ev) == nil || a.Check(As("u9"), "events.event.read_private", ev) != nil {
		t.Fatal("scopes")
	}
	if err := a.Check(As("u3"), "events.event.manage_all", ev); problem.From(err).Code != "admin_mode_required" {
		t.Fatalf("elevated: %v", err)
	}
	admin := principal.WithContext(ctx, principal.Principal{ID: "u3", Kind: principal.KindUser, AdminMode: true})
	if a.Check(admin, "events.event.manage_all", ev) != nil {
		t.Fatal("admin mode")
	}
	if s, _ := a.Lookup(As("u3"), "events.event.manage_all"); s.All {
		t.Fatal("lookup without admin mode")
	}
	if s, _ := a.Lookup(admin, "events.event.manage_all"); !s.All {
		t.Fatal("lookup in admin mode")
	}
	svc := principal.WithContext(ctx, principal.Principal{ID: "events", Kind: principal.KindService})
	if a.Check(svc, "events.event.delete", ev) != nil {
		t.Fatal("service")
	}
	a.Fail = true
	if a.Check(As("u1"), "x", ev) == nil {
		t.Fatal("fail check")
	}
	if _, err := a.Lookup(As("u1"), "x"); err == nil {
		t.Fatal("fail lookup")
	}
	c := &Clock{}
	c.Set(time.Unix(10, 0))
	if !c.Now().Equal(time.Unix(10, 0)) || Logger() == nil {
		t.Fatal("clock")
	}
}

func TestNew(t *testing.T) {
	e := New(t)
	if e.Events == nil || e.Tokens == nil || e.Store == nil {
		t.Fatal("wiring")
	}
}

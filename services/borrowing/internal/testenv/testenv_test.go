package testenv

import (
	"context"
	"testing"
	"time"

	"github.com/Atelier-Epita/intranet/pkg/arn"
	"github.com/Atelier-Epita/intranet/pkg/authzclient"
	"github.com/Atelier-Epita/intranet/pkg/principal"
)

func TestAuthz(t *testing.T) {
	a := NewAuthz()
	a.Grant(Member, "borrowing.sheet.read", authzclient.Scope{Sites: []string{"paris"}})
	a.Grant("*", "borrowing.sheet.read_all", authzclient.Scope{All: true})
	a.Grant(Other, "borrowing.sheet.update", authzclient.Scope{Projects: []string{"P"}})
	target := arn.New("borrowing", "paris", "sheet", "S")
	site := arn.New("settings", "paris", "site", "paris")
	ctx := As(Member)
	if a.Check(ctx, "borrowing.sheet.read", target, site) != nil {
		t.Fatal("site grant")
	}
	if a.Check(ctx, "borrowing.sheet.read", target) == nil || a.Check(context.Background(), "x", target) == nil {
		t.Fatal("denied")
	}
	if a.Check(ctx, "borrowing.sheet.read_all", target) == nil {
		t.Fatal("elevated without admin mode")
	}
	admin := principal.WithContext(ctx, principal.Principal{ID: Member, Kind: principal.KindUser, AdminMode: true})
	if a.Check(admin, "borrowing.sheet.read_all", target) != nil {
		t.Fatal("admin mode")
	}
	if s, _ := a.Lookup(ctx, "borrowing.sheet.read_all"); s.All {
		t.Fatal("elevated lookup")
	}
	if a.Check(As(Other), "borrowing.sheet.update", target, arn.New("projects", "paris", "project", "P")) != nil {
		t.Fatal("project grant")
	}
	a.Fail = true
	if _, err := a.Lookup(ctx, "x"); err == nil || a.Check(ctx, "x", target) == nil {
		t.Fatal("failure")
	}
}

func TestClock(t *testing.T) {
	c := &Clock{T: time.Unix(0, 0)}
	c.Advance(time.Hour)
	if c.Now() != time.Unix(3600, 0) {
		t.Fatal("clock")
	}
	u := NewUpstream(t)
	u.Force("/x", 500)
	u.Force("/x", 0)
	if len(u.Status) != 0 {
		t.Fatal("force")
	}
}

func TestEnv(t *testing.T) {
	e := New(t)
	p := e.Person(t)
	sh := e.Ongoing(t, e.ExternalInput(p.ID, e.Items(2)...))
	if len(e.Events(t, sh.ID)) != 4 || len(e.Audits(t, "borrowing.sheet.approve")) != 1 {
		t.Fatal("events or audits")
	}
	if len(e.Published(t, "borrowing.sheet.v1", "borrowing.sheet.checked_out")) != 1 || len(e.RawOutbox(t)) == 0 {
		t.Fatal("published")
	}
	if e.Photo(sh) == "" || e.MemberInput().Borrower.MemberID != Member {
		t.Fatal("fixtures")
	}
	for _, path := range []string{"/nope", "/blob/missing", "/v1/files/missing", "/v1/inventory/resolve/none", "/v1/detect/qr"} {
		res, err := e.Upstream.Server.Client().Get(e.Upstream.Server.URL + path)
		if err != nil {
			t.Fatal(err)
		}
		_ = res.Body.Close()
		if res.StatusCode < 400 {
			t.Fatalf("%s answered %d", path, res.StatusCode)
		}
	}
}

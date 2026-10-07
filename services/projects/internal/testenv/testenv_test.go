package testenv

import (
	"context"
	"errors"
	"testing"
	"time"

	"github.com/Atelier-Epita/intranet/pkg/arn"
	"github.com/Atelier-Epita/intranet/pkg/authzclient"
	"github.com/Atelier-Epita/intranet/pkg/principal"
	"github.com/Atelier-Epita/intranet/pkg/problem"
	"github.com/Atelier-Epita/intranet/services/projects/internal/clients"
)

func TestAuthz(t *testing.T) {
	a := NewAuthz()
	target := arn.New("projects", "paris", "project", "P1")
	a.Grant("u1", "projects.project.read", authzclient.Scope{Sites: []string{"paris"}})
	a.Grant("*", "projects.project.update", authzclient.Scope{IDs: []string{"P1"}})
	a.Grant("u3", "projects.project.read_all", authzclient.Scope{All: true})
	if err := a.Check(context.Background(), "projects.project.read", target); problem.From(err).Status != 401 {
		t.Fatal("anonymous")
	}
	if a.Check(As("u1"), "projects.project.read", target) != nil || a.Check(As("u9"), "projects.project.update", target) != nil ||
		a.Check(As("u9"), "projects.project.read", target) == nil {
		t.Fatal("scopes")
	}
	if err := a.Check(As("u3"), "projects.project.read_all", target); problem.From(err).Code != "admin_mode_required" {
		t.Fatalf("elevated %v", err)
	}
	if s, _ := a.Lookup(As("u3"), "projects.project.read_all"); s.All {
		t.Fatal("elevated lookup without admin mode")
	}
	admin := principal.WithContext(context.Background(), principal.Principal{ID: "u3", Kind: principal.KindUser, AdminMode: true})
	if s, _ := a.Lookup(admin, "projects.project.read_all"); !s.All {
		t.Fatal("admin lookup")
	}
	a.Fail = true
	if a.Check(As("u1"), "projects.project.read", target) == nil {
		t.Fatal("fail check")
	}
	if _, err := a.Lookup(As("u1"), "projects.project.read"); err == nil {
		t.Fatal("fail lookup")
	}
}

func TestRolesAndInventory(t *testing.T) {
	r := NewRoles()
	ctx := Service()
	ro, _ := r.CreateProjectRole(ctx, "paris", "P1", clients.RoleInput{Name: "X"})
	if roles, _ := r.ProjectRoles(ctx, "paris", "P1"); len(roles) != 1 {
		t.Fatal("project roles")
	}
	_ = r.AssignProjectRole(ctx, "paris", "P1", ro.ID, []string{"u", "u"})
	if len(r.Assigned[ro.ID]) != 1 {
		t.Fatal("assign")
	}
	if got, err := r.Role(ctx, ro.ID); err != nil || got.Name != "X" {
		t.Fatal("role")
	}
	if _, ok := r.Named("P1", "Y"); ok {
		t.Fatal("named")
	}
	if r.DeleteProjectRole(ctx, "paris", "P1", ro.ID) != nil || !errors.Is(r.DeleteProjectRole(ctx, "paris", "P1", ro.ID), clients.ErrNotFound) {
		t.Fatal("delete")
	}
	if _, err := r.Role(ctx, ro.ID); !errors.Is(err, clients.ErrNotFound) {
		t.Fatal("missing role")
	}
	r.Fail = true
	_, e1 := r.ProjectRoles(ctx, "", "")
	_, e2 := r.CreateProjectRole(ctx, "", "", clients.RoleInput{})
	e3 := r.AssignProjectRole(ctx, "", "", "", nil)
	e4 := r.DeleteProjectRole(ctx, "", "", "")
	_, e5 := r.Role(ctx, "")
	if e1 == nil || e2 == nil || e3 == nil || e4 == nil || e5 == nil {
		t.Fatal("failures")
	}
	inv := &Inventory{Costs: clients.Costs{Total: 1}}
	if c, _ := inv.ProjectCosts(As("u"), "P"); c.ProjectID != "P" || inv.Token != "token-u" {
		t.Fatal("inventory")
	}
}

func TestEnv(t *testing.T) {
	e := New(t)
	p := e.Create(t, Owner, "Projet", "tag")
	if e.Reload(t, p.ID).Name != "Projet" || len(e.Published(t, "projects.project.v1", "projects.project.created")) != 1 ||
		len(e.Audits(t, "projects.project.create")) != 1 || len(e.RawOutbox(t)) == 0 {
		t.Fatal("env helpers")
	}
	before := e.Clock.Now()
	e.Clock.Advance(time.Hour)
	if !e.Clock.Now().Equal(before.Add(time.Hour)) || Logger() == nil {
		t.Fatal("clock")
	}
}

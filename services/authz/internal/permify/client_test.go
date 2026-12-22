package permify_test

import (
	"context"
	"testing"

	"github.com/Atelier-Epita/intranet/pkg/catalog"
	"github.com/Atelier-Epita/intranet/services/authz/internal/model"
	"github.com/Atelier-Epita/intranet/services/authz/internal/permify/permifytest"
	"github.com/Atelier-Epita/intranet/services/authz/internal/schema"
)

func check(t *testing.T, c interface {
	Check(context.Context, schema.Query, schema.Subject, ...schema.Tuple) (bool, error)
}, perm, target string, parents []string, subj schema.Subject, extra ...schema.Tuple) bool {
	t.Helper()
	p, _ := catalog.Get(perm)
	q, err := schema.ResolveCheck(p, target, parents, "paris")
	if err != nil {
		t.Fatalf("resolve %s %s: %v", perm, target, err)
	}
	ok, err := c.Check(context.Background(), q, subj, extra...)
	if err != nil {
		t.Fatalf("check %s %s: %v", perm, target, err)
	}
	return ok
}

func TestPermify(t *testing.T) {
	c := permifytest.Start(t)
	ctx := context.Background()
	if err := c.Ping(ctx); err != nil {
		t.Fatal(err)
	}
	if err := c.EnsureTenant(ctx); err != nil {
		t.Fatalf("idempotent tenant: %v", err)
	}
	lab := model.Role{ID: "lab", Scope: model.ScopeGlobal, Grants: []model.Grant{
		{Permission: "inventory.item.update", Resource: "atl:inventory:paris:item/*"},
		{Permission: "inventory.item.read", Resource: "atl:inventory:*:item/*"},
	}}
	proj := model.Role{ID: "pr", Scope: model.ScopeProject, ProjectID: "p1", Grants: []model.Grant{
		{Permission: "inventory.item.update", Resource: "atl:projects:paris:project/p1/*"},
		{Permission: "projects.project.update", Resource: "atl:projects:paris:project/p1/*"},
	}}
	want := append(schema.RoleTuples(lab), schema.RoleTuples(proj)...)
	want = append(want, schema.MembershipTuple(lab, model.SubjectUser, "u1"), schema.MembershipTuple(proj, model.SubjectUser, "u2"))
	add, del, err := c.Reconcile(ctx, want)
	if err != nil || add != len(want) || del != 0 {
		t.Fatalf("reconcile: %d %d %v", add, del, err)
	}
	u1, u2 := schema.Subject{Type: schema.User, ID: "u1"}, schema.Subject{Type: schema.User, ID: "u2"}
	if !check(t, c, "inventory.item.update", "atl:inventory:paris:item/i1", nil, u1) {
		t.Fatal("site grant must apply to items of the site")
	}
	if check(t, c, "inventory.item.update", "atl:inventory:strasbourg:item/i1", nil, u1) {
		t.Fatal("site grant must not apply to other sites")
	}
	if !check(t, c, "inventory.item.read", "atl:inventory:strasbourg:item/i2", nil, u1) ||
		!check(t, c, "inventory.item.read", "atl:inventory:*:item/*", nil, u1) {
		t.Fatal("organization grant must apply everywhere")
	}
	if !check(t, c, "inventory.item.update", "atl:inventory:paris:item/i3", []string{"atl:projects:paris:project/p1"}, u2) ||
		check(t, c, "inventory.item.update", "atl:inventory:paris:item/i3", nil, u2) {
		t.Fatal("project grant must apply only through the project parent")
	}
	if !check(t, c, "projects.project.update", "atl:projects:paris:project/p1", nil, u2) {
		t.Fatal("project grant on the project itself")
	}
	extra := schema.MembershipTuple(lab, model.SubjectUser, "u3")
	if !check(t, c, "inventory.item.read", "atl:inventory:paris:item/i1", nil, schema.Subject{Type: schema.User, ID: "u3"}, extra) {
		t.Fatal("contextual membership")
	}

	// Removing a grant and re-reconciling deletes stale tuples.
	lab.Grants = lab.Grants[1:]
	want = append(schema.RoleTuples(lab), schema.MembershipTuple(lab, model.SubjectUser, "u1"))
	if add, del, err = c.Reconcile(ctx, want); err != nil || add != 0 || del != 4 {
		t.Fatalf("reconcile 2: %d %d %v", add, del, err)
	}
	if check(t, c, "inventory.item.update", "atl:inventory:paris:item/i1", nil, u1) {
		t.Fatal("removed grant still applies")
	}
}

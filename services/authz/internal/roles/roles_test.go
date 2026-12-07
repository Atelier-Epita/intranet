package roles_test

import (
	"context"
	"net/http"
	"testing"

	authzv1 "github.com/Atelier-Epita/intranet/pkg/gen/authz/v1"
	"github.com/Atelier-Epita/intranet/pkg/principal"
	"github.com/Atelier-Epita/intranet/pkg/problem"
	"github.com/Atelier-Epita/intranet/services/authz/internal/apikeys"
	"github.com/Atelier-Epita/intranet/services/authz/internal/model"
	"github.com/Atelier-Epita/intranet/services/authz/internal/roles"
	"github.com/Atelier-Epita/intranet/services/authz/internal/store"
	"github.com/Atelier-Epita/intranet/services/authz/internal/testenv"
)

func status(err error) int { return problem.From(err).Status }

func decide(t *testing.T, e *testenv.Env, user, perm, target string, parents ...string) authzv1.Reason {
	t.Helper()
	r, err := e.Authz.Decide(context.Background(), principal.Principal{ID: user, Kind: principal.KindUser}, perm, target, parents)
	if err != nil {
		t.Fatal(err)
	}
	return r
}

func TestRoles(t *testing.T) {
	e := testenv.New(t, "")
	ctx := testenv.Admin()
	item := "atl:inventory:paris:item/i1"

	r, err := e.Roles.Create(ctx, roles.Input{Name: " Lab ", Grants: []model.Grant{
		{Permission: "inventory.item.update", Resource: "atl:inventory:paris:item/*"},
	}}, false)
	if err != nil || r.Name != "Lab" || r.Scope != model.ScopeGlobal || r.Version != 1 {
		t.Fatalf("create: %+v %v", r, err)
	}
	if _, err := e.Roles.Create(ctx, roles.Input{Name: "Lab"}, false); status(err) != http.StatusConflict {
		t.Fatalf("duplicate name: %v", err)
	}
	for _, in := range []roles.Input{
		{Name: " "},
		{Name: "x", Scope: model.ScopeProject},
		{Name: "x", ProjectID: "p1"},
		{Name: "x", Scope: model.ScopeProject, ProjectID: "p1", KeycloakRole: "kc"},
		{Name: "x", Grants: []model.Grant{{Permission: "nope.nope.nope", Resource: "atl:x:*:y/*"}}},
		{Name: "x", Grants: []model.Grant{{Permission: "inventory.item.read", Resource: "atl:events:*:event/*"}}},
		{Name: "x", Scope: model.ScopeProject, ProjectID: "p1", Grants: []model.Grant{{Permission: "finance.customer.read", Resource: "atl:finance:*:customer/*"}}},
		{Name: "x", Scope: model.ScopeProject, ProjectID: "p1", Grants: []model.Grant{{Permission: "inventory.item.read", Resource: "atl:projects:*:project/p2/*"}}},
		{Name: "x", Grants: make([]model.Grant, roles.MaxGrants+1)},
	} {
		if _, err := e.Roles.Create(ctx, in, false); status(err) != http.StatusUnprocessableEntity {
			t.Errorf("invalid %+v accepted: %v", in, err)
		}
	}

	if _, err := e.Roles.Assign(ctx, r.ID, []roles.Subject{{Kind: model.SubjectUser, ID: "u1"}}, model.SourceManual); err != nil {
		t.Fatal(err)
	}
	if as, err := e.Roles.Assign(ctx, r.ID, []roles.Subject{{Kind: model.SubjectUser, ID: "u1"}}, model.SourceKeycloak); err != nil || as[0].Source != model.SourceManual {
		t.Fatalf("assign is idempotent: %+v %v", as, err)
	}
	if decide(t, e, "u1", "inventory.item.update", item) != authzv1.Reason_REASON_ALLOWED ||
		decide(t, e, "u2", "inventory.item.update", item) != authzv1.Reason_REASON_DENIED {
		t.Fatal("assignment not effective")
	}

	name, desc := "Lab Manager", "gère le lab"
	if r, err = e.Roles.Update(ctx, r.ID, roles.Patch{Name: &name, Description: &desc}); err != nil || r.Name != name || r.Version != 2 {
		t.Fatalf("update: %+v %v", r, err)
	}
	if _, err := e.Roles.Update(ctx, "missing", roles.Patch{}); status(err) != http.StatusNotFound {
		t.Fatalf("update missing: %v", err)
	}
	r, err = e.Roles.ReplaceGrants(ctx, r.ID, []model.Grant{{Permission: "inventory.item.update", Resource: "atl:inventory:strasbourg:item/*"}})
	if err != nil || decide(t, e, "u1", "inventory.item.update", item) != authzv1.Reason_REASON_DENIED ||
		decide(t, e, "u1", "inventory.item.update", "atl:inventory:strasbourg:item/i2") != authzv1.Reason_REASON_ALLOWED {
		t.Fatalf("replace grants: %v", err)
	}
	if _, err := e.Roles.ReplaceGrants(ctx, r.ID, []model.Grant{{Permission: "x", Resource: "y"}}); status(err) != http.StatusUnprocessableEntity {
		t.Fatalf("invalid grants: %v", err)
	}

	if n, err := e.Roles.Unassign(ctx, r.ID, []roles.Subject{{Kind: model.SubjectUser, ID: "u1"}}, model.SourceKeycloak); err != nil || n != 0 {
		t.Fatalf("source-filtered unassign: %d %v", n, err)
	}
	if n, err := e.Roles.Unassign(ctx, r.ID, []roles.Subject{{Kind: model.SubjectUser, ID: "u1"}, {Kind: model.SubjectUser, ID: "u9"}}, ""); err != nil || n != 1 {
		t.Fatalf("unassign: %d %v", n, err)
	}
	if decide(t, e, "u1", "inventory.item.update", "atl:inventory:strasbourg:item/i2") != authzv1.Reason_REASON_DENIED {
		t.Fatal("unassigned user still allowed")
	}

	page, err := e.Roles.List(ctx, store.RoleFilter{Scope: model.ScopeGlobal}, "", 10)
	if err != nil || len(page) != 1 {
		t.Fatalf("list: %v %v", page, err)
	}
	_, _ = e.Roles.Assign(ctx, r.ID, []roles.Subject{{Kind: model.SubjectUser, ID: "u3"}}, model.SourceManual)
	if err := e.Roles.Delete(ctx, r.ID); err != nil {
		t.Fatal(err)
	}
	if _, err := e.Roles.Get(ctx, r.ID); status(err) != http.StatusNotFound {
		t.Fatalf("deleted role visible: %v", err)
	}
	if as, _ := e.Roles.Assignments(ctx, store.AssignmentFilter{SubjectID: "u3"}, "", 10); len(as) != 0 {
		t.Fatalf("assignments of deleted role: %+v", as)
	}
	sys, _ := e.Roles.Create(ctx, roles.Input{Name: "Système"}, true)
	if err := e.Roles.Delete(ctx, sys.ID); status(err) != http.StatusConflict {
		t.Fatalf("system role deleted: %v", err)
	}
}

func TestProjectRolesAndKeys(t *testing.T) {
	e := testenv.New(t, "")
	ctx := testenv.Admin()
	pr, err := e.Roles.Create(ctx, roles.Input{Name: "Membre projet", Scope: model.ScopeProject, ProjectID: "p1", Grants: []model.Grant{
		{Permission: "projects.file.write", Resource: "atl:projects:*:project/p1/*"},
	}}, false)
	if err != nil {
		t.Fatal(err)
	}
	if _, err := e.Roles.Assign(ctx, pr.ID, []roles.Subject{{Kind: model.SubjectUser, ID: "u1"}}, model.SourceKeycloak); status(err) != http.StatusUnprocessableEntity {
		t.Fatalf("keycloak source on project role: %v", err)
	}
	other, _, _ := e.Keys.Create(ctx, principal.OwnerProject, "p2", apikeys.Input{Name: "autre"})
	if _, err := e.Roles.Assign(ctx, pr.ID, []roles.Subject{{Kind: model.SubjectAPIKey, ID: other.ID}}, model.SourceManual); status(err) != http.StatusUnprocessableEntity {
		t.Fatalf("foreign project key: %v", err)
	}
	if _, err := e.Roles.Assign(ctx, pr.ID, []roles.Subject{{Kind: model.SubjectAPIKey, ID: "missing"}}, model.SourceManual); status(err) != http.StatusNotFound {
		t.Fatalf("missing key: %v", err)
	}
	if _, err := e.Roles.Assign(ctx, pr.ID, []roles.Subject{{Kind: "group", ID: "g"}}, model.SourceManual); status(err) != http.StatusUnprocessableEntity {
		t.Fatalf("bad subject: %v", err)
	}
	if _, err := e.Roles.Assign(ctx, pr.ID, make([]roles.Subject, roles.MaxBulk+1), model.SourceManual); status(err) != http.StatusUnprocessableEntity {
		t.Fatalf("bulk limit: %v", err)
	}
	k, _, _ := e.Keys.Create(ctx, principal.OwnerProject, "p1", apikeys.Input{Name: "ci"})
	if _, err := e.Roles.Assign(ctx, pr.ID, []roles.Subject{{Kind: model.SubjectAPIKey, ID: k.ID}, {Kind: model.SubjectUser, ID: "u1"}}, model.SourceManual); err != nil {
		t.Fatal(err)
	}
	file := "atl:projects:paris:project/p1/file/f1"
	key := principal.Principal{ID: k.ID, Kind: principal.KindAPIKey, OwnerKind: principal.OwnerProject, OwnerID: "p1"}
	if r, _ := e.Authz.Decide(ctx, key, "projects.file.write", file, nil); r != authzv1.Reason_REASON_ALLOWED {
		t.Fatalf("project key: %v", r)
	}
	if r, _ := e.Authz.Decide(ctx, key, "projects.file.write", "atl:projects:paris:project/p2/file/f2", nil); r != authzv1.Reason_REASON_DENIED {
		t.Fatalf("project key outside its project: %v", r)
	}
	if decide(t, e, "u1", "projects.file.write", file) != authzv1.Reason_REASON_ALLOWED {
		t.Fatal("project member")
	}
	if err := e.Roles.RemoveSubject(ctx, model.SubjectUser, "u1"); err != nil {
		t.Fatal(err)
	}
	if decide(t, e, "u1", "projects.file.write", file) != authzv1.Reason_REASON_DENIED {
		t.Fatal("removed subject still allowed")
	}
	if _, err := e.Keys.Revoke(ctx, k.ID); err != nil {
		t.Fatal(err)
	}
	if as, _ := e.Store.FindAssignments(ctx, store.AssignmentFilter{SubjectKind: model.SubjectAPIKey}); len(as) != 0 {
		t.Fatalf("revoked key keeps assignments: %+v", as)
	}
}

func TestHoldsProjectRole(t *testing.T) {
	e := testenv.New(t, "")
	ctx := testenv.Admin()
	r, err := e.Roles.Create(ctx, roles.Input{Name: "Lead", Scope: model.ScopeProject, ProjectID: "p1"}, false)
	if err != nil {
		t.Fatal(err)
	}
	sub := []roles.Subject{{Kind: model.SubjectUser, ID: "u1"}}
	if _, err := e.Roles.Assign(ctx, r.ID, sub, model.SourceManual); err != nil {
		t.Fatal(err)
	}
	for _, tc := range []struct {
		user, project string
		want          bool
	}{{"u1", "p1", true}, {"u1", "p2", false}, {"u2", "p1", false}} {
		if got, err := e.Roles.HoldsProjectRole(ctx, model.SubjectUser, tc.user, tc.project); err != nil || got != tc.want {
			t.Errorf("%s in %s = %v %v, want %v", tc.user, tc.project, got, err, tc.want)
		}
	}
}

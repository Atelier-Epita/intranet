package store

import (
	"context"
	"testing"
	"time"

	"github.com/Atelier-Epita/intranet/pkg/mongox/mongotest"
	"github.com/Atelier-Epita/intranet/pkg/principal"
	"github.com/Atelier-Epita/intranet/services/authz/internal/model"
)

func TestQueries(t *testing.T) {
	client, db := mongotest.Start(t)
	s := New(client, db)
	ctx := context.Background()
	if err := s.EnsureIndexes(ctx); err != nil {
		t.Fatal(err)
	}
	deleted := time.Now()

	t.Run("roles", func(t *testing.T) {
		for _, r := range []model.Role{
			{ID: "r1", Name: "Admin", Scope: model.ScopeGlobal},
			{ID: "r2", Name: "Admin", Scope: model.ScopeProject, ProjectID: "p1"},
			{ID: "r3", Name: "Member", Scope: model.ScopeProject, ProjectID: "p1"},
			{ID: "r4", Name: "Gone", Scope: model.ScopeGlobal, DeletedAt: &deleted},
		} {
			if _, err := s.Roles.InsertOne(ctx, r); err != nil {
				t.Fatal(err)
			}
		}
		if r, found, err := s.Role(ctx, "r3"); err != nil || !found || r.Name != "Member" {
			t.Fatalf("role: %+v %v %v", r, found, err)
		}
		if _, found, _ := s.Role(ctx, "r4"); found {
			t.Fatal("deleted role returned")
		}
		for _, tc := range []struct{ project, want string }{{"", "r1"}, {"p1", "r2"}} {
			if r, found, _ := s.RoleByName(ctx, "Admin", tc.project); !found || r.ID != tc.want {
				t.Errorf("role by name in %q: %+v", tc.project, r)
			}
		}
		for _, tc := range []struct {
			f     RoleFilter
			after string
			want  []string
		}{
			{RoleFilter{}, "", []string{"r1", "r2", "r3"}},
			{RoleFilter{Scope: model.ScopeProject, ProjectID: "p1"}, "r2", []string{"r3"}},
			{RoleFilter{Scope: model.ScopeGlobal}, "", []string{"r1"}},
		} {
			got, err := s.ListRoles(ctx, tc.f, tc.after, 10)
			if err != nil || !sameIDs(got, tc.want, func(r model.Role) string { return r.ID }) {
				t.Errorf("list roles %+v after %q: %+v %v", tc.f, tc.after, got, err)
			}
		}
		if all, err := s.AllRoles(ctx); err != nil || len(all) != 3 {
			t.Fatalf("all roles: %+v %v", all, err)
		}
	})

	t.Run("keys", func(t *testing.T) {
		for _, k := range []model.APIKey{
			{ID: "k1", Prefix: "p1", OwnerKind: principal.OwnerUser, OwnerID: "u1"},
			{ID: "k2", Prefix: "p2", OwnerKind: principal.OwnerUser, OwnerID: "u1", RevokedAt: &deleted},
			{ID: "k3", Prefix: "p3", OwnerKind: principal.OwnerProject, OwnerID: "p1"},
		} {
			if _, err := s.Keys.InsertOne(ctx, k); err != nil {
				t.Fatal(err)
			}
		}
		if k, found, err := s.Key(ctx, "k2"); err != nil || !found || k.Prefix != "p2" {
			t.Fatalf("key: %+v %v %v", k, found, err)
		}
		if _, found, err := s.Key(ctx, "nope"); found || err != nil {
			t.Fatalf("missing key: %v %v", found, err)
		}
		user := KeyFilter{OwnerKind: principal.OwnerUser, OwnerID: "u1"}
		if got, _ := s.ListKeys(ctx, user, "", 10); !sameIDs(got, []string{"k1", "k2"}, keyID) {
			t.Fatalf("list keys: %+v", got)
		}
		if got, _ := s.ListKeys(ctx, KeyFilter{}, "k1", 1); !sameIDs(got, []string{"k2"}, keyID) {
			t.Fatalf("key page: %+v", got)
		}
		user.Active = true
		if got, err := s.FindKeys(ctx, user); err != nil || !sameIDs(got, []string{"k1"}, keyID) {
			t.Fatalf("active keys: %+v %v", got, err)
		}
	})

	t.Run("assignments and sites", func(t *testing.T) {
		for _, a := range []model.Assignment{
			{ID: "a1", RoleID: "r1", SubjectKind: model.SubjectUser, SubjectID: "u1", Source: model.SourceManual, Active: true},
			{ID: "a2", RoleID: "r1", SubjectKind: model.SubjectAPIKey, SubjectID: "k1", Source: model.SourceManual, Active: true},
			{ID: "a3", RoleID: "r1", SubjectKind: model.SubjectUser, SubjectID: "u2", Source: model.SourceKeycloak},
		} {
			if _, err := s.Assignments.InsertOne(ctx, a); err != nil {
				t.Fatal(err)
			}
		}
		if a, found, err := s.ActiveAssignment(ctx, "r1", model.SubjectUser, "u1"); err != nil || !found || a.ID != "a1" {
			t.Fatalf("active assignment: %+v %v %v", a, found, err)
		}
		if _, found, _ := s.ActiveAssignment(ctx, "r1", model.SubjectUser, "u2"); found {
			t.Fatal("inactive assignment returned")
		}
		aID := func(a model.Assignment) string { return a.ID }
		if got, _ := s.ListAssignments(ctx, AssignmentFilter{RoleID: "r1"}, "", 10); !sameIDs(got, []string{"a1", "a2"}, aID) {
			t.Fatalf("list assignments: %+v", got)
		}
		if got, _ := s.ListAssignments(ctx, AssignmentFilter{SubjectKind: model.SubjectAPIKey}, "", 10); !sameIDs(got, []string{"a2"}, aID) {
			t.Fatalf("api key assignments: %+v", got)
		}
		_, _ = s.Assignments.InsertOne(ctx, model.Assignment{ID: "a4", RoleID: "r4", SubjectKind: model.SubjectUser, SubjectID: "u1", Active: true})
		if rs, err := s.SubjectRoles(ctx, model.SubjectUser, "u1"); err != nil || len(rs) != 1 || rs[0].ID != "r1" {
			t.Fatalf("roles of the subject (deleted ones excluded): %+v %v", rs, err)
		}
		if rs, err := s.SubjectRoles(ctx, model.SubjectUser, "u2"); err != nil || len(rs) != 0 {
			t.Fatalf("roles of an inactive assignment: %+v %v", rs, err)
		}
		if _, err := s.Sites.InsertOne(ctx, model.Site{ID: "s1", Name: "Kremlin"}); err != nil {
			t.Fatal(err)
		}
		if site, found, err := s.Site(ctx, "s1"); err != nil || !found || site.Name != "Kremlin" {
			t.Fatalf("site: %+v %v %v", site, found, err)
		}
		if _, found, _ := s.Site(ctx, "s2"); found {
			t.Fatal("missing site found")
		}
	})
}

func keyID(k model.APIKey) string { return k.ID }

func sameIDs[T any](got []T, want []string, id func(T) string) bool {
	if len(got) != len(want) {
		return false
	}
	for i, v := range got {
		if id(v) != want[i] {
			return false
		}
	}
	return true
}

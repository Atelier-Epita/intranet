package store

import (
	"context"
	"testing"
	"time"

	"github.com/Atelier-Epita/intranet/pkg/audit"
	"github.com/Atelier-Epita/intranet/pkg/ids"
	"github.com/Atelier-Epita/intranet/pkg/mongox/mongotest"
	"github.com/Atelier-Epita/intranet/pkg/outbox"
	"github.com/Atelier-Epita/intranet/services/authz/internal/model"
)

func TestStore(t *testing.T) {
	client, db := mongotest.Start(t)
	s := New(client, db)
	ctx := context.Background()
	if err := s.EnsureIndexes(ctx); err != nil {
		t.Fatal(err)
	}
	rec := audit.New(ctx, model.Service, "a", "r", audit.Success)

	t.Run("settings", func(t *testing.T) {
		if _, found, err := s.Organization(ctx); found || err != nil {
			t.Fatalf("empty organization: %v %v", found, err)
		}
		if err := s.PutOrganization(ctx, model.Organization{AssociationName: "A"}, rec); err != nil {
			t.Fatal(err)
		}
		if o, found, _ := s.Organization(ctx); !found || o.AssociationName != "A" {
			t.Fatalf("organization: %+v", o)
		}
		for _, id := range []string{"b", "a", "c"} {
			if err := s.PutSite(ctx, model.Site{ID: id, Name: id}, rec); err != nil {
				t.Fatal(err)
			}
		}
		if p, _ := s.ListSites(ctx, "a", 1); len(p) != 1 || p[0].ID != "b" {
			t.Fatalf("site page: %+v", p)
		}
		if found, err := s.DeleteSite(ctx, "c", rec); !found || err != nil {
			t.Fatalf("delete site: %v %v", found, err)
		}
		if all, _ := s.AllSites(ctx); len(all) != 2 || all[0].ID != "a" {
			t.Fatalf("all sites: %+v", all)
		}
		if n, _ := db.Collection(outbox.Collection).CountDocuments(ctx, map[string]any{}); n != 5 {
			t.Fatalf("audit records: %d", n)
		}
	})

	t.Run("logins", func(t *testing.T) {
		base := time.Now().UTC().Truncate(time.Millisecond)
		for i := range 3 {
			tm := base.Add(time.Duration(i) * time.Second)
			l := model.Login{ID: ids.NewAt(tm), EventID: "e" + string(rune('0'+i)), UserID: "u1", Time: tm, Outcome: model.LoginSuccess}
			if err := s.AddLogin(ctx, l); err != nil {
				t.Fatal(err)
			}
			if err := s.AddLogin(ctx, model.Login{ID: ids.New(), EventID: l.EventID}); err != nil {
				t.Fatal("duplicate events must be ignored")
			}
		}
		page, err := s.ListLogins(ctx, "u1", "", 2)
		if err != nil || len(page) != 2 || !page[0].Time.Equal(base.Add(2*time.Second)) {
			t.Fatalf("logins: %+v %v", page, err)
		}
		if next, _ := s.ListLogins(ctx, "", page[1].ID, 10); len(next) != 1 {
			t.Fatalf("next page: %+v", next)
		}
		if err := s.DeleteLogins(ctx, "u1"); err != nil {
			t.Fatal(err)
		}
		if left, _ := s.ListLogins(ctx, "u1", "", 10); len(left) != 0 {
			t.Fatal("logins not deleted")
		}
		if w, err := s.Watermark(ctx, "x"); err != nil || !w.IsZero() {
			t.Fatalf("empty watermark: %v %v", w, err)
		}
		_ = s.SetWatermark(ctx, "x", base)
		if w, _ := s.Watermark(ctx, "x"); !w.Equal(base) {
			t.Fatalf("watermark: %v", w)
		}
	})

	t.Run("keys and assignments", func(t *testing.T) {
		k := model.APIKey{ID: "k1", Prefix: "abcdefgh", OwnerKind: "user", OwnerID: "u1"}
		if _, err := s.Keys.InsertOne(ctx, k); err != nil {
			t.Fatal(err)
		}
		now := time.Now().UTC().Truncate(time.Millisecond)
		_ = s.TouchKey(ctx, "k1", now)
		_ = s.TouchKey(ctx, "k1", now.Add(time.Second))
		if got, found, _ := s.KeyByPrefix(ctx, "abcdefgh"); !found || !got.LastUsedAt.Equal(now) {
			t.Fatalf("touch throttled: %+v", got)
		}
		a := model.Assignment{ID: "a1", RoleID: "r", SubjectKind: model.SubjectUser, SubjectID: "u1", Active: true}
		if _, err := s.Assignments.InsertOne(ctx, a); err != nil {
			t.Fatal(err)
		}
		a.ID = "a2"
		if _, err := s.Assignments.InsertOne(ctx, a); err == nil {
			t.Fatal("two active assignments of the same subject")
		}
		if got, found, _ := s.Assignment(ctx, "a1"); !found || got.RoleID != "r" {
			t.Fatal("assignment by id")
		}
		if ids, _ := s.SubjectRoleIDs(ctx, model.SubjectUser, "u1"); len(ids) != 1 {
			t.Fatalf("role ids: %v", ids)
		}
		if rs, _ := s.RolesByIDs(ctx, nil); rs != nil {
			t.Fatal("no ids")
		}
		_, _ = s.Roles.InsertOne(ctx, model.Role{ID: "r", Name: "R", Scope: model.ScopeGlobal, KeycloakRole: "kc"})
		if rs, _ := s.MappedRoles(ctx); len(rs) != 1 {
			t.Fatalf("mapped roles: %v", rs)
		}
	})

	t.Run("subjects", func(t *testing.T) {
		_, _ = s.Roles.InsertOne(ctx, model.Role{ID: "g", Name: "G", Scope: model.ScopeGlobal,
			Grants: []model.Grant{{Permission: "inventory.issue.handle", Resource: "atl:inventory:*:issue/*"}}})
		for i, sub := range []struct {
			kind model.SubjectKind
			id   string
		}{{model.SubjectUser, "u7"}, {model.SubjectAPIKey, "k7"}, {model.SubjectUser, "u8"}} {
			a := model.Assignment{ID: "s" + string(rune('0'+i)), RoleID: "g", SubjectKind: sub.kind, SubjectID: sub.id, Active: true}
			if _, err := s.Assignments.InsertOne(ctx, a); err != nil {
				t.Fatal(err)
			}
		}
		if rs, err := s.RolesGranting(ctx, "inventory.issue.handle"); err != nil || len(rs) != 1 || rs[0].ID != "g" {
			t.Fatalf("roles granting: %v %v", rs, err)
		}
		if ids, err := s.RoleUserIDs(ctx, []string{"g", "r"}); err != nil || len(ids) != 3 {
			t.Fatalf("role users: %v %v", ids, err)
		}
		if ids, _ := s.RoleUserIDs(ctx, nil); ids != nil {
			t.Fatal("no roles")
		}
	})
}

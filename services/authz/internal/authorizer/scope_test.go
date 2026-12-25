package authorizer

import (
	"context"
	"errors"
	"slices"
	"testing"

	"github.com/Atelier-Epita/intranet/pkg/principal"
	"github.com/Atelier-Epita/intranet/services/authz/internal/model"
	"github.com/Atelier-Epita/intranet/services/authz/internal/schema"
)

func TestLookup(t *testing.T) {
	d, _, a := fixture()
	ctx := context.Background()
	d.roles["lab"] = model.Role{ID: "lab", Grants: []model.Grant{
		grant("inventory.item.update", "atl:inventory:paris:item/*"),
		grant("inventory.item.update", "atl:projects:strasbourg:project/p9/*"),
		grant("inventory.item.update", "atl:inventory:strasbourg:item/i7"),
		grant("inventory.item.update", "atl:inventory:*:item/bad/*"),
		grant("inventory.item.read", "atl:inventory:*:item/*"),
		grant("authz.role.update", "atl:authz:*:role/*"),
	}}
	user := principal.Principal{ID: "u1", Kind: principal.KindUser}
	s, err := a.Lookup(ctx, user, "inventory.item.update")
	sites, projects, ids := s.Sorted()
	if err != nil || s.All || !slices.Equal(sites, []string{"paris"}) || !slices.Equal(projects, []string{"p9"}) || !slices.Equal(ids, []string{"i7"}) {
		t.Fatalf("lookup: %+v %v", s, err)
	}
	if s, _ := a.Lookup(ctx, user, "inventory.item.read"); !s.All {
		t.Fatal("organization grant")
	}
	if s, _ := a.Lookup(ctx, user, "authz.role.update"); s.All {
		t.Fatal("sensitive without step-up must be empty")
	}
	if s, _ := a.Lookup(ctx, user, "nope.nope.nope"); s.All || len(s.Sites) > 0 {
		t.Fatal("unknown permission")
	}
	if s, _ := a.Lookup(ctx, principal.Principal{ID: "search", Kind: principal.KindService}, "inventory.item.read"); !s.All {
		t.Fatal("service")
	}
	if s, _ := a.Lookup(ctx, principal.Principal{Kind: principal.KindAnonymous}, "inventory.item.update"); s.All || len(s.Sites) > 0 {
		t.Fatal("anonymous")
	}
	// k1 holds project p1 (in paris) directly and the lab role; its owner holds the lab role
	// (site paris): effective = (lab ∪ p1) ∩ lab keeps p1.
	k, err := a.Lookup(ctx, principal.Principal{ID: "k1", Kind: principal.KindAPIKey}, "inventory.item.update")
	if _, ok := k.Projects["p1"]; err != nil || !ok || !k.Sites["paris"] {
		t.Fatalf("key lookup: %+v %v", k, err)
	}
	d.err = errors.New("down")
	if _, err := a.Lookup(ctx, user, "inventory.item.update"); err == nil {
		t.Fatal("store error must surface")
	}
}

func TestIntersect(t *testing.T) {
	all := Scope{All: true}
	a := newScope()
	a.add(schema.Target{Level: schema.LevelSite, Site: "paris"})
	a.add(schema.Target{Level: schema.LevelProject, Project: "p1", Site: "strasbourg"})
	a.add(schema.Target{Level: schema.LevelResource, ID: "i1", Site: "lyon"})
	a.add(schema.Target{Level: schema.LevelResource, ID: "i2", Project: "p2"})
	b := newScope()
	b.add(schema.Target{Level: schema.LevelSite, Site: "strasbourg"})
	b.add(schema.Target{Level: schema.LevelSite, Site: "paris"})
	b.add(schema.Target{Level: schema.LevelProject, Project: "p2"})
	b.add(schema.Target{Level: schema.LevelResource, ID: "i3", Site: "paris"})
	b.add(schema.Target{Level: schema.LevelResource, ID: "i1", Site: "lyon"})
	if got := Intersect(all, b); !got.Sites["strasbourg"] || got.All {
		t.Fatal("all ∩ b = b")
	}
	if got := Intersect(a, all); !got.Sites["paris"] {
		t.Fatal("a ∩ all = a")
	}
	got := Intersect(a, b)
	sites, projects, ids := got.Sorted()
	if !slices.Equal(sites, []string{"paris"}) || !slices.Equal(projects, []string{"p1"}) || !slices.Equal(ids, []string{"i1", "i2", "i3"}) {
		t.Fatalf("intersect: %v %v %v", sites, projects, ids)
	}
	a.add(schema.Target{Level: schema.LevelOrganization})
	if !a.All {
		t.Fatal("organization level")
	}
}

func TestEffective(t *testing.T) {
	d, _, a := fixture()
	ctx := context.Background()
	names, admin, err := a.Effective(ctx, principal.Principal{ID: "u1", Kind: principal.KindUser})
	if err != nil || !admin || !slices.Contains(names, "events.event.create") || !slices.Contains(names, "inventory.item.update") {
		t.Fatalf("effective: %v %v %v", names, admin, err)
	}
	names, _, _ = a.Effective(ctx, principal.Principal{ID: "k2", Kind: principal.KindAPIKey})
	if len(names) != 0 {
		t.Fatalf("project key without roles: %v", names)
	}
	d.keys["k1"] = model.APIKey{ID: "k1", OwnerKind: principal.OwnerUser, OwnerID: "u2",
		Grants: []model.Grant{grant("events.event.create", "atl:events:*:event/*")}}
	names, admin, _ = a.Effective(ctx, principal.Principal{ID: "k1", Kind: principal.KindAPIKey})
	if !slices.Equal(names, []string{"events.event.create"}) || admin {
		t.Fatalf("key ∩ owner: %v %v", names, admin)
	}
	svc := principal.Principal{ID: "notifications", Kind: principal.KindService}
	if names, _, _ := a.Effective(ctx, svc); !slices.Equal(names, []string{"members.member.read", "members.training.validate"}) {
		t.Fatalf("service: %v", names)
	}
	d.err = errors.New("down")
	if _, _, err := a.Effective(ctx, principal.Principal{ID: "u1", Kind: principal.KindUser}); err == nil {
		t.Fatal("store error must surface")
	}
}

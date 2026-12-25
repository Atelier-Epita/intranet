package schema

import (
	"errors"
	"testing"

	"github.com/Atelier-Epita/intranet/pkg/catalog"
	"github.com/Atelier-Epita/intranet/services/authz/internal/model"
)

func TestExpand(t *testing.T) {
	project := 0
	for _, p := range catalog.All() {
		if p.Scope == catalog.Project {
			project++
		}
	}
	for _, c := range []struct {
		perm, resource string
		n              int
		level          Level
	}{
		{"*", "atl:*:*:*/*", len(catalog.All()), LevelOrganization},
		{"*", "atl:*:paris:*/*", len(catalog.All()), LevelSite},
		{"*", "atl:projects:*:project/p1/*", project, LevelProject},
		{"finance.*", "atl:finance:*:*/*", len(catalog.Match("finance.*")), LevelOrganization},
		{"inventory.item.*", "atl:inventory:paris:item/*", len(catalog.Match("inventory.item.*")), LevelSite},
		{"inventory.item.*", "atl:inventory:*:item/i1", len(catalog.Match("inventory.item.*")), LevelResource},
	} {
		es, err := Expand(model.Grant{Permission: c.perm, Resource: c.resource})
		if err != nil || len(es) != c.n {
			t.Errorf("%s on %s: %d grants, want %d (%v)", c.perm, c.resource, len(es), c.n, err)
		}
		for _, e := range es {
			p, _ := catalog.Get(e.Permission)
			if got, err := Resolve(p, e.Resource); err != nil || got.Level != c.level {
				t.Errorf("%s on %s: %+v resolves to %+v (%v)", c.perm, c.resource, e, got, err)
			}
		}
	}
	for _, b := range [][2]string{
		{"*", "atl:finance:*:*/*"}, {"*", "atl:inventory:*:item/*"}, {"*", "*"}, {"*", "atl:*:*:*"}, {"*", "atl:*:Bad Site:*/*"},
		{"finance.*", "atl:*:*:*/*"}, {"finance.*", "atl:finance:*:invoice/*"}, {"finance.invoice.*", "atl:finance:*:*/*"},
		{"members.*", "atl:projects:*:project/p1/*"},
	} {
		if es, err := Expand(model.Grant{Permission: b[0], Resource: b[1]}); !errors.Is(err, ErrPattern) {
			t.Errorf("%v accepted: %d grants, %v", b, len(es), err)
		}
	}
	// A wildcard and one of its permissions give a single tuple.
	r := model.Role{ID: "r", Scope: model.ScopeGlobal, Grants: []model.Grant{
		{Permission: "*", Resource: "atl:*:*:*/*"}, {Permission: "finance.invoice.read", Resource: "atl:finance:*:invoice/*"}}}
	if ts := RoleTuples(r); len(ts) != len(catalog.All()) {
		t.Fatalf("tuples: %d", len(ts))
	}
}

package schema

import (
	"errors"
	"strings"
	"testing"

	"github.com/Atelier-Epita/intranet/pkg/catalog"
	"github.com/Atelier-Epita/intranet/services/authz/internal/model"
)

func perm(t *testing.T, name string) catalog.Permission {
	t.Helper()
	p, ok := catalog.Get(name)
	if !ok {
		t.Fatalf("unknown permission %s", name)
	}
	return p
}

func TestGenerate(t *testing.T) {
	s := Generate()
	for _, want := range []string{
		"entity user {}", "entity api_key {}", "entity organization {", "entity site {", "entity project {",
		"entity inventory_item {", "relation project @project",
		"permission update = update_grant or site.inventory_item_update or organization.inventory_item_update or project.inventory_item_update",
		"permission inventory_item_read = inventory_item_read_grant or organization.inventory_item_read",
		"relation finance_customer_read_grant @role#member @api_key",
	} {
		if !strings.Contains(s, want) {
			t.Errorf("schema lacks %q", want)
		}
	}
	for _, absent := range []string{"entity settings_site", "entity projects_project", "entity settings_organization"} {
		if strings.Contains(s, absent) {
			t.Errorf("schema must map %q to a structural entity", absent)
		}
	}
	if strings.Contains(s, "relation finance_customer_read_grant @role#member @project_role") {
		t.Error("global permission open to project roles")
	}
	types := EntityTypes()
	if types[0] != User || len(types) < 10 {
		t.Fatalf("entity types: %v", types)
	}
	if EntityOf("projects_project") != Project || EntityOf("inventory_item") != "inventory_item" {
		t.Fatal("EntityOf")
	}
}

func TestResolve(t *testing.T) {
	cases := []struct {
		perm, pattern string
		want          Target
	}{
		{"inventory.item.read", "atl:inventory:*:item/*", Target{Level: LevelOrganization}},
		{"inventory.item.read", "atl:inventory:paris:item/*", Target{Level: LevelSite, Site: "paris"}},
		{"inventory.item.read", "atl:projects:paris:project/p1/*", Target{Level: LevelProject, Site: "paris", Project: "p1"}},
		{"projects.file.read", "atl:projects:*:project/p1/file/*", Target{Level: LevelProject, Project: "p1"}},
		{"inventory.item.read", "atl:inventory:paris:item/i1", Target{Level: LevelResource, Site: "paris", ID: "i1"}},
		{"projects.file.read", "atl:projects:paris:project/p1/file/f1", Target{Level: LevelResource, Site: "paris", Project: "p1", ID: "f1"}},
		{"settings.organization.update", "atl:settings:*:organization/main", Target{Level: LevelOrganization}},
		{"settings.site.manage", "atl:settings:paris:site/paris", Target{Level: LevelSite, Site: "paris"}},
		{"settings.site.manage", "atl:settings:*:site/*", Target{Level: LevelOrganization}},
		{"projects.project.update", "atl:projects:paris:project/p1", Target{Level: LevelProject, Site: "paris", Project: "p1"}},
	}
	for _, c := range cases {
		got, err := Resolve(perm(t, c.perm), c.pattern)
		if err != nil || got != c.want {
			t.Errorf("Resolve(%s, %s) = %+v, %v; want %+v", c.perm, c.pattern, got, err, c.want)
		}
	}
	bad := [][2]string{
		{"inventory.item.read", "garbage"},
		{"inventory.item.read", "atl:events:*:event/*"},
		{"finance.customer.read", "atl:projects:paris:project/p1/*"},
		{"inventory.item.read", "atl:inventory:paris:item/i1/*"},
		{"projects.file.read", "atl:projects:paris:project/p1/note/*"},
		{"projects.file.read", "atl:projects:paris:project/p1/file/f1/*"},
		{"settings.organization.update", "atl:settings:*:organization/other"},
		{"settings.site.manage", "atl:settings:paris:site/strasbourg"},
		{"projects.file.read", "atl:projects:paris:project/*/file/*"},
	}
	for _, b := range bad {
		if _, err := Resolve(perm(t, b[0]), b[1]); !errors.Is(err, ErrPattern) {
			t.Errorf("Resolve(%s, %s) accepted: %v", b[0], b[1], err)
		}
	}
}

func TestTargetNode(t *testing.T) {
	p := perm(t, "inventory.item.read")
	cases := map[Target]string{
		{Level: LevelOrganization}:          "organization:main#inventory_item_read_grant",
		{Level: LevelSite, Site: "s"}:       "site:s#inventory_item_read_grant",
		{Level: LevelProject, Project: "p"}: "project:p#inventory_item_read_grant",
		{Level: LevelResource, ID: "i"}:     "inventory_item:i#read_grant",
	}
	for tg, want := range cases {
		n, rel := tg.Node(p)
		if got := n.Type + ":" + n.ID + "#" + rel; got != want {
			t.Errorf("%+v: %s, want %s", tg, got, want)
		}
	}
}

func TestTuples(t *testing.T) {
	r := model.Role{ID: "r", Scope: model.ScopeProject, Grants: []model.Grant{
		{Permission: "inventory.item.read", Resource: "atl:projects:*:project/p/*"},
		{Permission: "unknown.x.y", Resource: "atl:inventory:*:item/*"},
		{Permission: "inventory.item.read", Resource: "bad"},
	}}
	ts := RoleTuples(r)
	if len(ts) != 1 || ts[0].Key() != "project:p#inventory_item_read_grant@project_role:r#member" {
		t.Fatalf("role tuples: %+v", ts)
	}
	m := MembershipTuple(r, model.SubjectAPIKey, "k")
	if m.Key() != "project_role:r#member@api_key:k" {
		t.Fatalf("membership: %s", m.Key())
	}
	g := model.Role{ID: "g", Scope: model.ScopeGlobal}
	if MembershipTuple(g, model.SubjectUser, "u").Key() != "role:g#member@user:u" {
		t.Fatal("global membership")
	}
	k := KeyTuples(model.APIKey{ID: "k", Grants: []model.Grant{{Permission: "inventory.item.read", Resource: "atl:inventory:*:item/*"}}})
	if len(k) != 1 || k[0].Key() != "organization:main#inventory_item_read_grant@api_key:k" {
		t.Fatalf("key tuples: %+v", k)
	}
	add, del := Diff([]Tuple{ts[0], m}, []Tuple{m, k[0]})
	if len(add) != 1 || add[0].Key() != k[0].Key() || len(del) != 1 || del[0].Key() != ts[0].Key() {
		t.Fatalf("diff: %+v %+v", add, del)
	}
}

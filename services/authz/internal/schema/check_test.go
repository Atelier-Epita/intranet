package schema

import (
	"errors"
	"slices"
	"testing"
)

func keysOf(ts []Tuple) []string {
	out := make([]string, len(ts))
	for i, t := range ts {
		out[i] = t.Key()
	}
	slices.Sort(out)
	return out
}

func TestResolveCheck(t *testing.T) {
	cases := []struct {
		perm, target string
		parents      []string
		entity, rel  string
		ctx          []string
	}{
		{"audit.record.read", "atl:audit:*:record/*", nil, "organization:main", "audit_record_read", nil},
		{"settings.organization.update", "atl:settings:*:organization/main", nil, "organization:main", "settings_organization_update", nil},
		{"inventory.item.create", "atl:inventory:paris:item/*", nil, "site:paris", "inventory_item_create",
			[]string{"site:paris#organization@organization:main"}},
		{"events.event.create", "atl:settings:paris:site/paris", nil, "site:paris", "events_event_create",
			[]string{"site:paris#organization@organization:main"}},
		{"inventory.item.create", "atl:projects:paris:project/p1", nil, "project:p1", "inventory_item_create", []string{
			"project:p1#organization@organization:main", "project:p1#site@site:paris", "site:paris#organization@organization:main"}},
		{"inventory.item.create", "atl:projects:*:project/p1/*", nil, "project:p1", "inventory_item_create",
			[]string{"project:p1#organization@organization:main"}},
		{"inventory.item.update", "atl:inventory:paris:item/i1", []string{"atl:projects:paris:project/p1"}, "inventory_item:i1", "update", []string{
			"inventory_item:i1#organization@organization:main", "inventory_item:i1#project@project:p1",
			"inventory_item:i1#site@site:paris", "project:p1#organization@organization:main", "project:p1#site@site:paris",
			"site:paris#organization@organization:main"}},
		{"inventory.item.update", "atl:inventory:*:item/i1", []string{"atl:settings:strasbourg:site/strasbourg"}, "inventory_item:i1", "update", []string{
			"inventory_item:i1#organization@organization:main", "inventory_item:i1#site@site:strasbourg",
			"site:strasbourg#organization@organization:main"}},
		{"projects.file.read", "atl:projects:paris:project/p1/file/f1", nil, "projects_file:f1", "read", []string{
			"project:p1#organization@organization:main", "project:p1#site@site:paris",
			"projects_file:f1#organization@organization:main", "projects_file:f1#project@project:p1",
			"projects_file:f1#site@site:paris", "site:paris#organization@organization:main"}},
		{"finance.customer.read", "atl:finance:*:customer/c1", []string{"atl:projects:paris:project/p1"}, "finance_customer:c1", "read",
			[]string{"finance_customer:c1#organization@organization:main"}},
	}
	for _, c := range cases {
		q, err := ResolveCheck(perm(t, c.perm), c.target, c.parents, "paris")
		if err != nil {
			t.Errorf("%s on %s: %v", c.perm, c.target, err)
			continue
		}
		got := q.Entity.Type + ":" + q.Entity.ID
		want := slices.Clone(c.ctx)
		slices.Sort(want)
		if got != c.entity || q.Permission != c.rel || !slices.Equal(keysOf(q.Context), want) {
			t.Errorf("%s on %s: %s %s %v", c.perm, c.target, got, q.Permission, keysOf(q.Context))
		}
	}
	bad := [][3]string{
		{"inventory.item.read", "garbage", ""},
		{"inventory.item.read", "atl:events:paris:event/e1", ""},
		{"finance.customer.read", "atl:projects:paris:project/p1", ""},
		{"inventory.item.read", "atl:inventory:paris:item/i1/*", ""},
		{"inventory.item.read", "atl:inventory:paris:item/i1", "nope"},
		{"inventory.item.read", "atl:inventory:paris:item/i1", "atl:inventory:paris:item/*"},
		{"projects.file.read", "atl:projects:paris:project/p1/file/*", ""},
	}
	for _, b := range bad {
		var parents []string
		if b[2] != "" {
			parents = []string{b[2]}
		}
		if _, err := ResolveCheck(perm(t, b[0]), b[1], parents, "paris"); !errors.Is(err, ErrTarget) {
			t.Errorf("%s on %s accepted: %v", b[0], b[1], err)
		}
	}
}

// TestResolveCheckForgedSite: p1 is really in paris, the caller claims otherwise.
func TestResolveCheckForgedSite(t *testing.T) {
	const org, lyonOrg = "#organization@organization:main", "site:lyon#organization@organization:main"
	item := []string{"inventory_item:i1" + org, "inventory_item:i1#site@site:lyon", lyonOrg}
	file := []string{"project:p1" + org, "projects_file:f1" + org, "projects_file:f1#project@project:p1"}
	cases := []struct {
		name, perm, target string
		parents            []string
		real               string
		ctx                []string
	}{
		{"project of another site", "inventory.item.update", "atl:inventory:lyon:item/i1", []string{"atl:projects:paris:project/p1"}, "paris", item},
		{"project claiming the site of the resource", "inventory.item.update", "atl:inventory:lyon:item/i1",
			[]string{"atl:projects:lyon:project/p1"}, "paris", item},
		{"unknown project", "inventory.item.update", "atl:inventory:lyon:item/i1", []string{"atl:projects:lyon:project/p1"}, "", item},
		{"resource without site", "inventory.item.update", "atl:inventory:*:item/i1", []string{"atl:projects:paris:project/p1"}, "paris",
			[]string{"inventory_item:i1" + org}},
		{"project itself", "projects.project.read", "atl:projects:lyon:project/p1", nil, "paris", []string{"project:p1" + org}},
		{"unknown project itself", "projects.project.read", "atl:projects:lyon:project/p1", nil, "", []string{"project:p1" + org}},
		{"file of the project", "projects.file.read", "atl:projects:lyon:project/p1/file/f1", nil, "paris", file},
	}
	for _, c := range cases {
		q, err := ResolveCheck(perm(t, c.perm), c.target, c.parents, c.real)
		slices.Sort(c.ctx)
		if err != nil || !slices.Equal(keysOf(q.Context), c.ctx) {
			t.Errorf("%s: %v %v", c.name, keysOf(q.Context), err)
		}
	}
}

func TestProjectOf(t *testing.T) {
	parent := []string{"atl:projects:paris:project/p1"}
	for _, c := range []struct {
		target  string
		parents []string
		want    string
	}{
		{"atl:projects:paris:project/p2/file/f1", parent, "p2"},
		{"atl:inventory:paris:item/i1", parent, "p1"},
		{"atl:inventory:paris:item/i1", nil, ""},
		{"atl:projects:paris:project/*", nil, ""},
		{"garbage", parent, ""},
	} {
		if got := ProjectOf(c.target, c.parents); got != c.want {
			t.Errorf("%s: %q, want %q", c.target, got, c.want)
		}
	}
}

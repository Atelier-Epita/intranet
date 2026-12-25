package authorizer

import (
	"context"
	"errors"
	"slices"
	"strings"
	"testing"

	"github.com/Atelier-Epita/intranet/pkg/catalog"
	"github.com/Atelier-Epita/intranet/pkg/principal"
	"github.com/Atelier-Epita/intranet/services/authz/internal/model"
)

func TestExceeding(t *testing.T) {
	d, _, a := fixture()
	ctx := context.Background()
	d.roles["super"] = model.Role{ID: "super", Grants: []model.Grant{grant("*", "atl:*:*:*/*")}}
	d.roles["paris"] = model.Role{ID: "paris", Grants: []model.Grant{grant("inventory.*", "atl:inventory:paris:*/*")}}
	d.roles["chef"] = model.Role{ID: "chef", Scope: model.ScopeProject, ProjectID: "p1", Grants: []model.Grant{grant("projects.file.*", "atl:projects:*:project/p1/*")}}
	d.roles["one"] = model.Role{ID: "one", Grants: []model.Grant{grant("inventory.item.update", "atl:inventory:paris:item/i1")}}
	every := model.Role{ID: "every"} // all the permissions of today, without wildcard: the board and the treasury together
	for _, p := range catalog.All() {
		every.Grants = append(every.Grants, grant(p.Name, "atl:"+p.Service()+":*:"+strings.TrimPrefix(p.ResourceType(), p.Service()+"_")+"/*"))
	}
	d.roles["every"], d.assign["both"] = every, []string{"every"}
	d.assign["root"], d.assign["resp"], d.assign["pm"], d.assign["single"] = []string{"super"}, []string{"paris"}, []string{"chef"}, []string{"one"}
	d.keys["rootkey"] = model.APIKey{ID: "rootkey", OwnerKind: principal.OwnerUser, OwnerID: "root", Grants: []model.Grant{grant("inventory.item.update", "atl:inventory:*:item/*")}}
	user := func(id string) principal.Principal { return principal.Principal{ID: id, Kind: principal.KindUser} }
	key := principal.Principal{ID: "rootkey", Kind: principal.KindAPIKey}
	const update = "inventory.item.update"
	for _, c := range []struct {
		name  string
		p     principal.Principal
		grant model.Grant
		over  bool
	}{
		{"super gives everything", user("root"), grant("*", "atl:*:*:*/*"), false},
		{"super gives treasury", user("root"), grant("finance.account.manage", "atl:finance:*:account/*"), false},
		{"every permission of today", user("both"), grant("finance.account.manage", "atl:finance:*:account/*"), false},
		{"later permissions of a service", user("both"), grant("finance.*", "atl:finance:*:*/*"), true},
		{"later permissions", user("both"), grant("*", "atl:*:*:*/*"), true},
		{"same site", user("resp"), grant(update, "atl:inventory:paris:item/*"), false},
		{"narrower wildcard", user("resp"), grant("inventory.item.*", "atl:inventory:paris:item/*"), false},
		{"wider than the site", user("resp"), grant(update, "atl:inventory:*:item/*"), true},
		{"other site", user("resp"), grant(update, "atl:inventory:strasbourg:item/*"), true},
		{"not held", user("resp"), grant("finance.account.manage", "atl:finance:paris:account/*"), true},
		{"wildcard over what is held", user("resp"), grant("*", "atl:*:paris:*/*"), true},
		{"project of the site", user("resp"), grant(update, "atl:projects:paris:project/p1/*"), false},
		{"project of another site, false site in the pattern", user("resp"), grant(update, "atl:projects:paris:project/p9/*"), true},
		{"project of an unknown site", user("resp"), grant(update, "atl:projects:paris:project/p404/*"), true},
		{"resource whose site is only claimed", user("resp"), grant(update, "atl:inventory:paris:item/i1"), true},
		{"resource held by name", user("single"), grant(update, "atl:inventory:strasbourg:item/i1"), false},
		{"own project", user("pm"), grant("projects.file.read", "atl:projects:*:project/p1/*"), false},
		{"other project", user("pm"), grant("projects.file.read", "atl:projects:*:project/p2/*"), true},
		{"key within its scopes", key, grant(update, "atl:inventory:*:item/*"), false},
		{"key beyond its scopes", key, grant("finance.invoice.read", "atl:finance:*:invoice/*"), true},
		{"anonymous", principal.Principal{Kind: principal.KindAnonymous}, grant(update, "atl:inventory:*:item/*"), true},
		{"service", principal.Principal{ID: "projects", Kind: principal.KindService}, grant("*", "atl:*:*:*/*"), false},
		{"grant without effect", user("resp"), grant("gone.from.catalogue", "atl:gone:*:from/*"), false},
	} {
		over, err := a.Exceeding(ctx, c.p, []model.Grant{c.grant})
		if err != nil || (len(over) > 0) != c.over {
			t.Errorf("%s: %v %v", c.name, over, err)
		}
	}
	d.serr = errors.New("down")
	if _, err := a.Exceeding(ctx, user("resp"), []model.Grant{grant(update, "atl:projects:paris:project/p1/*")}); err == nil {
		t.Error("the site of the project must be read")
	}
	d.serr, d.err = nil, errors.New("down")
	if _, err := a.Exceeding(ctx, user("resp"), []model.Grant{grant(update, "atl:inventory:paris:item/*")}); err == nil {
		t.Error("store error must surface")
	}
}

func TestWildcardRole(t *testing.T) {
	d, _, a := fixture()
	ctx := context.Background()
	d.roles["super"] = model.Role{ID: "super", Grants: []model.Grant{grant("*", "atl:*:*:*/*")}}
	d.assign["u-root"] = []string{"super"}
	root := principal.Principal{ID: "u-root", Kind: principal.KindUser}
	if names, admin, err := a.Effective(ctx, root); err != nil || !admin || len(names) != len(catalog.All()) {
		t.Fatalf("effective: %d %v %v", len(names), admin, err)
	}
	if s, err := a.Lookup(ctx, root, "inventory.item.read"); err != nil || !s.All {
		t.Fatalf("lookup: %+v %v", s, err)
	}
	h, err := a.Subjects(ctx, "finance.purchase.approve", "atl:finance:paris:purchase/x", nil)
	if err != nil || !slices.Contains(h.UserIDs, "u-root") {
		t.Fatalf("subjects: %+v %v", h, err)
	}
}

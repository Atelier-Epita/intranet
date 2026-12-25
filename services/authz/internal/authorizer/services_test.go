package authorizer

import (
	"context"
	"slices"
	"testing"

	"github.com/Atelier-Epita/intranet/pkg/catalog"
	authzv1 "github.com/Atelier-Epita/intranet/pkg/gen/authz/v1"
	"github.com/Atelier-Epita/intranet/pkg/principal"
	"github.com/Atelier-Epita/intranet/services/authz/internal/model"
)

func TestServicePermissionsExist(t *testing.T) {
	for service, perms := range servicePermissions {
		for name := range perms {
			if _, ok := catalog.Get(name); !ok {
				t.Errorf("%s: unknown permission %s", service, name)
			}
		}
	}
}

// TestServicesAreLimited: a service only holds the permissions of its own calls.
func TestServicesAreLimited(t *testing.T) {
	_, _, a := fixture()
	ctx := context.Background()
	for _, c := range []struct {
		service, perm string
		check, lookup bool
	}{
		{"search", "members.member.read", true, true},
		{"search", "events.event.update", false, true},
		{"search", "members.member.read_private", false, false},
		{"search", "borrowing.identity.read", false, false},
		{"devices", "inventory.stock.adjust", true, true},
		{"devices", "authz.role.update", false, false},
		{"projects", "projects.apikey.manage", true, true},
		{"projects", "sales.order.read", true, true},
		{"projects", "sales.order.update", false, false},
		{"signatures", "finance.quote.update", true, true},
		{"signatures", "borrowing.sheet.update", false, false},
		{"events", "events.event.read_private", false, false},
		{"gateway", "members.member.read", false, false},
		{"unknown", "members.member.read", false, false},
		{"", "members.member.read", false, false},
	} {
		p := principal.Principal{ID: c.service, Kind: principal.KindService}
		reason, err := a.Decide(ctx, p, c.perm, "atl:x:*:y/*", nil)
		if err != nil || (reason == authzv1.Reason_REASON_ALLOWED) != c.check {
			t.Errorf("%s %s: check %v %v", c.service, c.perm, reason, err)
		}
		if s, err := a.Lookup(ctx, p, c.perm); err != nil || s.All != c.lookup {
			t.Errorf("%s %s: lookup %+v %v", c.service, c.perm, s, err)
		}
	}
}

// TestDelegated: a delegated principal lists the events of its user and does nothing else.
func TestDelegated(t *testing.T) {
	d, _, a := fixture()
	ctx := context.Background()
	lab := d.roles["lab"]
	lab.Grants = append(lab.Grants, model.Grant{Permission: "events.event.read_private", Resource: "atl:events:paris:event/*"})
	d.roles["lab"] = lab
	p := principal.Delegated("events", "u1", "r")
	if s, err := a.Lookup(ctx, p, "events.event.read_private"); err != nil || !s.Sites["paris"] || s.All {
		t.Fatalf("lookup: %+v %v", s, err)
	}
	if s, _ := a.Lookup(ctx, p, "inventory.item.read"); s.All || len(s.Sites) > 0 {
		t.Fatalf("other permission: %+v", s)
	}
	if r, _ := a.Decide(ctx, p, "inventory.item.update", "atl:inventory:paris:item/i1", nil); r != authzv1.Reason_REASON_DENIED {
		t.Fatalf("check: %v", r)
	}
	if names, admin, _ := a.Effective(ctx, p); len(names) != 0 || admin {
		t.Fatalf("effective: %v", names)
	}
	if global, _, err := a.Roles(ctx, p); err != nil || !slices.Equal(global, []string{"def", "lab"}) {
		t.Fatalf("roles: %v %v", global, err)
	}
}

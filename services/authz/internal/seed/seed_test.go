package seed_test

import (
	"context"
	"testing"
	"time"

	"github.com/Atelier-Epita/intranet/pkg/catalog"
	authzv1 "github.com/Atelier-Epita/intranet/pkg/gen/authz/v1"
	"github.com/Atelier-Epita/intranet/pkg/principal"
	"github.com/Atelier-Epita/intranet/services/authz/internal/roles"
	"github.com/Atelier-Epita/intranet/services/authz/internal/schema"
	"github.com/Atelier-Epita/intranet/services/authz/internal/seed"
	"github.com/Atelier-Epita/intranet/services/authz/internal/store"
	"github.com/Atelier-Epita/intranet/services/authz/internal/testenv"
)

func TestRolesAreValid(t *testing.T) {
	for _, in := range seed.Roles() {
		if err := roles.ValidateGrants(in.Grants, ""); err != nil || len(in.Grants) == 0 {
			t.Errorf("%s: %v", in.Name, err)
		}
	}
}

func TestRun(t *testing.T) {
	e := testenv.New(t, "Membre")
	ctx := testenv.As("authz", principal.KindService)
	for range 2 {
		if err := seed.Run(ctx, e.Store, e.Roles, true); err != nil {
			t.Fatal(err)
		}
	}
	rs, _ := e.Store.ListRoles(ctx, store.RoleFilter{}, "", 50)
	if len(rs) != len(seed.Roles()) {
		t.Fatalf("roles: %d", len(rs))
	}
	if sites, _ := e.Store.AllSites(ctx); len(sites) != 2 {
		t.Fatalf("sites: %+v", sites)
	}
	if o, found, _ := e.Store.Organization(ctx); !found || o.AssociationName == "" {
		t.Fatal("organization not seeded")
	}
	bg := context.Background()
	admin := principal.Principal{ID: seed.DevAdminID, Kind: principal.KindUser, ACR: "passkey", AuthTime: time.Now()}
	if r, _ := e.Authz.Decide(bg, admin, "authz.role.update", "atl:authz:*:role/x", nil); r != authzv1.Reason_REASON_ALLOWED {
		t.Fatalf("dev admin: %v", r)
	}
	member := principal.Principal{ID: "someone", Kind: principal.KindUser}
	if r, _ := e.Authz.Decide(bg, member, "events.event.create", "atl:settings:paris:site/paris", nil); r != authzv1.Reason_REASON_ALLOWED {
		t.Fatalf("default role: %v", r)
	}
	if r, _ := e.Authz.Decide(bg, member, "authz.role.update", "atl:authz:*:role/x", nil); r != authzv1.Reason_REASON_DENIED {
		t.Fatalf("member escalation: %v", r)
	}
	// Role membership: the dev admin holds its two assigned roles plus the default one.
	def, _, _ := e.Store.RoleByName(ctx, "Membre", "")
	if g, p, err := e.Authz.Roles(bg, member); err != nil || len(g) != 1 || g[0] != def.ID || len(p) != 0 {
		t.Fatalf("member roles: %v %v %v", g, p, err)
	}
	if g, _, err := e.Authz.Roles(bg, admin); err != nil || len(g) != 3 {
		t.Fatalf("admin roles: %v %v", g, err)
	}
}

// TestIdentityDocumentGrants keeps the ID documents of borrowers away from the lab managers.
func TestIdentityDocumentGrants(t *testing.T) {
	for _, in := range seed.Roles() {
		got := map[string]bool{}
		for _, g := range in.Grants {
			got[g.Permission] = true
		}
		if in.Name == "Lab Manager" && (got["borrowing.identity.read"] || !got["borrowing.sheet.approve"]) {
			t.Errorf("Lab Manager: identity.read=%v sheet.approve=%v", got["borrowing.identity.read"], got["borrowing.sheet.approve"])
		}
		if in.Name == "Bureau" && !got["borrowing.identity.read"] {
			t.Error("Bureau lost borrowing.identity.read")
		}
	}
}

// TestSuperAdminGrants keeps one role able to give the others.
func TestSuperAdminGrants(t *testing.T) {
	for _, in := range seed.Roles() {
		all := len(schema.ExpandAll(in.Grants)) == len(catalog.All())
		if all != (in.Name == seed.SuperAdminRole) {
			t.Errorf("%s holds everything: %v", in.Name, all)
		}
	}
}

func TestPaymentGrants(t *testing.T) {
	want := map[string]bool{"Bureau": true, "Trésorier": true}
	for _, in := range seed.Roles() {
		got := map[string]bool{}
		for _, g := range in.Grants {
			got[g.Permission] = true
		}
		for _, p := range []string{"finance.payment.read", "finance.payment.record", "finance.payment.confirm"} {
			if got[p] != want[in.Name] {
				t.Errorf("%s: %s granted=%v", in.Name, p, got[p])
			}
		}
	}
}

func TestSalesGrants(t *testing.T) {
	writers := map[string]bool{"Bureau": true, "Trésorier": true}
	readers := map[string]bool{"Bureau": true, "Trésorier": true, "Coordinateur": true, "Lab Manager": true}
	coordinators := map[string]bool{"Bureau": true, "Trésorier": true, "Coordinateur": true}
	for _, in := range seed.Roles() {
		got := map[string]bool{}
		for _, g := range in.Grants {
			got[g.Permission] = true
		}
		for p, want := range map[string]bool{
			"sales.product.read": readers[in.Name], "sales.asset.read": readers[in.Name],
			"sales.product.create": writers[in.Name], "sales.product.delete": writers[in.Name], "sales.asset.update": writers[in.Name],
			"sales.order.read": coordinators[in.Name], "sales.promotion.read": coordinators[in.Name],
			"sales.order.confirm": writers[in.Name], "sales.order.cancel": writers[in.Name], "sales.promotion.create": writers[in.Name],
			"projects.item.read": readers[in.Name], "projects.item.update_task": writers[in.Name] || in.Name == "Lab Manager",
			"projects.item.report_failure": writers[in.Name] || in.Name == "Lab Manager",
			"sales.dashboard.read":         writers[in.Name],
			"inventory.stock.reserve":      writers[in.Name] || in.Name == "Lab Manager",
		} {
			if got[p] != want {
				t.Errorf("%s: %s granted=%v", in.Name, p, got[p])
			}
		}
	}
}

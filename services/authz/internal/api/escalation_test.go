package api_test

import (
	"net/http"
	"slices"
	"testing"
	"time"

	"github.com/Atelier-Epita/intranet/pkg/principal"
	"github.com/Atelier-Epita/intranet/services/authz/internal/model"
	"github.com/Atelier-Epita/intranet/services/authz/internal/roles"
	"github.com/Atelier-Epita/intranet/services/authz/internal/seed"
	"github.com/Atelier-Epita/intranet/services/authz/internal/testenv"
)

func grants(perm, resource string) []map[string]string {
	return []map[string]string{{"permission": perm, "resource": resource}}
}

func to(ids ...string) map[string]any {
	out := []map[string]string{}
	for _, id := range ids {
		out = append(out, map[string]string{"kind": "user", "id": id})
	}
	return map[string]any{"subjects": out}
}

// TestRoleEscalation replays the finding of the audit: a role administrator without the treasury permissions must not
// give them, to themselves or anybody else, by any route.
func TestRoleEscalation(t *testing.T) {
	c, e := setup(t)
	id := func(name string) string {
		r, found, err := e.Store.RoleByName(t.Context(), name, "")
		if err != nil || !found {
			t.Fatalf("role %s: %v", name, err)
		}
		return r.ID
	}
	board := &principal.Principal{ID: "board-1", Kind: principal.KindUser, ACR: "passkey", AuthTime: time.Now()}
	service := testenv.As("authz", principal.KindService)
	if _, err := e.Roles.Assign(service, id("Bureau"), []roles.Subject{{Kind: model.SubjectUser, ID: board.ID}}, model.SourceManual); err != nil {
		t.Fatal(err)
	}
	refused := func(method, path string, body any) {
		t.Helper()
		if code, out := c.do(board, method, path, body); code != http.StatusForbidden || out["code"] != "exceeds_own_permissions" {
			t.Errorf("%s %s: %d %v", method, path, code, out)
		}
	}
	const base = "/v1/authz/roles"
	treasury := grants("finance.account.manage", "atl:finance:*:account/*")
	refused(http.MethodPost, base, map[string]any{"name": "esc", "grants": treasury})
	refused(http.MethodPost, base, map[string]any{"name": "esc", "grants": grants("*", "atl:*:*:*/*")})
	refused(http.MethodPost, base, map[string]any{"name": "esc", "grants": grants("finance.*", "atl:finance:*:*/*")})
	for _, role := range []string{"Trésorier", seed.SuperAdminRole} {
		path := base + "/" + id(role)
		refused(http.MethodPost, path+"/assignments", to(board.ID))
		refused(http.MethodPost, path+"/assignments/remove", to(seed.DevAdminID))
		refused(http.MethodPatch, path, map[string]any{"keycloak_role": "intranet-admin"})
		refused(http.MethodPut, path+"/grants", map[string]any{"grants": []any{}})
		refused(http.MethodDelete, path, nil)
	}

	// Roles within their own rights stay theirs to manage.
	refused(http.MethodPost, base, map[string]any{"name": "Pôle vélo", "grants": grants("inventory.*", "atl:inventory:paris:*/*")}) // later permissions too
	code, out := c.do(board, http.MethodPost, base, map[string]any{"name": "Pôle vélo", "grants": grants("inventory.item.update", "atl:inventory:paris:item/*")})
	if code != http.StatusCreated {
		t.Fatalf("create: %d %v", code, out)
	}
	own := base + "/" + out["id"].(string)
	refused(http.MethodPut, own+"/grants", map[string]any{"grants": treasury})
	if code, out := c.do(board, http.MethodPost, own+"/assignments", to("member-1")); code != http.StatusOK {
		t.Fatalf("assign: %d %v", code, out)
	}
	if code, out := c.do(member, http.MethodGet, "/v1/authz/me/permissions", nil); code != http.StatusOK || !slices.Contains(out["permissions"].([]any), any("inventory.item.update")) {
		t.Fatalf("wildcard permissions: %d %v", code, out)
	}
	if err := e.Authz.Check(principal.WithContext(t.Context(), *member), "inventory.item.update", model.OrganizationARN); err == nil {
		t.Error("a wildcard on a site reaches the organization")
	}

	// The super administrator gives wildcards and any role, theirs included.
	code, out = c.do(admin, http.MethodPost, base, map[string]any{"name": "Atelier Paris", "grants": grants("inventory.*", "atl:inventory:paris:*/*")})
	if code != http.StatusCreated || out["grants"].([]any)[0].(map[string]any)["permission"] != "inventory.*" {
		t.Fatalf("wildcard role: %d %v", code, out)
	}
	if code, out := c.do(admin, http.MethodPost, base+"/"+out["id"].(string)+"/assignments", to("member-3")); code != http.StatusOK {
		t.Fatalf("assign the wildcard role: %d %v", code, out)
	}
	wide := principal.Principal{ID: "member-3", Kind: principal.KindUser}
	if names, _, err := e.Authz.Effective(t.Context(), wide); err != nil || !slices.Contains(names, "inventory.location.delete") {
		t.Fatalf("wildcard permissions: %v %v", names, err)
	}
	if code, out := c.do(admin, http.MethodPost, base+"/"+id("Trésorier")+"/assignments", to("member-2")); code != http.StatusOK {
		t.Fatalf("treasurer: %d %v", code, out)
	}
	if code, out := c.do(admin, http.MethodPost, base+"/"+id(seed.SuperAdminRole)+"/assignments", to(board.ID)); code != http.StatusOK {
		t.Fatalf("super administrator: %d %v", code, out)
	}
	if code, out := c.do(board, http.MethodPost, base, map[string]any{"name": "Compta", "grants": treasury}); code != http.StatusCreated {
		t.Fatalf("new super administrator: %d %v", code, out)
	}
	if code, out := c.do(admin, http.MethodPost, base, map[string]any{"name": "Faux", "grants": grants("nope.*", "atl:nope:*:*/*")}); code != http.StatusUnprocessableEntity {
		t.Fatalf("unknown wildcard: %d %v", code, out)
	}
}

// TestProjectEscalation bounds the roles and the keys of a project by the rights of their manager on it.
func TestProjectEscalation(t *testing.T) {
	c, _ := setup(t)
	pm := &principal.Principal{ID: "pm", Kind: principal.KindUser}
	const base, all = "/v1/authz/projects/p1", "atl:projects:*:project/p1/*"
	code, out := c.do(admin, http.MethodPost, base+"/roles", map[string]any{"name": "Gestion", "grants": append(
		grants("projects.project.manage_roles", all), append(grants("projects.apikey.manage", all), grants("projects.file.read", all)...)...)})
	if code != http.StatusCreated {
		t.Fatalf("role: %d %v", code, out)
	}
	if code, out := c.do(admin, http.MethodPost, base+"/roles/"+out["id"].(string)+"/assignments", to(pm.ID)); code != http.StatusOK {
		t.Fatalf("assign: %d %v", code, out)
	}
	code, out = c.do(admin, http.MethodPost, base+"/api-keys", map[string]any{"name": "wide", "grants": grants("*", all)})
	if code != http.StatusCreated {
		t.Fatalf("wide key: %d %v", code, out)
	}
	for path, body := range map[string]any{
		"/roles":    map[string]any{"name": "Tout", "grants": grants("*", all)},
		"/api-keys": map[string]any{"name": "ci", "grants": grants("projects.file.write", all)},
		"/api-keys/" + out["id"].(string) + "/rotate": nil,
	} {
		if code, out := c.do(pm, http.MethodPost, base+path, body); code != http.StatusForbidden || out["code"] != "exceeds_own_permissions" {
			t.Errorf("%s: %d %v", path, code, out)
		}
	}
	if code, out := c.do(pm, http.MethodPost, base+"/api-keys", map[string]any{"name": "ci", "grants": grants("projects.file.read", all)}); code != http.StatusCreated {
		t.Errorf("key within own rights: %d %v", code, out)
	}
}

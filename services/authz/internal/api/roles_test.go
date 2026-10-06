package api_test

import (
	"net/http"
	"testing"

	"github.com/Atelier-Epita/intranet/pkg/principal"
)

func TestRoles(t *testing.T) {
	c, _ := setup(t)
	code, out := c.do(admin, http.MethodGet, "/v1/authz/roles?limit=2&scope=global", nil)
	if code != http.StatusOK || len(items(out)) != 2 || out["next_cursor"] == nil {
		t.Fatalf("list: %d %v", code, out)
	}
	if code, _ := c.do(member, http.MethodGet, "/v1/authz/roles", nil); code != http.StatusForbidden {
		t.Fatalf("member list: %d", code)
	}
	role := map[string]any{"name": "Pôle vélo", "grants": []map[string]string{
		{"permission": "inventory.item.update", "resource": "atl:inventory:paris:item/*"},
	}}
	code, out = c.do(admin, http.MethodPost, "/v1/authz/roles", role)
	if code != http.StatusCreated || out["scope"] != "global" {
		t.Fatalf("create: %d %v", code, out)
	}
	id := out["id"].(string)
	base := "/v1/authz/roles/" + id
	if code, _ := c.do(admin, http.MethodPost, "/v1/authz/roles", map[string]any{}); code != http.StatusUnprocessableEntity {
		t.Fatalf("invalid body: %d", code)
	}
	if code, out := c.do(admin, http.MethodGet, base, nil); code != http.StatusOK || out["name"] != "Pôle vélo" {
		t.Fatalf("get: %d", code)
	}
	if code, _ := c.do(admin, http.MethodGet, "/v1/authz/roles/01ZZZZZZZZZZZZZZZZZZZZZZZZ", nil); code != http.StatusNotFound {
		t.Fatalf("get missing: %d", code)
	}
	if code, out := c.do(admin, http.MethodPatch, base, map[string]any{"description": "vélos"}); code != http.StatusOK || out["description"] != "vélos" {
		t.Fatalf("patch: %d %v", code, out)
	}
	grants := map[string]any{"grants": []map[string]string{{"permission": "inventory.item.update", "resource": "atl:inventory:*:item/*"}}}
	if code, _ := c.do(admin, http.MethodPut, base+"/grants", grants); code != http.StatusOK {
		t.Fatalf("grants: %d", code)
	}
	subjects := map[string]any{"subjects": []map[string]string{{"kind": "user", "id": "member-1"}, {"kind": "user", "id": "member-2"}}}
	if code, out := c.do(admin, http.MethodPost, base+"/assignments", subjects); code != http.StatusOK || len(items(out)) != 2 {
		t.Fatalf("assign: %d %v", code, out)
	}
	if code, _ := c.do(member, http.MethodPatch, "/v1/authz/roles/x", map[string]any{}); code != http.StatusForbidden {
		t.Fatalf("member update: %d", code)
	}
	if code, out := c.do(admin, http.MethodGet, base+"/assignments?limit=1", nil); code != http.StatusOK || out["next_cursor"] == nil {
		t.Fatalf("assignments: %d %v", code, out)
	}
	if code, out := c.do(admin, http.MethodPost, base+"/assignments/remove", subjects); code != http.StatusOK || out["removed"].(float64) != 2 {
		t.Fatalf("unassign: %d %v", code, out)
	}
	if code, _ := c.do(admin, http.MethodPost, base+"/assignments", map[string]any{"subjects": []any{}}); code != http.StatusUnprocessableEntity {
		t.Fatalf("empty subjects: %d", code)
	}
	if code, _ := c.do(admin, http.MethodDelete, base, nil); code != http.StatusNoContent {
		t.Fatalf("delete: %d", code)
	}
}

func TestProjectRoutes(t *testing.T) {
	c, e := setup(t)
	owner := &principal.Principal{ID: "owner", Kind: principal.KindUser}
	base := "/v1/authz/projects/p1"
	if code, _ := c.do(owner, http.MethodGet, base+"/roles", nil); code != http.StatusForbidden {
		t.Fatalf("no project permission: %d", code)
	}
	if code, _ := c.do(admin, http.MethodGet, "/v1/authz/projects/bad%20id/roles", nil); code != http.StatusNotFound {
		t.Fatalf("bad project: %d", code)
	}
	// The future projects service grants the owner role management through a project role.
	code, out := c.do(admin, http.MethodPost, base+"/roles?site=paris", map[string]any{"name": "Gestion", "keycloak_role": "ignored",
		"grants": []map[string]string{
			{"permission": "projects.project.manage_roles", "resource": "atl:projects:paris:project/p1/*"},
			{"permission": "projects.apikey.manage", "resource": "atl:projects:paris:project/p1/*"},
			{"permission": "projects.file.write", "resource": "atl:projects:paris:project/p1/*"},
		}})
	if code != http.StatusCreated || out["scope"] != "project" || out["project_id"] != "p1" || out["keycloak_role"] != nil {
		t.Fatalf("create project role: %d %v", code, out)
	}
	roleID := out["id"].(string)
	if code, _ := c.do(admin, http.MethodPost, base+"/roles/"+roleID+"/assignments", map[string]any{"subjects": []map[string]string{{"kind": "user", "id": "owner"}}}); code != http.StatusOK {
		t.Fatalf("assign owner: %d", code)
	}
	if code, out := c.do(owner, http.MethodGet, base+"/roles?site=paris", nil); code != http.StatusOK || len(items(out)) != 1 {
		t.Fatalf("owner lists project roles: %d %v", code, out)
	}
	if code, _ := c.do(owner, http.MethodPatch, base+"/roles/"+roleID, map[string]any{"name": "Chef"}); code != http.StatusOK {
		t.Fatalf("owner renames: %d", code)
	}
	global, _, _ := e.Store.RoleByName(t.Context(), "Membre", "")
	if code, _ := c.do(owner, http.MethodGet, base+"/roles/"+global.ID, nil); code != http.StatusNotFound {
		t.Fatalf("global role through project route: %d", code)
	}
	code, out = c.do(owner, http.MethodPost, base+"/api-keys", map[string]any{"name": "ci", "grants": []map[string]string{
		{"permission": "projects.file.write", "resource": "atl:projects:*:project/p1/*"}}})
	if code != http.StatusCreated || out["owner_kind"] != "project" || out["key"] == nil {
		t.Fatalf("project key: %d %v", code, out)
	}
	keyID := out["id"].(string)
	if code, out := c.do(owner, http.MethodGet, base+"/api-keys", nil); code != http.StatusOK || len(items(out)) != 1 {
		t.Fatalf("list project keys: %d", code)
	}
	if code, _ := c.do(owner, http.MethodPost, base+"/api-keys/"+keyID+"/rotate", nil); code != http.StatusOK {
		t.Fatalf("rotate project key: %d", code)
	}
	if code, _ := c.do(owner, http.MethodDelete, "/v1/authz/projects/p2/api-keys/"+keyID, nil); code != http.StatusForbidden {
		t.Fatalf("other project: %d", code)
	}
	if code, _ := c.do(owner, http.MethodDelete, base+"/api-keys/"+keyID, nil); code != http.StatusNoContent {
		t.Fatalf("revoke project key: %d", code)
	}
}

func TestMyKeysAndAdminKeys(t *testing.T) {
	c, _ := setup(t)
	code, out := c.do(member, http.MethodPost, "/v1/authz/me/api-keys", map[string]any{"name": "imprimante"})
	if code != http.StatusCreated || out["key"] == nil || out["hash"] != nil {
		t.Fatalf("create: %d %v", code, out)
	}
	id := out["id"].(string)
	if code, _ := c.do(someKey, http.MethodPost, "/v1/authz/me/api-keys", map[string]any{"name": "x"}); code != http.StatusForbidden {
		t.Fatalf("keys cannot create keys: %d", code)
	}
	if code, _ := c.do(member, http.MethodPost, "/v1/authz/me/api-keys", map[string]any{}); code != http.StatusUnprocessableEntity {
		t.Fatalf("invalid: %d", code)
	}
	if code, out := c.do(member, http.MethodGet, "/v1/authz/me/api-keys", nil); code != http.StatusOK || len(items(out)) != 1 {
		t.Fatalf("list: %d", code)
	}
	other := &principal.Principal{ID: "member-2", Kind: principal.KindUser}
	if code, _ := c.do(other, http.MethodDelete, "/v1/authz/me/api-keys/"+id, nil); code != http.StatusNotFound {
		t.Fatalf("foreign key: %d", code)
	}
	if code, out := c.do(member, http.MethodPost, "/v1/authz/me/api-keys/"+id+"/rotate", nil); code != http.StatusOK || out["key"] == nil {
		t.Fatalf("rotate: %d", code)
	}
	if code, out := c.do(admin, http.MethodGet, "/v1/authz/api-keys", nil); code != http.StatusForbidden || out["code"] != "admin_mode_required" {
		t.Fatalf("admin list without admin mode: %d %v", code, out)
	}
	if code, out := c.do(adminX, http.MethodGet, "/v1/authz/api-keys?owner_kind=user", nil); code != http.StatusOK || len(items(out)) != 1 {
		t.Fatalf("admin list: %d %v", code, out)
	}
	if code, _ := c.do(adminX, http.MethodDelete, "/v1/authz/api-keys/"+id, nil); code != http.StatusNoContent {
		t.Fatalf("admin revoke: %d", code)
	}
	if code, _ := c.do(adminX, http.MethodDelete, "/v1/authz/api-keys/01ZZZZZZZZZZZZZZZZZZZZZZZZ", nil); code != http.StatusNotFound {
		t.Fatalf("admin revoke missing: %d", code)
	}
}

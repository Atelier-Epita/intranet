package api_test

import (
	"net/http"
	"testing"

	"github.com/Atelier-Epita/intranet/pkg/principal"
)

func TestDirectoryRoles(t *testing.T) {
	c, _ := setupRole(t, "Invité")
	guest := &principal.Principal{ID: "guest", Kind: principal.KindUser}
	const dir = "/v1/authz/directory/roles"

	// Any user lists global role names, without grants.
	code, out := c.do(guest, http.MethodGet, dir+"?limit=2", nil)
	if code != http.StatusOK || len(items(out)) != 2 || out["next_cursor"] == nil {
		t.Fatalf("global: %d %v", code, out)
	}
	first := items(out)[0].(map[string]any)
	if first["grants"] != nil || first["name"] == nil || first["scope"] != "global" {
		t.Fatalf("entry: %v", first)
	}
	if code, _ := c.do(someKey, http.MethodGet, dir, nil); code != http.StatusForbidden {
		t.Fatalf("api key without authz.role.read: %d", code)
	}
	for _, bad := range []string{"?scope=other", "?scope=project", "?scope=project&project_id=bad%20id"} {
		if code, _ := c.do(guest, http.MethodGet, dir+bad, nil); code != http.StatusUnprocessableEntity {
			t.Fatalf("%s: %d", bad, code)
		}
	}

	// Project roles: projects.project.read holders, or members of a role of the project.
	project := dir + "?scope=project&project_id=p1"
	if code, _ := c.do(guest, http.MethodGet, project, nil); code != http.StatusForbidden {
		t.Fatalf("guest without project access: %d", code)
	}
	code, out = c.do(admin, http.MethodPost, "/v1/authz/projects/p1/roles", map[string]any{"name": "Équipe"})
	if code != http.StatusCreated {
		t.Fatalf("create project role: %d %v", code, out)
	}
	roleID := out["id"].(string)
	if code, out := c.do(admin, http.MethodGet, project, nil); code != http.StatusOK || len(items(out)) != 1 {
		t.Fatalf("admin lists project roles: %d %v", code, out)
	}
	assign := map[string]any{"subjects": []map[string]string{{"kind": "user", "id": "guest"}}}
	if code, _ := c.do(admin, http.MethodPost, "/v1/authz/roles/"+roleID+"/assignments", assign); code != http.StatusOK {
		t.Fatalf("assign: %d", code)
	}
	code, out = c.do(guest, http.MethodGet, project, nil)
	if code != http.StatusOK || len(items(out)) != 1 {
		t.Fatalf("role member lists project roles: %d %v", code, out)
	}
	entry := items(out)[0].(map[string]any)
	if entry["project_id"] != "p1" || entry["scope"] != "project" || entry["name"] != "Équipe" {
		t.Fatalf("project entry: %v", entry)
	}
	if code, _ := c.do(guest, http.MethodGet, dir+"?scope=project&project_id=p2", nil); code != http.StatusForbidden {
		t.Fatalf("other project: %d", code)
	}
}

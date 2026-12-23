package api_test

import (
	"net/http"
	"strings"
	"testing"

	authzv1 "github.com/Atelier-Epita/intranet/pkg/gen/authz/v1"
	"github.com/Atelier-Epita/intranet/pkg/principal"
)

// provision creates the manager role of a project as the projects service does and assigns it to owner.
func (c client) provision(project, site, owner string, perms ...string) {
	c.t.Helper()
	svc := &principal.Principal{ID: "projects", Kind: principal.KindService}
	base, grants := "/v1/authz/projects/"+project+"/roles", []map[string]string{}
	for _, p := range perms {
		grants = append(grants, map[string]string{"permission": p, "resource": "atl:projects:" + site + ":project/" + project + "/*"})
	}
	code, out := c.do(svc, http.MethodPost, base+"?site="+site, map[string]any{"name": "Gestion", "grants": grants})
	if code != http.StatusCreated {
		c.t.Fatalf("provision: %d %v", code, out)
	}
	subjects := map[string]any{"subjects": []map[string]string{{"kind": "user", "id": owner}}}
	if code, out := c.do(svc, http.MethodPost, base+"/"+out["id"].(string)+"/assignments?site="+site, subjects); code != http.StatusOK {
		c.t.Fatalf("assign: %d %v", code, out)
	}
}

// TestOwnProjectOnForeignResources: the owner of a project in strasbourg names it as the parent of
// resources of paris, through their role, a role they forge and keys they forge.
func TestOwnProjectOnForeignResources(t *testing.T) {
	c, e := setup(t)
	owner := &principal.Principal{ID: "owner", Kind: principal.KindUser}
	perms := []string{"projects.project.manage_roles", "projects.apikey.manage"}
	targets := map[string]string{ // permission -> resource type
		"finance.invoice.read": "finance:SITE:invoice/x", "finance.invoice.update": "finance:SITE:invoice/x",
		"finance.quote.update": "finance:SITE:quote/x", "inventory.item.update": "inventory:SITE:item/x",
		"events.event.update": "events:SITE:event/x", "projects.item.update": "projects:SITE:item/x",
		"devices.file.manage": "devices:SITE:file/x",
	}
	for p := range targets {
		perms = append(perms, p)
	}
	c.provision("p1", "strasbourg", owner.ID, perms...)

	forged := []map[string]string{}
	for p := range targets {
		forged = append(forged, map[string]string{"permission": p, "resource": "atl:projects:paris:project/p1/*"})
	}
	base := "/v1/authz/projects/p1"
	code, out := c.do(owner, http.MethodPost, base+"/roles?site=strasbourg", map[string]any{"name": "Forged", "grants": forged})
	if code != http.StatusCreated {
		t.Fatalf("role: %d %v", code, out)
	}
	c.do(owner, http.MethodPost, base+"/roles/"+out["id"].(string)+"/assignments", map[string]any{"subjects": []map[string]string{{"kind": "user", "id": "owner"}}})
	callers := map[string]principal.Principal{"owner": *owner}
	for name, path := range map[string]string{"project key": base + "/api-keys", "user key": "/v1/authz/me/api-keys"} {
		code, out := c.do(owner, http.MethodPost, path, map[string]any{"name": "k", "grants": forged})
		if code != http.StatusCreated {
			t.Fatalf("%s: %d %v", name, code, out)
		}
		callers[name] = principal.Principal{ID: out["id"].(string), Kind: principal.KindAPIKey}
	}

	for name, p := range callers {
		for perm, target := range targets {
			for _, tc := range []struct {
				site, claimed string
				allowed       bool
			}{
				{"strasbourg", "strasbourg", true},
				{"paris", "strasbourg", false},
				{"paris", "paris", false},
			} {
				got, err := e.Authz.Decide(t.Context(), p, perm, "atl:"+strings.ReplaceAll(target, "SITE", tc.site),
					[]string{"atl:settings:" + tc.site + ":site/" + tc.site, "atl:projects:" + tc.claimed + ":project/p1"})
				if err != nil || (got == authzv1.Reason_REASON_ALLOWED) != tc.allowed {
					t.Errorf("%s, %s in %s, project claimed in %s: %v %v", name, perm, tc.site, tc.claimed, got, err)
				}
			}
		}
	}
}

// TestForgedSiteParameter: rights on a site do not reach the projects of another one through ?site=.
func TestForgedSiteParameter(t *testing.T) {
	c, _ := setup(t)
	c.provision("p1", "strasbourg", "owner", "projects.project.manage_roles")
	code, out := c.do(admin, http.MethodPost, "/v1/authz/roles", map[string]any{"name": "Projets Paris", "grants": []map[string]string{
		{"permission": "projects.project.manage_roles", "resource": "atl:projects:paris:project/*"}}})
	if code != http.StatusCreated {
		t.Fatalf("site role: %d %v", code, out)
	}
	c.do(admin, http.MethodPost, "/v1/authz/roles/"+out["id"].(string)+"/assignments",
		map[string]any{"subjects": []map[string]string{{"kind": "user", "id": "member-1"}}})
	c.provision("p2", "paris", "owner", "projects.project.manage_roles")
	owner := &principal.Principal{ID: "owner", Kind: principal.KindUser}
	for _, tc := range []struct {
		p    *principal.Principal
		path string
		want int
	}{
		{member, "p1/roles?site=paris", http.StatusForbidden},
		{member, "p1/roles?site=strasbourg", http.StatusForbidden},
		{member, "unknown/roles?site=paris", http.StatusForbidden},
		{member, "p2/roles?site=paris", http.StatusOK},
		{owner, "p1/roles?site=strasbourg", http.StatusOK},
		{owner, "p1/roles", http.StatusOK},
		{admin, "unknown/roles?site=paris", http.StatusOK},
	} {
		if code, out := c.do(tc.p, http.MethodGet, "/v1/authz/projects/"+tc.path, nil); code != tc.want {
			t.Errorf("%s %s: %d %v, want %d", tc.p.ID, tc.path, code, out, tc.want)
		}
	}
}

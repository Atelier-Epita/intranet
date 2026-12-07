package api_test

import (
	"context"
	"net/http"
	"testing"

	"github.com/Atelier-Epita/intranet/pkg/principal"
)

// TestStoreOutage calls every route with the database gone: none may succeed or panic.
func TestStoreOutage(t *testing.T) {
	c, e := setup(t)
	_, role := c.do(admin, http.MethodPost, "/v1/authz/roles", map[string]any{"name": "Pôle"})
	roleBase := "/v1/authz/roles/" + role["id"].(string)
	if err := e.Mongo.Disconnect(context.Background()); err != nil {
		t.Fatal(err)
	}
	subjects := map[string]any{"subjects": []map[string]string{{"kind": "user", "id": "member-1"}}}
	static := map[string]bool{"/v1/public/settings/contact-email.svg": true, "/v1/authz/permissions": true}
	for _, tc := range []struct {
		method, path string
		body         any
	}{
		{http.MethodGet, "/v1/public/settings", nil},
		{http.MethodGet, "/v1/public/settings/contact-email.svg", nil},
		{http.MethodGet, "/v1/authz/permissions", nil},
		{http.MethodGet, "/v1/authz/me/permissions", nil},
		{http.MethodGet, "/v1/authz/me/assignments", nil},
		{http.MethodGet, "/v1/authz/me/logins", nil},
		{http.MethodGet, "/v1/authz/logins?user_id=x", nil},
		{http.MethodGet, "/v1/authz/assignments", nil},
		{http.MethodGet, "/v1/authz/directory/roles", nil},
		{http.MethodGet, "/v1/authz/roles", nil},
		{http.MethodPost, "/v1/authz/roles", map[string]any{"name": "X"}},
		{http.MethodGet, roleBase, nil},
		{http.MethodPatch, roleBase, map[string]any{"description": "x"}},
		{http.MethodDelete, roleBase, nil},
		{http.MethodPut, roleBase + "/grants", map[string]any{"grants": []any{}}},
		{http.MethodGet, roleBase + "/assignments", nil},
		{http.MethodPost, roleBase + "/assignments", subjects},
		{http.MethodPost, roleBase + "/assignments/remove", subjects},
		{http.MethodGet, "/v1/authz/projects/p1/roles", nil},
		{http.MethodGet, "/v1/authz/api-keys", nil},
		{http.MethodDelete, "/v1/authz/api-keys/k1", nil},
		{http.MethodGet, "/v1/authz/me/api-keys", nil},
		{http.MethodPost, "/v1/authz/me/api-keys", map[string]any{"name": "k"}},
		{http.MethodDelete, "/v1/authz/me/api-keys/k1", nil},
		{http.MethodPost, "/v1/authz/me/api-keys/k1/rotate", nil},
		{http.MethodGet, "/v1/authz/me/mfa", nil},
		{http.MethodPost, "/v1/authz/me/mfa/totp", map[string]any{"name": "app"}},
		{http.MethodPost, "/v1/authz/me/mfa/totp/f1/confirm", map[string]any{"code": "123456"}},
		{http.MethodPost, "/v1/authz/me/mfa/webauthn/begin", map[string]any{"name": "key"}},
		{http.MethodDelete, "/v1/authz/me/mfa/f1", nil},
		{http.MethodGet, "/v1/authz/settings/organization", nil},
		{http.MethodPut, "/v1/authz/settings/organization", map[string]any{"name": "Atelier"}},
		{http.MethodGet, "/v1/authz/settings/sites", nil},
		{http.MethodGet, "/v1/authz/settings/sites/lyon", nil},
		{http.MethodPut, "/v1/authz/settings/sites/lyon", map[string]any{"name": "Lyon", "address": "1 rue"}},
		{http.MethodDelete, "/v1/authz/settings/sites/lyon", nil},
	} {
		for name, pr := range map[string]*principal.Principal{"admin": adminSU, "member": member} {
			if code, _ := c.do(pr, tc.method, tc.path, tc.body); code < 300 && !static[tc.path] {
				t.Errorf("%s %s as %s: %d during outage", tc.method, tc.path, name, code)
			}
		}
	}
}

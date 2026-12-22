package api

import (
	"net/http"
	"testing"

	"github.com/Atelier-Epita/intranet/pkg/authzclient"
)

// TestAPIKeyIsNotItsOwner: the inbox, preferences and personal webhooks have no scope, so user
// keys never reach them; organisation webhooks follow notifications.webhook.manage.
func TestAPIKeyIsNotItsOwner(t *testing.T) {
	x := newHarness(t)
	const key, base = "ukey:u1", "/v1/notifications"
	hook := map[string]any{"scope": "user", "kind": "webhook", "name": "mine", "url": "https://example.com/h"}
	var w struct {
		ID string `json:"id"`
	}
	x.Expect(x.Call(http.MethodPost, base+"/webhooks", "u1", hook), http.StatusCreated, &w)
	want := func(method, path string, body any, status int) {
		t.Helper()
		if r := x.Call(method, base+path, key, body); r.Code != status {
			t.Errorf("%s %s: %d %s", method, path, r.Code, r.Body)
		}
	}
	for _, path := range []string{"", "/unread-count", "/preferences", "/webhooks", "/deliveries"} {
		want(http.MethodGet, path, nil, http.StatusForbidden)
	}
	want(http.MethodPost, "/read-all", nil, http.StatusForbidden)
	want(http.MethodPost, "/X/read", nil, http.StatusForbidden)
	want(http.MethodPut, "/preferences", map[string]any{"types": map[string]any{}}, http.StatusForbidden)
	want(http.MethodPost, "/webhooks", hook, http.StatusForbidden)
	want(http.MethodGet, "/webhooks/"+w.ID, nil, http.StatusNotFound)
	want(http.MethodDelete, "/webhooks/"+w.ID, nil, http.StatusNotFound)
	want(http.MethodGet, "/deliveries?webhook="+w.ID, nil, http.StatusNotFound)

	hook["scope"] = "organization"
	want(http.MethodPost, "/webhooks", hook, http.StatusForbidden)
	x.authz.Grant(key, PermWebhookManage, authzclient.Scope{All: true})
	want(http.MethodPost, "/webhooks", hook, http.StatusCreated)
	want(http.MethodGet, "/webhooks?scope=organization", nil, http.StatusOK)
}

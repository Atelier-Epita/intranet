package api

import (
	"net/http"
	"testing"

	"github.com/Atelier-Epita/intranet/pkg/authzclient"
	"github.com/Atelier-Epita/intranet/services/finance/internal/access"
)

// TestAPIKeyIsNotItsOwner: a user key only reaches the claims and purchases of its owner with the
// matching scope, and can never approve the claims of its owner.
func TestAPIKeyIsNotItsOwner(t *testing.T) {
	x := newHarness(t)
	paris := authzclient.Scope{Sites: []string{"paris"}}
	exp := map[string]any{"site_id": "paris", "title": "Taxi", "date": "2026-10-06", "category": "travel", "amount_cents": 2500}
	e := x.do(http.MethodPost, "/v1/finance/expenses", member, exp, http.StatusCreated)
	p := x.do(http.MethodPost, "/v1/finance/purchases", member, map[string]any{"site_id": "paris", "project_id": project,
		"title": "Planches", "lines": lines()}, http.StatusCreated)
	const key = "ukey:" + member
	ePath, pPath := "/v1/finance/expenses/"+e["id"].(string), "/v1/finance/purchases/"+p["id"].(string)
	want := func(method, path string, body any, status int) {
		t.Helper()
		if w := x.Call(method, path, key, body); w.Code != status {
			t.Errorf("%s %s: %d %s", method, path, w.Code, w.Body)
		}
	}
	files := func(kind, id, action string, status int) {
		t.Helper()
		want(http.MethodPost, "/internal/v1/attachments/authorize",
			map[string]any{"owner": "atl:finance:paris:" + kind + "/" + id, "action": action}, status)
	}
	want(http.MethodGet, ePath, nil, http.StatusNotFound)
	want(http.MethodPatch, ePath, exp, http.StatusNotFound)
	want(http.MethodDelete, ePath, nil, http.StatusNotFound)
	want(http.MethodGet, pPath, nil, http.StatusNotFound)
	files("expense", e["id"].(string), "read", http.StatusForbidden)
	files("purchase", p["id"].(string), "write", http.StatusForbidden)
	for _, path := range []string{"/v1/finance/expenses", "/v1/finance/purchases"} {
		want(http.MethodGet, path+"?mine=true", nil, http.StatusForbidden)
		var page listPage[map[string]any]
		x.Expect(x.Call(http.MethodGet, path, key, nil), http.StatusOK, &page)
		if len(page.Items) != 0 {
			t.Errorf("%s: %d items", path, len(page.Items))
		}
	}

	// The scopes of the requester's own actions open their documents.
	x.authz.Grant(key, access.ExpenseSubmit, paris)
	x.authz.Grant(key, access.PurchaseRequest, paris)
	want(http.MethodGet, pPath, nil, http.StatusOK)
	files("expense", e["id"].(string), "write", http.StatusNoContent)
	want(http.MethodPatch, ePath, exp, http.StatusOK)
	want(http.MethodPost, ePath+"/submit", nil, http.StatusOK)

	x.authz.Grant(key, access.ExpenseApprove, paris)
	if w := x.Call(http.MethodPost, ePath+"/approve", key, x.reviewed(ePath)); w.Code != http.StatusForbidden {
		t.Fatalf("self approval through a key: %d", w.Code)
	}
}

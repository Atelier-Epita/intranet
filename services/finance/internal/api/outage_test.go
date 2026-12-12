package api

import (
	"context"
	"net/http"
	"strings"
	"testing"

	"github.com/gin-gonic/gin"
)

// outageBody is a payload valid enough for most write endpoints to reach the store.
func outageBody(cust string) map[string]any {
	return map[string]any{"site_id": "paris", "project_id": project, "customer_id": cust, "kind": "company", "name": "N",
		"title": "T", "subject": "S", "lines": lines(), "fiscal_year": 2026, "amount_cents": 1000, "date": "2026-10-07",
		"method": "transfer", "category": "supplies", "group": "g", "direction": "debit", "comment": "c", "approve": true,
		"allocations": []map[string]any{{"kind": "invoice", "id": "x", "amount_cents": 1000}}, "to": "sent", "status": "sent"}
}

func (x *harness) sweep(t *testing.T, cust, user string, want func(code int) bool, label string) {
	t.Helper()
	body := outageBody(cust)
	for _, r := range x.srv.(*gin.Engine).Routes() {
		if !strings.HasPrefix(r.Path, "/v1/") {
			continue
		}
		path := r.Path
		for _, seg := range strings.Split(path, "/") {
			if strings.HasPrefix(seg, ":") {
				path = strings.Replace(path, seg, "x", 1)
			}
		}
		path += "?site=paris"
		var b any
		if r.Method != http.MethodGet && r.Method != http.MethodDelete {
			b = body
		}
		if w := x.call(r.Method, path, user, b); !want(w.Code) {
			t.Errorf("%s %s %s: status %d: %s", label, r.Method, r.Path, w.Code, w.Body)
		}
	}
}

func TestStoreOutageSweep(t *testing.T) {
	x := newHarness(t)
	cust := x.customer()
	_ = x.env.Store.Client.Disconnect(context.Background())
	x.sweep(t, cust, treasurer, func(c int) bool { return c >= 400 }, "store down")
}

func TestAuthzOutageSweep(t *testing.T) {
	x := newHarness(t)
	cust := x.customer()
	x.authz.Fail = true
	x.sweep(t, cust, treasurer, func(c int) bool { return c >= 400 }, "authz down")
}

// TestDeniedSweep calls every route as users with few or no grants: whatever the answer, it must
// not be a server error.
func TestDeniedSweep(t *testing.T) {
	x := newHarness(t)
	cust := x.customer()
	for _, user := range []string{member, stranger, ""} {
		x.sweep(t, cust, user, func(c int) bool { return c < 500 }, "user "+user)
	}
}

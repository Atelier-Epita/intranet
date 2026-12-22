package api

import (
	"net/http"
	"testing"
)

func TestListRejectsBadPages(t *testing.T) {
	x := newHarness(t)
	for _, p := range []string{"/customers?", "/suppliers?", "/quotes?", "/invoices?", "/payments?site=paris&",
		"/bank-transactions?site=paris&", "/purchases?", "/expenses?", "/budgets?", "/journal?site=paris&year=2026&"} {
		for _, q := range []string{"limit=0", "limit=abc", "cursor=%25%25"} {
			if w := x.Call(http.MethodGet, "/v1/finance"+p+q, treasurer, nil); w.Code != http.StatusBadRequest {
				t.Errorf("%s%s: status %d, want 400", p, q, w.Code)
			}
		}
	}
}

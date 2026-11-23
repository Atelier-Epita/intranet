package api

import (
	"net/http"
	"testing"
)

func TestListErrors(t *testing.T) {
	x := newHarness(t)
	lists := []string{"/customers?", "/suppliers?", "/quotes?", "/invoices?", "/payments?site=paris&",
		"/bank-transactions?site=paris&", "/purchases?", "/expenses?", "/budgets?", "/journal?site=paris&year=2026&"}
	for _, p := range lists {
		for _, q := range []string{"limit=0", "limit=abc", "cursor=%25%25"} {
			if w := x.call(http.MethodGet, "/v1/finance"+p+q, treasurer, nil); w.Code != http.StatusBadRequest {
				t.Errorf("%s%s: status %d, want 400", p, q, w.Code)
			}
		}
	}

	x.authz.Fail = true
	for _, p := range append([]string{"/summary?", "/exports/fec?site=paris&year=2026"}, lists...) {
		if w := x.call(http.MethodGet, "/v1/finance"+p, treasurer, nil); w.Code != http.StatusServiceUnavailable {
			t.Errorf("%s: status %d, want 503: %s", p, w.Code, w.Body)
		}
	}
}

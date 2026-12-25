package api

import (
	"net/http"
	"testing"

	"github.com/Atelier-Epita/intranet/pkg/authzclient"
)

func TestSummaryAPI(t *testing.T) {
	x := newHarness(t)
	x.authz.Grant(member, "finance.customer.read", authzclient.Scope{All: true})
	cust := x.customer()
	inv := x.do(http.MethodPost, "/v1/finance/invoices", member, map[string]any{"site_id": "paris", "project_id": project,
		"customer_id": cust, "lines": lines()}, http.StatusCreated)
	x.do(http.MethodPost, "/v1/finance/invoices/"+inv["id"].(string)+"/issue", treasurer, x.reviewed("/v1/finance/invoices/"+inv["id"].(string)), http.StatusOK)
	x.do(http.MethodPost, "/v1/finance/purchases", member, map[string]any{"site_id": "paris", "project_id": project, "title": "Planches",
		"lines": []map[string]any{{"description": "Planche", "quantity": 1000, "unit_price_cents": 1200, "vat_rate_bp": 2000}}}, http.StatusCreated)
	x.do(http.MethodPost, "/v1/finance/budgets", treasurer, map[string]any{"site_id": "paris", "project_id": project,
		"name": "Projet", "fiscal_year": 2026, "amount_cents": 100000}, http.StatusCreated)

	s := x.do(http.MethodGet, "/v1/finance/summary?site=paris&top=3", treasurer, nil, http.StatusOK)
	unpaid := s["unpaid"].(map[string]any)
	if unpaid["count"].(float64) != 1 || unpaid["total_cents"].(float64) != 10800 || unpaid["overdue_count"].(float64) != 0 {
		t.Fatalf("unpaid %v", unpaid)
	}
	ap := s["approvals"].(map[string]any)
	if ap["purchases"].(float64) != 1 || ap["expenses"].(float64) != 0 {
		t.Fatalf("approvals %v", ap)
	}
	b := s["budgets"].(map[string]any)
	if b["fiscal_year"].(float64) != 2026 || len(b["items"].([]any)) != 1 {
		t.Fatalf("budgets %v", b)
	}
	m := x.do(http.MethodGet, "/v1/finance/summary", member, nil, http.StatusOK)
	if m["approvals"] != nil || m["unpaid"] == nil || m["budgets"] == nil {
		t.Fatalf("member summary %v", m)
	}
	if st := x.do(http.MethodGet, "/v1/finance/summary", stranger, nil, http.StatusOK); len(st) != 0 {
		t.Fatalf("stranger summary %v", st)
	}
	x.do(http.MethodGet, "/v1/finance/summary?top=50", treasurer, nil, http.StatusUnprocessableEntity)
	x.authz.Fail = true
	x.do(http.MethodGet, "/v1/finance/summary", treasurer, nil, http.StatusServiceUnavailable)
}

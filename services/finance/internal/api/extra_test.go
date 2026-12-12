package api

import (
	"context"
	"net/http"
	"testing"

	"github.com/Atelier-Epita/intranet/services/finance/internal/payment"
)

func TestChartsAPI(t *testing.T) {
	x := newHarness(t)
	out := x.do(http.MethodGet, "/v1/finance/summary/charts?site=paris&months=6", treasurer, nil, http.StatusOK)
	if out["cashflow"] == nil || out["aging"] == nil {
		t.Fatalf("charts %v", out)
	}
	if got := x.do(http.MethodGet, "/v1/finance/summary/charts", stranger, nil, http.StatusOK); len(got) != 0 {
		t.Fatalf("stranger %v", got)
	}
	x.do(http.MethodGet, "/v1/finance/summary/charts?months=99", treasurer, nil, http.StatusUnprocessableEntity)
	x.authz.Fail = true
	x.do(http.MethodGet, "/v1/finance/summary/charts", treasurer, nil, http.StatusServiceUnavailable)
}

func TestCategoryAPI(t *testing.T) {
	x := newHarness(t)
	list := x.do(http.MethodGet, "/v1/finance/categories?site=paris", treasurer, nil, http.StatusOK)
	if len(list["items"].([]any)) == 0 {
		t.Fatal("no categories")
	}
	x.do(http.MethodPost, "/v1/finance/categories?site=paris", treasurer, map[string]any{"group": "Divers", "name": "Atelier", "direction": "both"}, http.StatusCreated)
	x.do(http.MethodPost, "/v1/finance/categories?site=paris", treasurer, map[string]any{"group": "Divers", "name": "Atelier", "direction": "both"}, http.StatusConflict)
	x.do(http.MethodPost, "/v1/finance/categories?site=paris", member, map[string]any{"group": "g", "name": "n", "direction": "both"}, http.StatusForbidden)
	x.do(http.MethodGet, "/v1/finance/categories?site=paris", member, nil, http.StatusForbidden)
	x.do(http.MethodGet, "/v1/finance/categories", treasurer, nil, http.StatusUnprocessableEntity)
	x.do(http.MethodPost, "/v1/finance/bank-transactions/reclassify?site=paris", treasurer, nil, http.StatusOK)
	x.do(http.MethodPost, "/v1/finance/bank-transactions/reclassify?site=paris", member, nil, http.StatusForbidden)
}

func TestImportInvoiceAPI(t *testing.T) {
	x := newHarness(t)
	body := map[string]any{"site_id": "paris", "customer_id": x.customer(), "lines": lines(),
		"number": "F-2024-0003", "issue_date": "2024-03-01"}
	x.do(http.MethodPost, "/v1/finance/invoices/import", treasurer, body, http.StatusCreated)
	x.do(http.MethodPost, "/v1/finance/invoices/import", treasurer, body, http.StatusConflict)
	bad := map[string]any{"site_id": "paris", "lines": lines(), "number": "bad"}
	x.do(http.MethodPost, "/v1/finance/invoices/import", treasurer, bad, http.StatusUnprocessableEntity)
	x.do(http.MethodPost, "/v1/finance/invoices/import", member, body, http.StatusForbidden)
}

func TestQuoteAPIRejections(t *testing.T) {
	x := newHarness(t)
	cust := x.customer()
	q := x.do(http.MethodPost, "/v1/finance/quotes", treasurer, map[string]any{"site_id": "paris", "customer_id": cust,
		"lines": lines(), "valid_until": "2026-12-01"}, http.StatusCreated)
	id := "/v1/finance/quotes/" + q["id"].(string)
	x.do(http.MethodPatch, id, treasurer, map[string]any{"lines": []any{}}, http.StatusUnprocessableEntity)
	x.do(http.MethodPost, id+"/status", treasurer, map[string]any{"status": "bogus"}, http.StatusUnprocessableEntity)
	x.do(http.MethodPost, id+"/status", treasurer, map[string]any{}, http.StatusUnprocessableEntity)
	x.do(http.MethodPost, id+"/convert", treasurer, nil, http.StatusConflict)
	x.do(http.MethodDelete, id, member, nil, http.StatusNotFound)
	x.do(http.MethodDelete, id, treasurer, nil, http.StatusNoContent)
	x.do(http.MethodGet, id, treasurer, nil, http.StatusNotFound)
	x.do(http.MethodGet, id+"/pdf", treasurer, nil, http.StatusNotFound)
}

func TestBankTransactionAPIRejections(t *testing.T) {
	x := newHarness(t)
	for _, tx := range []payment.Transaction{
		{ID: "t1", SiteID: "paris", AmountCents: 2800, Currency: "EUR", BookingDate: "2026-10-09"},
		{ID: "t2", SiteID: "paris", AmountCents: -500, Currency: "EUR", BookingDate: "2026-10-09"},
	} {
		if err := x.env.Payments.Ingest(context.Background(), tx); err != nil {
			t.Fatal(err)
		}
	}
	base := "/v1/finance/bank-transactions/"
	x.do(http.MethodPut, base+"t1/category", treasurer, map[string]any{}, http.StatusUnprocessableEntity)
	x.do(http.MethodPut, base+"t1/category", treasurer, map[string]any{"category": "nope"}, http.StatusUnprocessableEntity)
	x.do(http.MethodPut, base+"t1/category", member, map[string]any{"category": "sous-traitance"}, http.StatusForbidden)
	x.do(http.MethodPut, base+"t2/category", treasurer, map[string]any{"category": "sous-traitance"}, http.StatusNoContent)
	x.do(http.MethodPut, base+"nope/category", treasurer, map[string]any{"category": "sous-traitance"}, http.StatusNotFound)
	x.do(http.MethodPost, base+"t1/confirm", treasurer, map[string]any{"allocations": []any{}}, http.StatusUnprocessableEntity)
	x.do(http.MethodPost, base+"t2/ignore", treasurer, nil, http.StatusNoContent)
	x.do(http.MethodPost, base+"t2/ignore", treasurer, nil, http.StatusConflict)
	x.do(http.MethodPost, base+"nope/ignore", treasurer, nil, http.StatusNotFound)
}

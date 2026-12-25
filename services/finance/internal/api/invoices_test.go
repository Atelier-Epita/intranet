package api

import (
	"bytes"
	"net/http"
	"strings"
	"testing"

	"github.com/Atelier-Epita/intranet/pkg/authzclient"
)

func TestSettingsAndParties(t *testing.T) {
	x := newHarness(t)
	x.do(http.MethodGet, "/v1/finance/settings", "", nil, http.StatusUnauthorized)
	x.do(http.MethodGet, "/v1/finance/settings", member, nil, http.StatusForbidden) // project-scoped reader
	s := x.do(http.MethodGet, "/v1/finance/settings", treasurer, nil, http.StatusOK)
	if s["vat_number"] != "FR12123456789" {
		t.Fatalf("settings %v", s)
	}
	x.do(http.MethodPut, "/v1/finance/settings", member, map[string]any{"vat_number": "FR1"}, http.StatusForbidden)
	s = x.do(http.MethodPut, "/v1/finance/settings", treasurer, map[string]any{"vat_number": "FR12123456789", "payment_terms_days": 45}, http.StatusOK)
	if s["payment_terms_days"].(float64) != 45 {
		t.Fatalf("put %v", s)
	}
	x.do(http.MethodPut, "/v1/finance/settings", treasurer, map[string]any{"payment_terms_days": 90}, http.StatusUnprocessableEntity)
	x.authz.Grant(stranger, "settings.organization.update", authzclient.Scope{All: true})
	x.do(http.MethodGet, "/v1/finance/settings", stranger, nil, http.StatusOK)
	x.authz.Fail = true
	x.do(http.MethodGet, "/v1/finance/settings", treasurer, nil, http.StatusServiceUnavailable)
	x.authz.Fail = false

	id := x.customer()
	x.do(http.MethodGet, "/v1/finance/customers/"+id, member, nil, http.StatusForbidden)
	var page listPage[map[string]any]
	x.Expect(x.Call(http.MethodGet, "/v1/finance/customers?q=acm&kind=company", treasurer, nil), http.StatusOK, &page)
	if len(page.Items) != 1 {
		t.Fatalf("search %v", page.Items)
	}
	x.do(http.MethodPut, "/v1/finance/customers/"+id, treasurer, map[string]any{"kind": "public_body", "name": "Mairie"}, http.StatusOK)
	x.do(http.MethodDelete, "/v1/finance/customers/"+id, treasurer, nil, http.StatusNoContent)
	x.do(http.MethodGet, "/v1/finance/customers/"+id, treasurer, nil, http.StatusNotFound)
	x.do(http.MethodPost, "/v1/finance/suppliers", treasurer, map[string]any{"kind": "company", "name": "Bois"}, http.StatusCreated)
	x.do(http.MethodPost, "/v1/finance/suppliers", member, map[string]any{"kind": "company", "name": "Bois"}, http.StatusForbidden)
}

func TestInvoiceAPI(t *testing.T) {
	x := newHarness(t)
	x.authz.Grant(member, "finance.customer.read", authzclient.Scope{All: true})
	cust := x.customer()
	body := map[string]any{"site_id": "paris", "project_id": project, "customer_id": cust, "lines": lines()}
	// Project members draft invoices of their project, but cannot issue them.
	inv := x.do(http.MethodPost, "/v1/finance/invoices", member, body, http.StatusCreated)
	id := inv["id"].(string)
	x.do(http.MethodPost, "/v1/finance/invoices", member, map[string]any{"site_id": "paris", "lines": lines()}, http.StatusForbidden)
	x.do(http.MethodGet, "/v1/finance/invoices/"+id, stranger, nil, http.StatusNotFound)
	x.do(http.MethodPost, "/v1/finance/invoices/"+id+"/issue", member, x.reviewed("/v1/finance/invoices/"+id), http.StatusForbidden)
	w := x.Call(http.MethodGet, "/v1/finance/invoices/"+id+"/pdf", member, nil)
	if w.Code != http.StatusOK || !bytes.HasPrefix(w.Body.Bytes(), []byte("%PDF")) {
		t.Fatalf("preview %d", w.Code)
	}
	x.do(http.MethodGet, "/v1/finance/invoices/"+id+"/facturx.xml", member, nil, http.StatusConflict)
	x.do(http.MethodPatch, "/v1/finance/invoices/"+id, treasurer, map[string]any{"customer_id": cust, "project_id": project,
		"lines": lines(), "notes": "Merci"}, http.StatusOK)
	inv = x.do(http.MethodPost, "/v1/finance/invoices/"+id+"/issue", treasurer, x.reviewed("/v1/finance/invoices/"+id), http.StatusOK)
	if inv["number"] != "F-PARIS-2026-0001" || inv["status"] != "issued" {
		t.Fatalf("issued %v", inv)
	}
	x.do(http.MethodDelete, "/v1/finance/invoices/"+id, treasurer, nil, http.StatusConflict)
	var page listPage[map[string]any] // filters
	x.Expect(x.Call(http.MethodGet, "/v1/finance/invoices?status=draft,issued&q=acme&due_after=2026-01-01", member, nil), http.StatusOK, &page)
	if len(page.Items) != 1 {
		t.Fatalf("filtered %v", page.Items)
	}
	x.Expect(x.Call(http.MethodGet, "/v1/finance/invoices?overdue=true", treasurer, nil), http.StatusOK, &page)
	if len(page.Items) != 0 {
		t.Fatalf("overdue %v", page.Items)
	}
	x.do(http.MethodGet, "/v1/finance/invoices?due_before=2026-13-01", treasurer, nil, http.StatusUnprocessableEntity)
	x.do(http.MethodGet, "/v1/finance/invoices?q="+strings.Repeat("a", 101), treasurer, nil, http.StatusUnprocessableEntity)
	w = x.Call(http.MethodGet, "/v1/finance/invoices/"+id+"/pdf", member, nil)
	if w.Code != http.StatusOK || w.Header().Get("X-Content-SHA256") != inv["pdf"].(map[string]any)["sha256"] {
		t.Fatalf("issued pdf %d %s", w.Code, w.Header().Get("X-Content-SHA256"))
	}
	w = x.Call(http.MethodGet, "/v1/finance/invoices/"+id+"/facturx.xml", member, nil)
	if w.Code != http.StatusOK || !strings.Contains(w.Body.String(), "F-PARIS-2026-0001") {
		t.Fatalf("xml %d", w.Code)
	}
	x.do(http.MethodPost, "/v1/finance/invoices/"+id+"/archive", treasurer, nil, http.StatusOK)
	cn := x.do(http.MethodPost, "/v1/finance/invoices/"+id+"/credit-notes", treasurer, map[string]any{"reason": "Erreur"}, http.StatusCreated)
	x.do(http.MethodPost, "/v1/finance/invoices/"+cn["id"].(string)+"/issue", treasurer, x.reviewed("/v1/finance/invoices/"+cn["id"].(string)), http.StatusOK)
	page = listPage[map[string]any]{}
	x.Expect(x.Call(http.MethodGet, "/v1/finance/invoices?kind=credit_note", member, nil), http.StatusOK, &page)
	if len(page.Items) != 1 || page.Items[0]["number"] != "A-PARIS-2026-0001" {
		t.Fatalf("member list %v", page.Items)
	}
	x.Expect(x.Call(http.MethodGet, "/v1/finance/invoices", stranger, nil), http.StatusOK, &page)
	if len(page.Items) != 0 {
		t.Fatal("stranger sees invoices")
	}
	other := x.do(http.MethodPost, "/v1/finance/invoices", treasurer, map[string]any{"site_id": "paris", "lines": lines()}, http.StatusCreated)
	x.do(http.MethodDelete, "/v1/finance/invoices/"+other["id"].(string), treasurer, nil, http.StatusNoContent)
	x.do(http.MethodGet, "/v1/finance/invoices?limit=0", treasurer, nil, http.StatusBadRequest)
}

func TestQuoteAPI(t *testing.T) {
	x := newHarness(t)
	cust := x.customer()
	q := x.do(http.MethodPost, "/v1/finance/quotes", treasurer, map[string]any{"site_id": "paris", "project_id": project,
		"customer_id": cust, "lines": lines(), "valid_until": "2026-12-01"}, http.StatusCreated)
	id := q["id"].(string)
	x.do(http.MethodGet, "/v1/finance/quotes/"+id, member, nil, http.StatusOK)
	x.do(http.MethodPatch, "/v1/finance/quotes/"+id, member, map[string]any{"valid_until": "2026-12-01"}, http.StatusForbidden)
	x.do(http.MethodPatch, "/v1/finance/quotes/"+id, treasurer, map[string]any{"customer_id": cust, "project_id": project,
		"lines": lines(), "valid_until": "2026-12-02"}, http.StatusOK)
	w := x.Call(http.MethodGet, "/v1/finance/quotes/"+id+"/pdf", member, nil)
	if w.Code != http.StatusOK || w.Header().Get("Content-Type") != "application/pdf" {
		t.Fatalf("pdf %d", w.Code)
	}
	x.do(http.MethodPost, "/v1/finance/quotes/"+id+"/status", treasurer, map[string]any{"status": "sent"}, http.StatusOK)
	x.do(http.MethodPost, "/v1/finance/quotes/"+id+"/signature", treasurer, nil, http.StatusOK)
	x.sign("/v1/finance/quotes/" + id)
	out := x.do(http.MethodPost, "/v1/finance/quotes/"+id+"/convert", treasurer, nil, http.StatusCreated)
	if out["invoice"].(map[string]any)["quote_id"] != id {
		t.Fatalf("convert %v", out)
	}
	var page listPage[map[string]any]
	x.Expect(x.Call(http.MethodGet, "/v1/finance/quotes?status=signed", member, nil), http.StatusOK, &page)
	if len(page.Items) != 1 {
		t.Fatalf("list %v", page.Items)
	}
	d := x.do(http.MethodPost, "/v1/finance/quotes", treasurer, map[string]any{"site_id": "paris", "valid_until": "2026-12-01"}, http.StatusCreated)
	x.do(http.MethodDelete, "/v1/finance/quotes/"+d["id"].(string), treasurer, nil, http.StatusNoContent)
}

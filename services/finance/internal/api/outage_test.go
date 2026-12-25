package api

import (
	"context"
	"net/http"
	"net/http/httptest"
	"strings"
	"testing"

	"github.com/Atelier-Epita/intranet/services/finance/internal/afnor"
	"github.com/Atelier-Epita/intranet/services/finance/internal/einvoice"
	"github.com/Atelier-Epita/intranet/services/finance/internal/payment"
	"github.com/Atelier-Epita/intranet/services/finance/internal/testenv"
)

// sweep calls every public route as user on existing documents, with a payload valid for all.
func (x *harness) sweep(user string, check func(method, path string, w *httptest.ResponseRecorder), before func()) {
	x.t.Helper()
	id := func(kind, user string, body map[string]any) string {
		body["site_id"], body["project_id"] = "paris", project
		return x.do(http.MethodPost, "/v1/finance/"+kind, user, body, http.StatusCreated)["id"].(string)
	}
	cust := x.customer()
	supplier := x.do(http.MethodPost, "/v1/finance/suppliers", treasurer, map[string]any{"kind": "company", "name": "Bois"}, http.StatusCreated)
	inv := id("invoices", treasurer, map[string]any{"customer_id": cust, "lines": lines()})
	x.do(http.MethodPost, "/v1/finance/invoices/"+inv+"/issue", treasurer, x.reviewed("/v1/finance/invoices/"+inv), http.StatusOK)
	allocations := []map[string]any{{"kind": "invoice", "id": inv, "amount_cents": 1000}}
	pay := id("payments", treasurer, map[string]any{"date": "2026-10-07", "method": "transfer", "incoming": true, "amount_cents": 1000, "allocations": allocations})
	if err := x.env.Payments.Ingest(testenv.Service(), payment.Transaction{ID: "t1", SiteID: "paris", AmountCents: 1000, Currency: "EUR",
		BookingDate: "2026-10-09"}); err != nil {
		x.t.Fatal(err)
	}
	versions, err := x.env.Templates.List(testenv.Service(), "", 1)
	if err != nil {
		x.t.Fatal(err)
	}
	x.env.Platform.Receive(afnor.TypeSupplierInvoice, afnor.SyntaxCII, testenv.SupplierCII("S1"), nil)
	if _, err := x.env.EInvoicing.Run(testenv.Service()); err != nil {
		x.t.Fatal(err)
	}
	received, err := x.env.EInvoicing.List(testenv.Service(), einvoice.Filter{}, "", 1)
	if err != nil {
		x.t.Fatal(err)
	}
	docs := map[string]string{"received-invoices": received[0].ID, "quote-templates": versions[0].ID, "customers": cust, "suppliers": supplier["id"].(string), "invoices": inv, "payments": pay, "bank-transactions": "t1",
		"quotes":    id("quotes", treasurer, map[string]any{"valid_until": "2026-12-01", "lines": lines()}),
		"purchases": id("purchases", member, map[string]any{"title": "T", "lines": lines()}),
		"expenses":  id("expenses", member, map[string]any{"title": "T", "date": "2026-10-06", "category": "travel", "amount_cents": 1000}),
		"budgets":   id("budgets", treasurer, map[string]any{"name": "N", "fiscal_year": 2026, "amount_cents": 1000})}
	body := map[string]any{"site_id": "paris", "project_id": project, "customer_id": cust, "kind": "company", "name": "N",
		"title": "T", "subject": "S", "lines": lines(), "fiscal_year": 2026, "amount_cents": 1000, "date": "2026-10-07",
		"method": "transfer", "incoming": true, "category": "travel", "group": "g", "direction": "debit", "comment": "c",
		"allocations": allocations, "status": "sent", "valid_until": "2026-12-01", "number": "F-2024-0001", "issue_date": "2024-01-02",
		"reference": "R", "version": 1}
	before()
	for _, r := range x.routes {
		rest, ok := strings.CutPrefix(r.Path, "/v1/finance/")
		if !ok {
			continue
		}
		in := body
		switch {
		case r.Method == http.MethodGet || r.Method == http.MethodDelete:
			in = nil
		case strings.HasSuffix(r.Path, "/receive"):
			in = map[string]any{}
		case strings.HasSuffix(r.Path, "/answer"):
			in = map[string]any{"status": "approved"}
		case strings.HasPrefix(r.Path, "/v1/finance/received-invoices/"):
			in = map[string]any{"purchase_id": docs["purchases"]}
		case strings.HasSuffix(r.Path, "/category"):
			in = map[string]any{"category": "sous-traitance"}
		case strings.HasSuffix(r.Path, "/settings"):
			in = map[string]any{"payment_terms_days": 30}
		}
		kind, _, _ := strings.Cut(rest, "/")
		path := strings.Replace(r.Path, ":id", docs[kind], 1)
		check(r.Method, r.Path, x.Call(r.Method, path+"?site=paris&year=2026", user, in))
	}
}

func (x *harness) unavailable(method, path string, w *httptest.ResponseRecorder) {
	if w.Code != http.StatusServiceUnavailable {
		x.t.Errorf("%s %s: %d %s", method, path, w.Code, w.Body)
	}
}

func TestStoreOutageSweep(t *testing.T) {
	x := newHarness(t)
	x.sweep(treasurer, func(method, path string, w *httptest.ResponseRecorder) {
		if method == http.MethodPost && (path == "/v1/finance/quote-templates" || path == "/v1/finance/quote-templates/preview") {
			return // multipart bodies, refused before the store is read
		}
		x.unavailable(method, path, w)
	}, func() { _ = x.env.Store.Client.Disconnect(context.Background()) })
}

func TestAuthzOutageSweep(t *testing.T) {
	x := newHarness(t)
	x.sweep(treasurer, func(method, path string, w *httptest.ResponseRecorder) {
		if path == "/v1/finance/me/customers" { // needs no permission: only the caller's own (here none)
			if w.Code != http.StatusOK || w.Body.String() != `{"items":[]}` {
				t.Errorf("%s %s: %d %s", method, path, w.Code, w.Body)
			}
			return
		}
		x.unavailable(method, path, w)
	}, func() { x.authz.Fail = true })
}

// TestDeniedSweep: no route opens anything without a session or without permissions.
func TestDeniedSweep(t *testing.T) {
	x := newHarness(t)
	x.sweep("", func(method, path string, w *httptest.ResponseRecorder) {
		if w.Code != http.StatusUnauthorized {
			t.Errorf("anonymous %s %s: %d %s", method, path, w.Code, w.Body)
		}
	}, func() {})
	x = newHarness(t)
	x.sweep(stranger, func(method, path string, w *httptest.ResponseRecorder) {
		empty := method == http.MethodGet && w.Code == http.StatusOK && (w.Body.String() == "{}" || strings.HasPrefix(w.Body.String(), `{"items":[]`))
		if !empty && w.Code != http.StatusForbidden && w.Code != http.StatusNotFound {
			t.Errorf("stranger %s %s: %d %s", method, path, w.Code, w.Body)
		}
	}, func() {})
}

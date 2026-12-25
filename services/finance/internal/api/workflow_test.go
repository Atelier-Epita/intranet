package api

import (
	"context"
	"net/http"
	"strings"
	"testing"

	"github.com/Atelier-Epita/intranet/pkg/authzclient"
	"github.com/Atelier-Epita/intranet/services/finance/internal/payment"
)

func TestPaymentAPI(t *testing.T) {
	x := newHarness(t)
	cust := x.customer()
	inv := x.do(http.MethodPost, "/v1/finance/invoices", treasurer, map[string]any{"site_id": "paris", "customer_id": cust, "lines": lines()}, http.StatusCreated)
	id := inv["id"].(string)
	x.do(http.MethodPost, "/v1/finance/invoices/"+id+"/issue", treasurer, x.reviewed("/v1/finance/invoices/"+id), http.StatusOK) // 108.00 TTC
	pay := map[string]any{"site_id": "paris", "date": "2026-10-08", "method": "cheque", "incoming": true, "amount_cents": 8000,
		"allocations": []map[string]any{{"kind": "invoice", "id": id, "amount_cents": 8000}}}
	x.do(http.MethodPost, "/v1/finance/payments", member, pay, http.StatusForbidden)
	p := x.do(http.MethodPost, "/v1/finance/payments", treasurer, pay, http.StatusCreated)
	x.do(http.MethodGet, "/v1/finance/payments/"+p["id"].(string), treasurer, nil, http.StatusOK)
	x.do(http.MethodGet, "/v1/finance/payments/"+p["id"].(string), member, nil, http.StatusNotFound)
	x.do(http.MethodGet, "/v1/finance/payments", treasurer, nil, http.StatusUnprocessableEntity)
	var page listPage[map[string]any]
	x.Expect(x.Call(http.MethodGet, "/v1/finance/payments?site=paris&document="+id, treasurer, nil), http.StatusOK, &page)
	if len(page.Items) != 1 {
		t.Fatalf("payments %v", page.Items)
	}
	ctx := context.Background()
	for _, tx := range []payment.Transaction{
		{ID: "t1", SiteID: "paris", AmountCents: 2800, Currency: "EUR", BookingDate: "2026-10-09", Remittance: "F-PARIS-2026-0001"},
		{ID: "t2", SiteID: "paris", AmountCents: -500, Currency: "EUR", BookingDate: "2026-10-09"},
	} {
		if err := x.env.Payments.Ingest(ctx, tx); err != nil {
			t.Fatal(err)
		}
	}
	x.Expect(x.Call(http.MethodGet, "/v1/finance/bank-transactions?site=paris&status=suggested", treasurer, nil), http.StatusOK, &page)
	if len(page.Items) != 1 {
		t.Fatalf("transactions %v", page.Items)
	}
	x.do(http.MethodGet, "/v1/finance/bank-transactions?site=paris", member, nil, http.StatusForbidden)
	x.do(http.MethodGet, "/v1/finance/bank-transactions/t1", treasurer, nil, http.StatusOK)
	x.do(http.MethodPost, "/v1/finance/bank-transactions/t1/confirm", treasurer, map[string]any{}, http.StatusCreated)
	x.do(http.MethodPost, "/v1/finance/bank-transactions/t2/ignore", treasurer, nil, http.StatusNoContent)
	x.do(http.MethodGet, "/v1/finance/bank-transactions/nope", treasurer, nil, http.StatusNotFound)
	got := x.do(http.MethodGet, "/v1/finance/invoices/"+id, treasurer, nil, http.StatusOK)
	if got["status"] != "paid" {
		t.Fatalf("invoice %v", got["status"])
	}
	x.Expect(x.Call(http.MethodGet, "/v1/finance/payments?site=paris", member, nil), http.StatusOK, &page)
	if len(page.Items) != 0 {
		t.Fatalf("member sees site payments %v", page.Items)
	}
}

func TestProjectPayments(t *testing.T) {
	x := newHarness(t)
	x.authz.Grant(member, "finance.customer.read", authzclient.Scope{All: true})
	cust := x.customer()
	inv := x.do(http.MethodPost, "/v1/finance/invoices", member, map[string]any{"site_id": "paris", "project_id": project,
		"customer_id": cust, "lines": lines()}, http.StatusCreated)
	id := inv["id"].(string)
	x.do(http.MethodPost, "/v1/finance/invoices/"+id+"/issue", treasurer, x.reviewed("/v1/finance/invoices/"+id), http.StatusOK)
	pay := map[string]any{"site_id": "paris", "date": "2026-10-08", "method": "transfer", "incoming": true, "amount_cents": 1000,
		"allocations": []map[string]any{{"kind": "invoice", "id": id, "amount_cents": 1000}}}
	p := x.do(http.MethodPost, "/v1/finance/payments", treasurer, pay, http.StatusCreated)
	if p["project_id"] != project {
		t.Fatalf("payment project %v", p["project_id"])
	}
	x.do(http.MethodGet, "/v1/finance/payments/"+p["id"].(string), member, nil, http.StatusOK)
	x.do(http.MethodGet, "/v1/finance/payments/"+p["id"].(string), stranger, nil, http.StatusNotFound)
	var page listPage[map[string]any]
	x.Expect(x.Call(http.MethodGet, "/v1/finance/payments?site=paris", member, nil), http.StatusOK, &page)
	if len(page.Items) != 1 {
		t.Fatalf("member payments %v", page.Items)
	}
	x.do(http.MethodPost, "/v1/finance/payments", member, pay, http.StatusForbidden)
	x.authz.Fail = true
	x.do(http.MethodGet, "/v1/finance/payments?site=paris", member, nil, http.StatusServiceUnavailable)
}

func TestPurchaseAPI(t *testing.T) {
	x := newHarness(t)
	sup := x.do(http.MethodPost, "/v1/finance/suppliers", treasurer, map[string]any{"kind": "company", "name": "Bois"}, http.StatusCreated)
	body := map[string]any{"site_id": "paris", "project_id": project, "supplier_id": sup["id"], "title": "Planches",
		"lines": []map[string]any{{"description": "Planche", "quantity": 4000, "unit_price_cents": 1200, "vat_rate_bp": 2000, "item_id": project}}}
	x.do(http.MethodPost, "/v1/finance/purchases", stranger, body, http.StatusForbidden)
	p := x.do(http.MethodPost, "/v1/finance/purchases", member, body, http.StatusCreated)
	id := p["id"].(string)
	base := "/v1/finance/purchases/" + id
	x.do(http.MethodGet, base, stranger, nil, http.StatusNotFound)
	x.do(http.MethodPatch, base, member, body, http.StatusOK)
	x.do(http.MethodPost, base+"/approve", member, x.reviewed(base), http.StatusForbidden)
	x.do(http.MethodPost, base+"/approve", treasurer, x.reviewed(base), http.StatusOK)
	x.do(http.MethodPost, base+"/order", member, nil, http.StatusOK)
	x.do(http.MethodPost, base+"/receive", member, map[string]any{"lines": "x"}, http.StatusBadRequest)
	r := x.do(http.MethodPost, base+"/receive", member, map[string]any{"lines": []map[string]any{{"line_id": "1", "quantity_milli": 1500}}}, http.StatusOK)
	if r["status"] != "partially_received" {
		t.Fatalf("partial %v", r["status"])
	}
	x.do(http.MethodPost, base+"/receive", member, nil, http.StatusOK)
	x.do(http.MethodPost, base+"/invoice", member, map[string]any{"reference": "F1", "date": "2026-10-07"}, http.StatusForbidden)
	x.do(http.MethodPost, base+"/invoice", treasurer, map[string]any{"reference": "F1", "date": "2026-10-07"}, http.StatusOK)
	var page listPage[map[string]any]
	x.Expect(x.Call(http.MethodGet, "/v1/finance/purchases?mine=true", member, nil), http.StatusOK, &page)
	if len(page.Items) != 1 {
		t.Fatalf("mine %v", page.Items)
	}
	x.Expect(x.Call(http.MethodGet, "/v1/finance/purchases?status=invoiced", treasurer, nil), http.StatusOK, &page)
	if len(page.Items) != 1 {
		t.Fatalf("scoped %v", page.Items)
	}
	c := x.do(http.MethodPost, "/v1/finance/purchases", member, body, http.StatusCreated)
	x.do(http.MethodPost, "/v1/finance/purchases/"+c["id"].(string)+"/cancel", member, nil, http.StatusOK)
	// Files delegate: supplier documents.
	owner := "atl:finance:paris:purchase/" + id
	x.do(http.MethodPost, "/internal/v1/attachments/authorize", member, map[string]any{"owner": owner, "action": "read"}, http.StatusNoContent)
	x.do(http.MethodPost, "/internal/v1/attachments/authorize", member, map[string]any{"owner": owner, "action": "write"}, http.StatusForbidden) // booked
	x.do(http.MethodPost, "/internal/v1/attachments/authorize", stranger, map[string]any{"owner": owner, "action": "write"}, http.StatusForbidden)
	x.do(http.MethodPost, "/internal/v1/attachments/authorize", stranger, map[string]any{"owner": owner, "action": "read"}, http.StatusNotFound)
	x.do(http.MethodPost, "/internal/v1/attachments/authorize", member, map[string]any{"owner": "atl:finance:lyon:purchase/" + id, "action": "read"}, http.StatusNotFound)
	x.do(http.MethodPost, "/internal/v1/attachments/authorize", member, map[string]any{"owner": "atl:finance:paris:invoice/" + id, "action": "read"}, http.StatusNotFound)
}

func TestExpenseAPI(t *testing.T) {
	x := newHarness(t)
	body := map[string]any{"site_id": "paris", "title": "Taxi", "date": "2026-10-06", "category": "travel", "amount_cents": 2500, "vat_cents": 227}
	e := x.do(http.MethodPost, "/v1/finance/expenses", member, body, http.StatusCreated)
	base := "/v1/finance/expenses/" + e["id"].(string)
	owner := map[string]any{"owner": "atl:finance:paris:expense/" + e["id"].(string), "action": "write"}
	x.do(http.MethodPost, "/internal/v1/attachments/authorize", member, owner, http.StatusNoContent)
	x.do(http.MethodPost, "/internal/v1/attachments/authorize", stranger, owner, http.StatusForbidden)
	x.do(http.MethodGet, base, stranger, nil, http.StatusNotFound)
	x.do(http.MethodPatch, base, treasurer, body, http.StatusForbidden)
	x.do(http.MethodPatch, base, member, body, http.StatusOK)
	x.do(http.MethodPost, base+"/submit", member, nil, http.StatusOK)
	x.do(http.MethodPost, base+"/approve", member, x.reviewed(base), http.StatusForbidden)
	x.do(http.MethodPost, base+"/approve", treasurer, x.reviewed(base), http.StatusOK)
	x.do(http.MethodPost, "/internal/v1/attachments/authorize", member, owner, http.StatusForbidden)
	var page listPage[map[string]any]
	x.Expect(x.Call(http.MethodGet, "/v1/finance/expenses", member, nil), http.StatusOK, &page)
	if len(page.Items) != 1 {
		t.Fatalf("own claims %v", page.Items)
	}
	x.Expect(x.Call(http.MethodGet, "/v1/finance/expenses?status=approved", treasurer, nil), http.StatusOK, &page)
	if len(page.Items) != 1 {
		t.Fatalf("approver list %v", page.Items)
	}
	d := x.do(http.MethodPost, "/v1/finance/expenses", member, body, http.StatusCreated)
	x.do(http.MethodPost, "/v1/finance/expenses/"+d["id"].(string)+"/submit", member, nil, http.StatusOK)
	x.do(http.MethodPost, "/v1/finance/expenses/"+d["id"].(string)+"/refuse", treasurer, x.reviewed("/v1/finance/expenses/"+d["id"].(string)), http.StatusOK)
	x.do(http.MethodDelete, "/v1/finance/expenses/"+d["id"].(string), member, nil, http.StatusNoContent)
	x.do(http.MethodPost, "/v1/finance/expenses", stranger, body, http.StatusForbidden)
}

func TestBudgetsAndAccounting(t *testing.T) {
	x := newHarness(t)
	b := x.do(http.MethodPost, "/v1/finance/budgets", treasurer, map[string]any{"site_id": "paris", "project_id": project,
		"name": "Robot", "fiscal_year": 2026, "amount_cents": 50000}, http.StatusCreated)
	base := "/v1/finance/budgets/" + b["id"].(string)
	x.do(http.MethodPost, "/v1/finance/budgets", member, map[string]any{"site_id": "paris", "name": "x", "fiscal_year": 2026}, http.StatusForbidden)
	got := x.do(http.MethodGet, base, member, nil, http.StatusOK)
	if got["consumption"] == nil {
		t.Fatalf("budget %v", got)
	}
	x.do(http.MethodGet, base, stranger, nil, http.StatusNotFound)
	x.do(http.MethodPatch, base, member, map[string]any{"name": "y", "fiscal_year": 2026}, http.StatusForbidden)
	x.do(http.MethodPatch, base, treasurer, map[string]any{"name": "Robot 2", "fiscal_year": 2026, "amount_cents": 1}, http.StatusOK)
	var page listPage[map[string]any]
	x.Expect(x.Call(http.MethodGet, "/v1/finance/budgets?year=2026", member, nil), http.StatusOK, &page)
	if len(page.Items) != 1 {
		t.Fatalf("member budgets %v", page.Items)
	}
	x.do(http.MethodDelete, base, treasurer, nil, http.StatusNoContent)

	cust := x.customer()
	inv := x.do(http.MethodPost, "/v1/finance/invoices", treasurer, map[string]any{"site_id": "paris", "customer_id": cust, "lines": lines()}, http.StatusCreated)
	x.do(http.MethodPost, "/v1/finance/invoices/"+inv["id"].(string)+"/issue", treasurer, x.reviewed("/v1/finance/invoices/"+inv["id"].(string)), http.StatusOK)
	x.Expect(x.Call(http.MethodGet, "/v1/finance/journal?site=paris&year=2026&journal=VE", treasurer, nil), http.StatusOK, &page)
	if len(page.Items) != 1 {
		t.Fatalf("journal %v", page.Items)
	}
	x.do(http.MethodGet, "/v1/finance/journal?site=paris&year=2026", member, nil, http.StatusForbidden)
	x.do(http.MethodGet, "/v1/finance/journal?site=paris", treasurer, nil, http.StatusUnprocessableEntity)
	w := x.Call(http.MethodGet, "/v1/finance/exports/fec?site=paris&year=2026", treasurer, nil)
	if w.Code != http.StatusOK || !strings.Contains(w.Header().Get("Content-Disposition"), "123456789FEC20261231.txt") ||
		w.Header().Get("X-Entry-Count") != "1" || !strings.HasPrefix(w.Body.String(), "JournalCode\tJournalLib") {
		t.Fatalf("fec %d %v", w.Code, w.Header())
	}
	if len(x.env.Audits(t, "finance.export.run")) != 1 {
		t.Fatal("export not audited")
	}
	x.do(http.MethodGet, "/v1/finance/exports/fec?site=paris&year=2026", member, nil, http.StatusForbidden)
}

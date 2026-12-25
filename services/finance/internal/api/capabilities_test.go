package api

import (
	"context"
	"net/http"
	"testing"

	"github.com/Atelier-Epita/intranet/pkg/arn"
	"github.com/Atelier-Epita/intranet/pkg/authzclient"
	"github.com/Atelier-Epita/intranet/pkg/principal"
	"github.com/Atelier-Epita/intranet/pkg/problem"
	"github.com/Atelier-Epita/intranet/services/finance/internal/access"
	"github.com/Atelier-Epita/intranet/services/finance/internal/budget"
	"github.com/Atelier-Epita/intranet/services/finance/internal/testenv"
)

// caps returns the capabilities of a decoded document.
func caps(t *testing.T, doc map[string]any) map[string]bool {
	t.Helper()
	raw, ok := doc["capabilities"].(map[string]any)
	if !ok {
		t.Fatalf("no capabilities in %v", doc)
	}
	out := map[string]bool{}
	for k, v := range raw {
		out[k] = v.(bool)
	}
	return out
}

// expectCaps checks the listed capabilities (others are not checked).
func expectCaps(t *testing.T, name string, got map[string]bool, want map[string]bool) {
	t.Helper()
	for k, v := range want {
		if got[k] != v {
			t.Fatalf("%s: %s = %v, want %v (%v)", name, k, got[k], v, got)
		}
	}
}

func TestInvoiceAndQuoteCapabilities(t *testing.T) {
	x := newHarness(t)
	x.authz.Grant(member, "finance.customer.read", authzclient.Scope{All: true})
	cust := x.customer()
	inv := x.do(http.MethodPost, "/v1/finance/invoices", member, map[string]any{"site_id": "paris", "project_id": project,
		"customer_id": cust, "lines": lines()}, http.StatusCreated)
	expectCaps(t, "member draft", caps(t, inv), map[string]bool{"edit": false, "delete": false, "issue": false, "credit": false})
	base := "/v1/finance/invoices/" + inv["id"].(string)
	expectCaps(t, "treasurer draft", caps(t, x.do(http.MethodGet, base, treasurer, nil, http.StatusOK)),
		map[string]bool{"edit": true, "delete": true, "issue": true, "credit": false, "record_payment": false})
	issued := x.do(http.MethodPost, base+"/issue", treasurer, x.reviewed(base), http.StatusOK)
	expectCaps(t, "issued", caps(t, issued), map[string]bool{"edit": false, "issue": false, "credit": true, "record_payment": true, "archive": false})
	expectCaps(t, "member issued", caps(t, x.do(http.MethodGet, base, member, nil, http.StatusOK)),
		map[string]bool{"credit": true, "record_payment": false})
	before := x.authz.Batches
	var page listPage[map[string]any]
	x.Expect(x.Call(http.MethodGet, "/v1/finance/invoices", treasurer, nil), http.StatusOK, &page)
	if len(page.Items) != 1 || x.authz.Batches != before+1 {
		t.Fatalf("list caps: %d items, %d batches", len(page.Items), x.authz.Batches-before)
	}
	expectCaps(t, "listed", caps(t, page.Items[0]), map[string]bool{"credit": true})

	q := x.do(http.MethodPost, "/v1/finance/quotes", treasurer, map[string]any{"site_id": "paris", "project_id": project,
		"customer_id": cust, "valid_until": "2026-11-07", "lines": lines()}, http.StatusCreated)
	expectCaps(t, "quote draft", caps(t, q), map[string]bool{"edit": true, "delete": true, "change_status": true, "convert": false})
	qbase := "/v1/finance/quotes/" + q["id"].(string)
	expectCaps(t, "member quote", caps(t, x.do(http.MethodGet, qbase, member, nil, http.StatusOK)),
		map[string]bool{"edit": false, "change_status": false})
	x.do(http.MethodPost, qbase+"/status", treasurer, map[string]any{"status": "sent"}, http.StatusOK)
	x.do(http.MethodPost, qbase+"/signature", treasurer, nil, http.StatusOK)
	expectCaps(t, "signed", caps(t, x.sign(qbase)), map[string]bool{"edit": false, "change_status": false, "convert": true})
	conv := x.do(http.MethodPost, qbase+"/convert", treasurer, nil, http.StatusCreated)
	expectCaps(t, "converted quote", caps(t, conv["quote"].(map[string]any)), map[string]bool{"convert": false})
	expectCaps(t, "converted invoice", caps(t, conv["invoice"].(map[string]any)), map[string]bool{"issue": true})
	x.Expect(x.Call(http.MethodGet, "/v1/finance/quotes", treasurer, nil), http.StatusOK, &page)
	expectCaps(t, "listed quote", caps(t, page.Items[0]), map[string]bool{"convert": false})
}

func TestWorkflowCapabilities(t *testing.T) {
	x := newHarness(t)
	body := map[string]any{"site_id": "paris", "project_id": project, "title": "Planches",
		"lines": []map[string]any{{"description": "Planche", "quantity": 4000, "unit_price_cents": 1200, "vat_rate_bp": 2000}}}
	p := x.do(http.MethodPost, "/v1/finance/purchases", member, body, http.StatusCreated)
	expectCaps(t, "requester", caps(t, p), map[string]bool{"edit": true, "approve": false, "cancel": true, "receive": false})
	base := "/v1/finance/purchases/" + p["id"].(string)
	expectCaps(t, "approver", caps(t, x.do(http.MethodGet, base, treasurer, nil, http.StatusOK)), map[string]bool{"approve": true, "refuse": true})
	p = x.do(http.MethodPost, base+"/approve", treasurer, x.reviewed(base), http.StatusOK)
	expectCaps(t, "approved", caps(t, p), map[string]bool{"approve": false, "order": true, "receive": true, "cancel": true})
	p = x.do(http.MethodPost, base+"/receive", member, nil, http.StatusOK)
	expectCaps(t, "received by requester", caps(t, p), map[string]bool{"receive": false, "cancel": false, "attach_invoice": false})
	var page listPage[map[string]any]
	x.Expect(x.Call(http.MethodGet, "/v1/finance/purchases", treasurer, nil), http.StatusOK, &page)
	expectCaps(t, "listed purchase", caps(t, page.Items[0]), map[string]bool{"attach_invoice": true})

	exp := map[string]any{"site_id": "paris", "title": "Taxi", "date": "2026-10-06", "category": "travel", "amount_cents": 2500}
	e := x.do(http.MethodPost, "/v1/finance/expenses", member, exp, http.StatusCreated)
	expectCaps(t, "own draft", caps(t, e), map[string]bool{"edit": true, "delete": true, "submit": true, "approve": false})
	ebase := "/v1/finance/expenses/" + e["id"].(string)
	x.do(http.MethodPost, ebase+"/submit", member, nil, http.StatusOK)
	expectCaps(t, "approver claim", caps(t, x.do(http.MethodGet, ebase, treasurer, nil, http.StatusOK)),
		map[string]bool{"edit": false, "approve": true, "refuse": true, "record_payment": false})
	e = x.do(http.MethodPost, ebase+"/approve", treasurer, x.reviewed(ebase), http.StatusOK)
	expectCaps(t, "approved claim", caps(t, e), map[string]bool{"approve": false, "record_payment": true})
	own := x.do(http.MethodPost, "/v1/finance/expenses", treasurer, exp, http.StatusCreated)
	x.do(http.MethodPost, "/v1/finance/expenses/"+own["id"].(string)+"/submit", treasurer, nil, http.StatusOK)
	x.Expect(x.Call(http.MethodGet, "/v1/finance/expenses?mine=true", treasurer, nil), http.StatusOK, &page)
	expectCaps(t, "self approval", caps(t, page.Items[0]), map[string]bool{"approve": false, "edit": true})

	b := x.do(http.MethodPost, "/v1/finance/budgets", treasurer, map[string]any{"site_id": "paris", "project_id": project,
		"name": "Projet", "fiscal_year": 2026, "amount_cents": 100000}, http.StatusCreated)
	expectCaps(t, "budget", caps(t, b), map[string]bool{"edit": true, "delete": true})
	expectCaps(t, "member budget", caps(t, x.do(http.MethodGet, "/v1/finance/budgets/"+b["id"].(string), member, nil, http.StatusOK)),
		map[string]bool{"edit": false})
	x.Expect(x.Call(http.MethodGet, "/v1/finance/budgets", member, nil), http.StatusOK, &page)
	expectCaps(t, "listed budget", caps(t, page.Items[0]), map[string]bool{"delete": false})
}

// countingAuthz counts the calls reaching the authorizer behind the cache.
type countingAuthz struct {
	*testenv.Authz
	checks, batches int
	fail            bool
}

func (a *countingAuthz) Check(ctx context.Context, perm string, target arn.ARN, parents ...arn.ARN) error {
	a.checks++
	if a.fail {
		return problem.Unavailable("down")
	}
	return a.Authz.Check(ctx, perm, target, parents...)
}

func (a *countingAuthz) CheckMany(ctx context.Context, items []authzclient.Item) ([]error, error) {
	a.batches++
	if a.fail {
		return nil, problem.Unavailable("down")
	}
	return a.Authz.CheckMany(ctx, items)
}

func TestDecisionCache(t *testing.T) {
	inner := testenv.NewAuthz()
	inner.Grant(treasurer, access.BudgetManage, authzclient.Scope{Sites: []string{"paris"}})
	next := &countingAuthz{Authz: inner}
	d := &decisionCache{Authorizer: next, m: map[string]error{}}
	ctx := principal.WithContext(context.Background(), principal.Principal{ID: treasurer, Kind: principal.KindUser})
	target := access.ARN(access.TypeBudget, "paris", "b1")
	other := access.ARN(access.TypeBudget, "lyon", "b2")
	for range 2 {
		if d.Check(ctx, access.BudgetManage, target) != nil || d.Check(ctx, access.BudgetManage, other) == nil {
			t.Fatal("decisions")
		}
	}
	res, err := d.CheckMany(ctx, []authzclient.Item{{Permission: access.BudgetManage, Target: target},
		{Permission: access.BudgetManage, Target: access.ARN(access.TypeBudget, "paris", "b3")}})
	if err != nil || res[0] != nil || res[1] != nil || next.checks != 2 || next.batches != 1 {
		t.Fatalf("cache: %v %v checks %d batches %d", res, err, next.checks, next.batches)
	}
	if _, err := d.CheckMany(ctx, []authzclient.Item{{Permission: access.BudgetManage, Target: target}}); err != nil || next.batches != 1 {
		t.Fatal("cached batch reached authz")
	}
	next.fail = true
	fresh := access.ARN(access.TypeBudget, "paris", "b4")
	for range 2 {
		if d.Check(ctx, access.BudgetManage, fresh) == nil {
			t.Fatal("dependency error swallowed")
		}
	}
	if next.checks != 4 {
		t.Fatalf("dependency errors must not be cached (%d checks)", next.checks)
	}
	if _, err := d.CheckMany(ctx, []authzclient.Item{{Permission: access.BudgetManage, Target: fresh}}); err == nil {
		t.Fatal("batch error swallowed")
	}
	if s, err := d.Lookup(ctx, access.BudgetManage); err != nil || len(s.Sites) != 1 {
		t.Fatal("lookup")
	}
	// Capabilities count authz failures as denied.
	h := &Handler{Authz: next}
	bs := []budget.Budget{{ID: "b5", SiteID: "paris"}}
	withCaps(h, ctx, bs, budgetCaps)
	if bs[0].Capabilities["edit"] {
		t.Fatal("capability granted on authz failure")
	}
	if h.authz(ctx) != Authorizer(next) {
		t.Fatal("authorizer without cache")
	}
}

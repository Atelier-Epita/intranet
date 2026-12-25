package api

import (
	"context"
	"net/http"
	"testing"

	"github.com/Atelier-Epita/intranet/pkg/arn"
	"github.com/Atelier-Epita/intranet/pkg/authzclient"
	"github.com/Atelier-Epita/intranet/pkg/ids"
	"github.com/Atelier-Epita/intranet/pkg/problem"
	"github.com/Atelier-Epita/intranet/services/finance/internal/payment"
	"github.com/Atelier-Epita/intranet/services/finance/internal/testenv"
)

const service = "svc:finance"

// refused calls and checks the status and the problem code.
func (x *harness) refused(path, user string, body any, status int, code string) {
	x.t.Helper()
	var out map[string]any
	x.Expect(x.Call(http.MethodPost, path, user, body), status, &out)
	if out["code"] != code {
		x.t.Errorf("%s: %v, want %s", path, out, code)
	}
}

func (x *harness) purchase(user string, extra map[string]any) string {
	x.t.Helper()
	body := map[string]any{"site_id": "paris", "project_id": project, "title": "Planches", "lines": lines()}
	for k, v := range extra {
		body[k] = v
	}
	return "/v1/finance/purchases/" + x.do(http.MethodPost, "/v1/finance/purchases", user, body, http.StatusCreated)["id"].(string)
}

// TestDecisionsNeedTheReviewedVersion: a document changed after its review is neither approved, refused nor issued.
func TestDecisionsNeedTheReviewedVersion(t *testing.T) {
	x := newHarness(t)
	pBody := map[string]any{"site_id": "paris", "project_id": project, "title": "Planches", "lines": lines()}
	eBody := map[string]any{"site_id": "paris", "title": "Taxi", "date": "2026-10-06", "category": "travel", "amount_cents": 2500}
	iBody := map[string]any{"site_id": "paris", "customer_id": x.customer(), "lines": lines()}
	expense := "/v1/finance/expenses/" + x.do(http.MethodPost, "/v1/finance/expenses", member, eBody, http.StatusCreated)["id"].(string)
	x.do(http.MethodPost, expense+"/submit", member, nil, http.StatusOK)
	invoice := "/v1/finance/invoices/" + x.do(http.MethodPost, "/v1/finance/invoices", treasurer, iBody, http.StatusCreated)["id"].(string)
	purchase := x.purchase(member, nil)
	for _, tc := range []struct {
		base, editor string
		edit         map[string]any
		actions      []string
	}{
		{purchase, member, pBody, []string{"refuse", "approve"}},
		{expense, "", nil, []string{"refuse", "approve"}},
		{invoice, treasurer, iBody, []string{"issue"}},
	} {
		seen := x.reviewed(tc.base)
		if tc.edit != nil {
			x.do(http.MethodPatch, tc.base, tc.editor, tc.edit, http.StatusOK)
		} else {
			seen["version"] = seen["version"].(float64) - 1
		}
		for _, action := range tc.actions {
			x.do(http.MethodPost, tc.base+"/"+action, treasurer, map[string]any{}, http.StatusUnprocessableEntity)
			x.refused(tc.base+"/"+action, treasurer, seen, http.StatusConflict, "concurrent_modification")
		}
		x.do(http.MethodPost, tc.base+"/"+tc.actions[len(tc.actions)-1], treasurer, x.reviewed(tc.base), http.StatusOK)
	}
}

// TestNoPurchaseSelfApproval: neither the requester nor their API keys decide on a purchase.
func TestNoPurchaseSelfApproval(t *testing.T) {
	x := newHarness(t)
	const key = "ukey:" + treasurer
	for _, p := range []string{"finance.purchase.request", "finance.purchase.read", "finance.purchase.approve"} {
		x.authz.Grant(key, p, authzclient.Scope{Sites: []string{"paris"}})
	}
	for _, requester := range []string{treasurer, key} {
		base := x.purchase(requester, nil)
		for _, user := range []string{treasurer, key} {
			for _, action := range []string{"approve", "refuse"} {
				x.refused(base+"/"+action, user, x.reviewed(base), http.StatusForbidden, "self_approval")
			}
		}
		expectCaps(t, "own request", caps(t, x.do(http.MethodGet, base, treasurer, nil, http.StatusOK)), map[string]bool{"approve": false, "refuse": false})
	}
	base := x.purchase(member, nil)
	x.do(http.MethodPost, base+"/approve", key, x.reviewed(base), http.StatusOK)
}

// TestFilesOfFinalDocuments: the evidence of an issued invoice or a booked purchase can only be written by services.
func TestFilesOfFinalDocuments(t *testing.T) {
	x := newHarness(t)
	ask := func(owner, user, action, purpose string, status int) {
		t.Helper()
		body := map[string]any{"owner": owner, "action": action}
		if purpose != "" {
			body["file"] = map[string]any{"id": ids.New(), "purpose": purpose, "uploaded_by": user}
		}
		if w := x.Call(http.MethodPost, "/internal/v1/attachments/authorize", user, body); w.Code != status {
			t.Errorf("%s %s %q as %s: %d %s", action, owner, purpose, user, w.Code, w.Body)
		}
	}
	x.authz.Grant(service, "finance.invoice.update", authzclient.Scope{All: true})
	x.authz.Grant(service, "finance.purchase.approve", authzclient.Scope{All: true})
	id := x.do(http.MethodPost, "/v1/finance/invoices", treasurer, map[string]any{"site_id": "paris", "customer_id": x.customer(), "lines": lines()}, http.StatusCreated)["id"].(string)
	invoice := "atl:finance:paris:invoice/" + id
	ask(invoice, treasurer, "write", "", http.StatusNoContent)
	ask(invoice, treasurer, "delete", "photo", http.StatusNoContent)
	ask(invoice, treasurer, "remove", "photo", http.StatusUnprocessableEntity)
	x.do(http.MethodPost, "/v1/finance/invoices/"+id+"/issue", treasurer, x.reviewed("/v1/finance/invoices/"+id), http.StatusOK)

	sup := x.do(http.MethodPost, "/v1/finance/suppliers", treasurer, map[string]any{"kind": "company", "name": "Bois"}, http.StatusCreated)["id"]
	base := x.purchase(member, map[string]any{"supplier_id": sup})
	x.do(http.MethodPost, base+"/approve", treasurer, x.reviewed(base), http.StatusOK)
	x.do(http.MethodPost, base+"/order", member, nil, http.StatusOK)
	x.do(http.MethodPost, base+"/receive", member, nil, http.StatusOK)
	purchase := "atl:finance:paris:purchase/" + base[len("/v1/finance/purchases/"):]
	ask(purchase, treasurer, "write", "supplier_invoice", http.StatusNoContent)
	ask(purchase, member, "delete", "supplier_invoice", http.StatusNoContent)
	x.do(http.MethodPost, base+"/invoice", treasurer, map[string]any{"reference": "F1", "date": "2026-10-07"}, http.StatusOK)

	for owner, archive := range map[string]string{invoice: "invoice", purchase: "supplier_invoice"} {
		ask(owner, treasurer, "read", archive, http.StatusNoContent)
		ask(owner, treasurer, "delete", archive, http.StatusForbidden)
		ask(owner, treasurer, "delete", "photo", http.StatusForbidden)
		ask(owner, treasurer, "delete", "", http.StatusForbidden)
		ask(owner, treasurer, "write", archive, http.StatusForbidden)
		ask(owner, treasurer, "write", "", http.StatusForbidden) // the body without the file
		ask(owner, treasurer, "write", "photo", http.StatusNoContent)
		ask(owner, stranger, "write", "photo", http.StatusForbidden)
	}
	req := fileRequest{Purpose: "invoice"}
	req.Owner, req.Write = arn.New("finance", "paris", "invoice", id), true
	h := &Handler{Invoices: x.env.Invoices, Authz: allowAll{x.authz}}
	if err := h.authorizeAttachment(testenv.Service(), req); err != nil {
		t.Errorf("archive job: %v", err)
	}
	if err := h.authorizeAttachment(testenv.As(treasurer), req); err == nil {
		t.Error("user writes the archive")
	}
}

// allowAll grants everything, as authz does to services.
type allowAll struct{ *testenv.Authz }

func (allowAll) Check(context.Context, string, arn.ARN, ...arn.ARN) error { return nil }

// TestCustomerNeedsRead: naming a customer in a document, whose printout shows their identity, needs to read customers.
func TestCustomerNeedsRead(t *testing.T) {
	x := newHarness(t)
	cust := x.customer()
	mine := authzclient.Scope{Projects: []string{project}}
	for _, kind := range []string{"quotes", "invoices"} {
		for _, action := range []string{"read", "create", "update"} {
			x.authz.Grant(member, "finance."+kind[:len(kind)-1]+"."+action, mine)
		}
		body := func(customer string) map[string]any {
			return map[string]any{"site_id": "paris", "project_id": project, "customer_id": customer, "valid_until": "2026-12-31", "lines": lines()}
		}
		root := "/v1/finance/" + kind
		x.do(http.MethodPost, root, member, body(cust), http.StatusForbidden)
		x.do(http.MethodPost, root+"/preview", member, body(cust), http.StatusForbidden)
		own := root + "/" + x.do(http.MethodPost, root, member, body(""), http.StatusCreated)["id"].(string)
		x.do(http.MethodPatch, own, member, body(cust), http.StatusForbidden)
		theirs := root + "/" + x.do(http.MethodPost, root, treasurer, body(cust), http.StatusCreated)["id"].(string)
		x.do(http.MethodPatch, theirs, member, body(cust), http.StatusOK) // already named
	}
}

// TestRecordPaymentReconciles: recording a payment of a bank transaction needs the right to confirm it.
func TestRecordPaymentReconciles(t *testing.T) {
	x := newHarness(t)
	base := "/v1/finance/invoices/" + x.do(http.MethodPost, "/v1/finance/invoices", treasurer, map[string]any{"site_id": "paris", "customer_id": x.customer(), "lines": lines()}, http.StatusCreated)["id"].(string)
	x.do(http.MethodPost, base+"/issue", treasurer, x.reviewed(base), http.StatusOK)
	if err := x.env.Payments.Ingest(testenv.Service(), payment.Transaction{ID: "t1", AccountID: "a", SiteID: "paris", AmountCents: 1000, Currency: "EUR", BookingDate: "2026-10-09"}); err != nil {
		t.Fatal(err)
	}
	x.authz.Grant(member, "finance.payment.record", authzclient.Scope{Sites: []string{"paris"}})
	body := map[string]any{"site_id": "paris", "date": "2026-10-09", "method": "transfer", "incoming": true, "amount_cents": 1000, "bank_transaction_id": "t1",
		"allocations": []map[string]any{{"kind": "invoice", "id": base[len("/v1/finance/invoices/"):], "amount_cents": 1000}}}
	x.do(http.MethodPost, "/v1/finance/payments", member, body, http.StatusForbidden)
	x.do(http.MethodPost, "/v1/finance/payments", treasurer, body, http.StatusCreated)
	delete(body, "bank_transaction_id")
	x.do(http.MethodPost, "/v1/finance/payments", member, body, http.StatusCreated)
}

// TestBudgetOfDocument: a document is only charged to a live budget of its site, project and year that its author may read.
func TestBudgetOfDocument(t *testing.T) {
	x := newHarness(t)
	budget := func(site, project string, year int) string {
		return x.do(http.MethodPost, "/v1/finance/budgets", treasurer, map[string]any{"site_id": site, "project_id": project, "name": "B", "fiscal_year": year, "amount_cents": 1000},
			http.StatusCreated)["id"].(string)
	}
	x.authz.Grant(treasurer, "finance.budget.manage", authzclient.Scope{All: true})
	good := budget("paris", project, 2026)
	bad := map[string]string{"unknown": ids.New(), "site": budget("lyon", "", 2026), "project": budget("paris", ids.New(), 2026),
		"year": budget("paris", project, 2025), "unreadable": budget("paris", "", 2026)}
	path := x.purchase(member, map[string]any{"budget_id": good})
	pBody := map[string]any{"site_id": "paris", "project_id": project, "title": "Planches", "lines": lines()}
	eBody := map[string]any{"site_id": "paris", "project_id": project, "title": "Taxi", "date": "2026-10-06", "category": "travel", "amount_cents": 2500}
	x.authz.Grant(member, "finance.expense.submit", authzclient.Scope{Sites: []string{"paris"}})
	for name, id := range bad {
		pBody["budget_id"], eBody["budget_id"] = id, id
		for _, call := range []struct {
			method, path string
			body         any
		}{{http.MethodPost, "/v1/finance/purchases", pBody}, {http.MethodPatch, path, pBody}, {http.MethodPost, "/v1/finance/expenses", eBody}} {
			if w := x.Call(call.method, call.path, member, call.body); w.Code != http.StatusUnprocessableEntity {
				t.Errorf("%s: %s %s: %d %s", name, call.method, call.path, w.Code, w.Body)
			}
		}
	}
	// A budget kept unchanged is not checked again.
	x.do(http.MethodDelete, "/v1/finance/budgets/"+good, treasurer, nil, http.StatusNoContent)
	pBody["budget_id"] = good
	x.do(http.MethodPatch, path, member, pBody, http.StatusOK)
}

// TestCloseFiscalYear: closing needs its own permission, is audited and refuses every later entry of the year.
func TestCloseFiscalYear(t *testing.T) {
	x := newHarness(t)
	const path = "/v1/finance/journal/closing"
	x.refused(path+"?site=paris&year=2026", treasurer, nil, http.StatusConflict, "fiscal_year_not_ended")
	if c := x.do(http.MethodGet, path+"?site=paris&year=2025", treasurer, nil, http.StatusOK); c["closable"] != true || c["end_date"] != "2025-12-31" {
		t.Fatalf("closable %v", c)
	}
	x.do(http.MethodPost, path+"?site=paris&year=2025", member, nil, http.StatusForbidden)
	if c := x.do(http.MethodPost, path+"?site=paris&year=2025", treasurer, nil, http.StatusOK); c["closed_at"] == nil || c["closed_by"] != treasurer {
		t.Fatalf("closed %v", c)
	}
	x.refused(path+"?site=paris&year=2025", treasurer, nil, http.StatusConflict, "fiscal_year_closed")
	if len(x.env.Audits(t, "finance.journal.close")) != 1 {
		t.Fatal("closing not audited")
	}
	base := "/v1/finance/invoices/" + x.do(http.MethodPost, "/v1/finance/invoices", treasurer, map[string]any{"site_id": "paris", "customer_id": x.customer(), "lines": lines()}, http.StatusCreated)["id"].(string)
	x.do(http.MethodPost, base+"/issue", treasurer, x.reviewed(base), http.StatusOK)
	pay := map[string]any{"site_id": "paris", "date": "2025-12-30", "method": "transfer", "incoming": true, "amount_cents": 1000,
		"allocations": []map[string]any{{"kind": "invoice", "id": base[len("/v1/finance/invoices/"):], "amount_cents": 1000}}}
	x.refused("/v1/finance/payments", treasurer, pay, http.StatusConflict, "fiscal_year_closed")
	pay["date"] = "2026-01-02"
	x.do(http.MethodPost, "/v1/finance/payments", treasurer, pay, http.StatusCreated)
	if w := x.Call(http.MethodPut, "/v1/finance/settings", treasurer, map[string]any{"payment_terms_days": 30, "fiscal_year_start_month": 9}); w.Code != http.StatusConflict {
		t.Fatalf("first month moved: %d %s", w.Code, w.Body)
	}
}

// TestBankDetailsReadsAudited: the settings (IBAN) and the cash flow leave an audit record.
func TestBankDetailsReadsAudited(t *testing.T) {
	x := newHarness(t)
	x.authz.Grant(treasurer, "finance.account.read", authzclient.Scope{All: true})
	x.do(http.MethodGet, "/v1/finance/settings", treasurer, nil, http.StatusOK)
	x.do(http.MethodGet, "/v1/finance/summary/charts?site=paris", treasurer, nil, http.StatusOK)
	for _, action := range []string{"finance.settings.read", "finance.cashflow.read"} {
		if n := len(x.env.Audits(t, action)); n != 1 {
			t.Errorf("%s: %d records", action, n)
		}
	}
}

// stepUp asks for a step-up on the template permission, as authz does.
type stepUp struct{ *testenv.Authz }

func (a stepUp) Check(ctx context.Context, perm string, target arn.ARN, parents ...arn.ARN) error {
	if err := a.Authz.Check(ctx, perm, target, parents...); err != nil || perm != "finance.template.manage" {
		return err
	}
	return problem.Forbidden("step-up").WithCode("step_up_required")
}

// TestTemplateChangesNeedStepUp: publishing or restoring a template, which can show other bank details, asks for a
// step-up; reading and previewing do not.
func TestTemplateChangesNeedStepUp(t *testing.T) {
	x := newHarness(t)
	x.serve(stepUp{x.authz})
	versions, err := x.env.Templates.List(testenv.Service(), "", 1)
	if err != nil {
		t.Fatal(err)
	}
	const root = "/v1/finance/quote-templates"
	x.refused(root, treasurer, nil, http.StatusForbidden, "step_up_required")
	x.refused(root+"/"+versions[0].ID+"/restore", treasurer, nil, http.StatusForbidden, "step_up_required")
	x.do(http.MethodGet, root, treasurer, nil, http.StatusOK)
	x.do(http.MethodGet, root, member, nil, http.StatusForbidden)
	if w := x.Call(http.MethodGet, root+"/"+versions[0].ID+"/archive", treasurer, nil); w.Code != http.StatusOK {
		t.Errorf("archive: %d %s", w.Code, w.Body)
	}
}

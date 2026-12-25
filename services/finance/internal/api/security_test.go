package api

import (
	"context"
	"net/http"
	"testing"

	"go.mongodb.org/mongo-driver/v2/bson"

	"github.com/Atelier-Epita/intranet/pkg/audit"
	"github.com/Atelier-Epita/intranet/pkg/authzclient"
	"github.com/Atelier-Epita/intranet/pkg/outbox"
	"github.com/Atelier-Epita/intranet/services/finance/internal/access"
	"github.com/Atelier-Epita/intranet/services/finance/internal/payment"
	"github.com/Atelier-Epita/intranet/services/finance/internal/testenv"
)

// TestMoveChecksTheNewProject: updating a document of a project cannot place it in a project, or
// at the site level, where the caller lacks the permission.
func TestMoveChecksTheNewProject(t *testing.T) {
	const other = "01J9ZQ3V5W6X7Y8Z9A0B1C2D3F"
	x := newHarness(t)
	for _, c := range []struct {
		kind, perm string
		body       map[string]any
	}{
		{"quotes", access.QuoteUpdate, map[string]any{"valid_until": "2026-12-01"}},
		{"invoices", access.InvoiceUpdate, map[string]any{}},
		{"purchases", access.PurchaseRequest, map[string]any{"title": "Planches", "lines": lines()}},
		{"expenses", access.ExpenseSubmit, map[string]any{"title": "Taxi", "date": "2026-10-06", "category": "travel", "amount_cents": 2500}},
	} {
		owner := treasurer
		if c.kind == "purchases" || c.kind == "expenses" {
			owner = member
		}
		x.authz.Grant(member, c.perm, authzclient.Scope{Projects: []string{project}})
		c.body["site_id"], c.body["project_id"] = "paris", project
		path := "/v1/finance/" + c.kind + "/" + x.do(http.MethodPost, "/v1/finance/"+c.kind, owner, c.body, http.StatusCreated)["id"].(string)
		move := func(to string, status int, in string) {
			t.Helper()
			c.body["project_id"] = to
			if w := x.Call(http.MethodPatch, path, member, c.body); w.Code != status {
				t.Errorf("%s to %q: %d %s", c.kind, to, w.Code, w.Body)
			}
			if got := x.do(http.MethodGet, path, treasurer, nil, http.StatusOK)["project_id"]; got != in {
				t.Errorf("%s to %q: now in %v", c.kind, to, got)
			}
		}
		move(other, http.StatusForbidden, project)
		move("", http.StatusForbidden, project)
		move("bad", http.StatusUnprocessableEntity, project)
		x.authz.Grant(member, c.perm, authzclient.Scope{Projects: []string{project, other}})
		move(other, http.StatusOK, other)
	}
}

// TestSensitiveReadsAreAudited: reading the journal, payments and bank transactions leaves a record
// with identifiers only, and is refused when it cannot be recorded.
func TestSensitiveReadsAreAudited(t *testing.T) {
	x := newHarness(t)
	inv := x.do(http.MethodPost, "/v1/finance/invoices", treasurer, map[string]any{"site_id": "paris", "customer_id": x.customer(), "lines": lines()}, http.StatusCreated)["id"].(string)
	x.do(http.MethodPost, "/v1/finance/invoices/"+inv+"/issue", treasurer, x.reviewed("/v1/finance/invoices/"+inv), http.StatusOK)
	pay := x.do(http.MethodPost, "/v1/finance/payments", treasurer, map[string]any{"site_id": "paris", "date": "2026-10-08", "method": "cheque",
		"incoming": true, "amount_cents": 8000, "allocations": []map[string]any{{"kind": "invoice", "id": inv, "amount_cents": 8000}}}, http.StatusCreated)["id"].(string)
	if err := x.env.Payments.Ingest(testenv.Service(), payment.Transaction{ID: "t1", AccountID: "acc1", SiteID: "paris", AmountCents: 2800,
		Currency: "EUR", BookingDate: "2026-10-09", Counterparty: "Jean Dupont"}); err != nil {
		t.Fatal(err)
	}
	reads := []struct{ action, path, resource, ref, id string }{
		{"finance.journal.list", "/journal?site=paris&year=2026", "atl:finance:paris:journal/*", "fiscal_year", "2026"},
		{"finance.payment.list", "/payments?site=paris&document=" + inv, "atl:finance:paris:payment/*", "document", inv},
		{"finance.payment.read", "/payments/" + pay, "atl:finance:paris:payment/" + pay, "", ""},
		{"finance.transaction.list", "/bank-transactions?site=paris", "atl:finance:paris:transaction/*", "", ""},
		{"finance.transaction.read", "/bank-transactions/t1", "atl:finance:paris:account/acc1", "transaction", "t1"},
	}
	for _, r := range reads {
		before := len(x.env.Audits(t, r.action))
		x.do(http.MethodGet, "/v1/finance"+r.path, treasurer, nil, http.StatusOK)
		recs := x.env.Audits(t, r.action)
		if len(recs) != before+1 {
			t.Errorf("%s: %d records", r.action, len(recs)-before)
			continue
		}
		if rec := recs[before]; rec.Resource != r.resource || rec.Refs[r.ref] != r.id {
			t.Errorf("%s: %+v", r.action, rec)
		}
	}
	// Free text of the query is not copied to the records.
	x.do(http.MethodGet, "/v1/finance/payments?site=Jean+Dupont&document=Jean+Dupont", treasurer, nil, http.StatusOK)
	recs := x.env.Audits(t, "finance.payment.list")
	if rec := recs[len(recs)-1]; rec.Resource != "atl:finance:*:payment/*" || len(rec.Refs) != 0 {
		t.Errorf("free text recorded: %+v", rec)
	}

	if err := x.env.DB.RunCommand(context.Background(), bson.D{{Key: "collMod", Value: outbox.Collection},
		{Key: "validator", Value: bson.M{"topic": bson.M{"$ne": audit.Topic}}}}).Err(); err != nil {
		t.Fatal(err)
	}
	for _, r := range reads {
		x.do(http.MethodGet, "/v1/finance"+r.path, treasurer, nil, http.StatusServiceUnavailable)
	}
}

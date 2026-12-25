package api

import (
	"net/http"
	"testing"

	"github.com/gin-gonic/gin"

	"github.com/Atelier-Epita/intranet/pkg/authzclient"
	"github.com/Atelier-Epita/intranet/pkg/pagination"
	"github.com/Atelier-Epita/intranet/pkg/testkit"
	"github.com/Atelier-Epita/intranet/services/finance/internal/testenv"
)

const (
	treasurer = testenv.Treasurer
	member    = testenv.Member
	stranger  = testenv.Stranger
	project   = "01J9ZQ3V5W6X7Y8Z9A0B1C2D3E"
)

type harness struct {
	*testkit.API
	t      *testing.T
	env    *testenv.Env
	authz  *testenv.Authz
	routes gin.RoutesInfo
}

// newHarness grants the treasurer every finance permission on site paris; the member may
// request purchases, submit expenses and read the documents and payments of project.
func newHarness(t *testing.T) *harness {
	t.Helper()
	env := testenv.New(t)
	x := &harness{t: t, env: env, authz: testenv.NewAuthz()}
	everywhere, paris := authzclient.Scope{All: true}, authzclient.Scope{Sites: []string{"paris"}}
	for _, p := range []string{"finance.customer.read", "finance.customer.create", "finance.customer.update", "finance.customer.delete",
		"finance.supplier.read", "finance.supplier.create", "finance.supplier.update", "finance.supplier.delete", "settings.organization.update", "finance.template.manage",
		"finance.received_invoice.read", "finance.received_invoice.process"} {
		x.authz.Grant(treasurer, p, everywhere)
	}
	for _, p := range []string{"finance.quote.read", "finance.quote.create", "finance.quote.update", "finance.quote.delete",
		"finance.invoice.read", "finance.invoice.create", "finance.invoice.update", "finance.invoice.delete",
		"finance.invoice.issue", "finance.invoice.import", "finance.payment.read", "finance.payment.record", "finance.payment.import", "finance.payment.confirm",
		"finance.purchase.read", "finance.purchase.request", "finance.purchase.approve",
		"finance.expense.submit", "finance.expense.approve", "finance.budget.manage", "finance.export.run", "finance.journal.close"} {
		x.authz.Grant(treasurer, p, paris)
	}
	for _, p := range []string{"finance.quote.read", "finance.invoice.read", "finance.invoice.create", "finance.payment.read",
		"finance.purchase.read", "finance.purchase.request"} {
		x.authz.Grant(member, p, authzclient.Scope{Projects: []string{project}})
	}
	x.authz.Grant(member, "finance.expense.submit", paris)
	x.serve(x.authz)
	return x
}

// serve mounts the routes checked with authz.
func (x *harness) serve(authz Authorizer) {
	x.t.Helper()
	env := x.env
	x.API = testkit.NewAPI(x.t, func(r gin.IRouter) {
		(&Handler{Store: env.Store, Settings: env.Settings, Customers: env.Customers, Suppliers: env.Suppliers, Quotes: env.Quotes, Templates: env.Templates,
			Invoices: env.Invoices, Payments: env.Payments, Purchases: env.Purchases, Expenses: env.Expenses, Budgets: env.Budgets,
			Categories: env.Categories, EInvoicing: env.EInvoicing, Authz: authz}).Register(r)
		x.routes = r.(*gin.Engine).Routes()
	})
}

// do calls and checks the status, returning the decoded JSON object.
func (x *harness) do(method, path, user string, body any, status int) map[string]any {
	x.t.Helper()
	w := x.Call(method, path, user, body)
	if w.Header().Get("Content-Type") != "application/json; charset=utf-8" {
		x.Expect(w, status, nil)
		return nil
	}
	var out map[string]any
	x.Expect(w, status, &out)
	return out
}

// reviewed returns the body deciding on the current version of the document at path.
func (x *harness) reviewed(path string) map[string]any {
	x.t.Helper()
	return map[string]any{"version": x.do(http.MethodGet, path, treasurer, nil, http.StatusOK)["version"], "comment": "ok"}
}

type listPage[T any] = pagination.Page[T]

func lines() []map[string]any {
	return []map[string]any{{"description": "Découpe", "quantity": 2000, "unit_price_cents": 4500, "vat_rate_bp": 2000}}
}

// customer creates a company customer through the API.
func (x *harness) customer() string {
	x.t.Helper()
	out := x.do(http.MethodPost, "/v1/finance/customers", treasurer, map[string]any{"kind": "company", "name": "ACME",
		"siret": "98765432100018", "address": map[string]any{"line1": "1 rue", "postal_code": "75001", "city": "Paris"}}, http.StatusCreated)
	return out["id"].(string)
}

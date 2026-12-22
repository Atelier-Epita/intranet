package api

import (
	"bytes"
	"encoding/json"
	"io"
	"net/http"
	"net/http/httptest"
	"strings"
	"testing"

	"github.com/gin-gonic/gin"

	"github.com/Atelier-Epita/intranet/pkg/authzclient"
	"github.com/Atelier-Epita/intranet/pkg/config"
	"github.com/Atelier-Epita/intranet/pkg/httpx"
	"github.com/Atelier-Epita/intranet/pkg/principal"
	"github.com/Atelier-Epita/intranet/services/finance/internal/testenv"
)

const (
	treasurer = testenv.Treasurer
	member    = testenv.Member
	stranger  = testenv.Stranger
	project   = "01J9ZQ3V5W6X7Y8Z9A0B1C2D3E"
)

type harness struct {
	t     *testing.T
	env   *testenv.Env
	authz *testenv.Authz
	srv   http.Handler
}

// newHarness grants the treasurer every finance permission on site paris; the member may
// request purchases, submit expenses and read the documents and payments of project.
func newHarness(t *testing.T) *harness {
	t.Helper()
	env := testenv.New(t)
	x := &harness{t: t, env: env, authz: testenv.NewAuthz()}
	all := authzclient.Scope{Sites: []string{"paris"}}
	for _, p := range []string{"finance.customer.read", "finance.customer.create", "finance.customer.update", "finance.customer.delete",
		"finance.supplier.read", "finance.supplier.create", "finance.quote.read", "finance.quote.create", "finance.quote.update",
		"finance.quote.delete", "finance.invoice.read", "finance.invoice.create", "finance.invoice.update", "finance.invoice.delete",
		"finance.invoice.issue", "finance.invoice.import", "finance.payment.read", "finance.payment.record", "finance.payment.confirm", "finance.purchase.read", "finance.purchase.request", "finance.purchase.approve",
		"finance.expense.submit", "finance.expense.approve", "finance.budget.manage", "finance.export.run", "settings.organization.update"} {
		scope := all
		if p == "finance.customer.read" || p == "finance.customer.create" || p == "finance.customer.update" ||
			p == "finance.customer.delete" || p == "finance.supplier.read" || p == "finance.supplier.create" || p == "settings.organization.update" {
			scope = authzclient.Scope{All: true}
		}
		x.authz.Grant(treasurer, p, scope)
	}
	proj := authzclient.Scope{Projects: []string{project}}
	for _, p := range []string{"finance.quote.read", "finance.invoice.read", "finance.invoice.create", "finance.payment.read", "finance.purchase.read", "finance.purchase.request"} {
		x.authz.Grant(member, p, proj)
	}
	x.authz.Grant(member, "finance.expense.submit", all)
	s := httpx.New(config.Common{Service: "finance", Env: config.EnvTest}, testenv.Logger())
	s.Engine.Use(func(c *gin.Context) {
		p := principal.Anonymous("", "")
		if u := c.GetHeader("X-Test-User"); u != "" {
			p = principal.Principal{ID: u, Kind: principal.KindUser}
			if owner, ok := strings.CutPrefix(u, "ukey:"); ok {
				p = principal.Principal{ID: u, Kind: principal.KindAPIKey, OwnerKind: principal.OwnerUser, OwnerID: owner}
			}
		}
		c.Request = c.Request.WithContext(principal.WithToken(principal.WithContext(c.Request.Context(), p), "token"))
	})
	(&Handler{Store: env.Store, Settings: env.Settings, Customers: env.Customers, Suppliers: env.Suppliers, Quotes: env.Quotes,
		Invoices: env.Invoices, Payments: env.Payments, Purchases: env.Purchases, Expenses: env.Expenses, Budgets: env.Budgets,
		Categories: env.Categories, Authz: x.authz}).Register(s.Engine)
	x.srv = s.Engine
	return x
}

// call performs a request as user ("" for anonymous).
func (x *harness) call(method, path, user string, body any) *httptest.ResponseRecorder {
	x.t.Helper()
	var r io.Reader
	if body != nil {
		b, _ := json.Marshal(body)
		r = bytes.NewReader(b)
	}
	req := httptest.NewRequest(method, path, r)
	req.Header.Set("Content-Type", "application/json")
	if user != "" {
		req.Header.Set("X-Test-User", user)
	}
	w := httptest.NewRecorder()
	x.srv.ServeHTTP(w, req)
	return w
}

// expect fails unless the response has the given status, and decodes the body into out.
func (x *harness) expect(w *httptest.ResponseRecorder, status int, out any) {
	x.t.Helper()
	if w.Code != status {
		x.t.Fatalf("status %d, want %d: %s", w.Code, status, w.Body)
	}
	if out != nil {
		if err := json.Unmarshal(w.Body.Bytes(), out); err != nil {
			x.t.Fatal(err)
		}
	}
}

// do calls and expects in one step, returning the decoded JSON object.
func (x *harness) do(method, path, user string, body any, status int) map[string]any {
	x.t.Helper()
	var out map[string]any
	w := x.call(method, path, user, body)
	if w.Header().Get("Content-Type") == "application/json; charset=utf-8" {
		x.expect(w, status, &out)
	} else {
		x.expect(w, status, nil)
	}
	return out
}

type listPage[T any] struct {
	Items      []T    `json:"items"`
	NextCursor string `json:"next_cursor"`
}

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

package clients_test

import (
	"context"
	"encoding/json"
	"net/http"
	"net/http/httptest"
	"reflect"
	"testing"

	"github.com/Atelier-Epita/intranet/pkg/principal"
	"github.com/Atelier-Epita/intranet/pkg/problem"
	"github.com/Atelier-Epita/intranet/pkg/testkit"
	"github.com/Atelier-Epita/intranet/services/sales/internal/clients"
	"github.com/Atelier-Epita/intranet/services/sales/internal/order"
	"github.com/Atelier-Epita/intranet/services/sales/internal/production"
	"github.com/Atelier-Epita/intranet/services/sales/internal/purchasing"
	"github.com/Atelier-Epita/intranet/services/sales/internal/stock"
)

// peer answers every request with status and body, and records the last one.
type peer struct {
	*httptest.Server
	status  int
	body    string
	request string
	header  http.Header
	sent    map[string]any
}

func newPeer(t *testing.T, status int, body string) *peer {
	t.Helper()
	p := &peer{status: status, body: body}
	p.Server = httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		p.request, p.header, p.sent = r.Method+" "+r.URL.EscapedPath(), r.Header, nil
		_ = json.NewDecoder(r.Body).Decode(&p.sent)
		w.WriteHeader(p.status)
		_, _ = w.Write([]byte(p.body))
	}))
	t.Cleanup(p.Close)
	return p
}

func caller() context.Context { return principal.WithToken(testkit.As("u"), "tok") }

// check verifies the last request, sent for the caller with the given body fields.
func (p *peer) check(t *testing.T, err error, request string, sent map[string]any) {
	t.Helper()
	if err != nil || p.request != request || p.header.Get(principal.Header) != "tok" || p.header.Get("X-Request-Id") != "req-1" {
		t.Fatalf("%v: %s %v, want %s", err, p.request, p.header, request)
	}
	for k, v := range sent {
		if !reflect.DeepEqual(p.sent[k], v) {
			t.Errorf("%s: sent %s = %v, want %v", request, k, p.sent[k], v)
		}
	}
}

func TestFinance(t *testing.T) {
	p := newPeer(t, http.StatusCreated, `{"id":"q1","number":"D-1","title":"Tissu","status":"draft","totals":{"net_cents":1000,"gross_cents":1200}}`)
	f := clients.NewFinance(p.URL + "/")
	in := order.DocInput{SiteID: "paris", OrderID: "o1", Lines: []order.FinanceLine{{Kind: order.AdjustmentKind, Description: "Remise", Quantity: -1000}}}
	want := order.Doc{ID: "q1", Number: "D-1", Status: "draft", GrossCents: 1200}
	doc, err := f.CreateQuote(caller(), in)
	p.check(t, err, "POST /v1/finance/quotes", map[string]any{"order_id": "o1", "site_id": "paris"})
	if lines, _ := p.sent["lines"].([]any); doc != want || len(lines) != 1 || lines[0].(map[string]any)["kind"] != "adjustment" {
		t.Fatalf("quote %+v, sent %v", doc, p.sent)
	}
	doc, err = f.CreateInvoice(caller(), in)
	p.check(t, err, "POST /v1/finance/invoices", nil)
	if doc != want {
		t.Fatalf("invoice %+v", doc)
	}
	info, err := f.Purchase(caller(), "a/b")
	p.check(t, err, "GET /v1/finance/purchases/a%2Fb", nil)
	if info != (purchasing.PurchaseInfo{ID: "q1", Title: "Tissu", Status: "draft", NetCents: 1000}) {
		t.Fatalf("purchase %+v", info)
	}
	p.check(t, f.CheckCustomer(caller(), "c1"), "GET /v1/finance/customers/c1", nil)
	p.status = http.StatusNotFound
	if err := f.CheckCustomer(caller(), "c2"); problem.From(err).Status != http.StatusNotFound {
		t.Fatalf("unknown customer: %v", err)
	}
}

func TestInventory(t *testing.T) {
	p := newPeer(t, http.StatusOK, `{"key":"k","requested":5,"held":3,"short":2}`)
	i := clients.NewInventory(p.URL)
	held, err := i.Reserve(caller(), "item/1", "k", 5, "Commande C-1")
	p.check(t, err, "POST /v1/inventory/items/item%2F1/reservations",
		map[string]any{"key": "k", "quantity": 5.0, "partial": true, "reason": "Commande C-1"})
	if held != (stock.Held{Key: "k", Requested: 5, Held: 3, Short: 2}) {
		t.Fatalf("held %+v", held)
	}
	p.check(t, i.Release(caller(), "i1", "k"), "POST /v1/inventory/items/i1/reservations/release", map[string]any{"key": "k"})
	p.check(t, i.Consume(caller(), "i1", "k", "Livraison"), "POST /v1/inventory/items/i1/reservations/consume",
		map[string]any{"key": "k", "reason": "Livraison"})

	// Consuming what is not reserved is not an error; releasing it is.
	p.status, p.body = http.StatusNotFound, `{"code":"reservation_not_found"}`
	if err := i.Consume(caller(), "i1", "k", ""); err != nil {
		t.Fatalf("consume without reservation: %v", err)
	}
	if err := i.Release(caller(), "i1", "k"); problem.From(err).Code != "reservation_not_found" {
		t.Fatalf("release without reservation: %v", err)
	}
}

func TestProjects(t *testing.T) {
	p := newPeer(t, http.StatusCreated, `{"id":"p1"}`)
	c := clients.NewProjects(p.URL)
	id, err := c.Create(caller(), production.ProjectInput{Name: "Commande C-1", Description: "d", SiteID: "paris", CustomerID: "c1", OrderID: "o1"})
	p.check(t, err, "POST /v1/projects", map[string]any{"name": "Commande C-1", "description": "d", "site_id": "paris", "customer_id": "c1",
		"order_id": "o1", "tags": []any{"vente"}})
	if id != "p1" {
		t.Fatalf("project %q", id)
	}
	id, err = c.CreateNeed(caller(), "p1", production.NeedInput{Kind: "product", Description: "Blank", Quantity: 1, Unit: "piece"})
	p.check(t, err, "POST /v1/projects/p1/needs", map[string]any{"kind": "product", "description": "Blank", "quantity": 1.0, "unit": "piece"})
	if id != "p1" {
		t.Fatalf("need %q", id)
	}
	p.status, p.body = http.StatusNoContent, ""
	p.check(t, c.Delete(caller(), "p/1"), "DELETE /v1/projects/p%2F1", nil)
}

func TestErrorsAreMapped(t *testing.T) {
	p := newPeer(t, 0, "")
	calls := func(base string) map[string]func() error {
		return map[string]func() error{
			"finance":   func() error { _, err := clients.NewFinance(base).CreateInvoice(caller(), order.DocInput{}); return err },
			"inventory": func() error { _, err := clients.NewInventory(base).Reserve(caller(), "i1", "k", 1, ""); return err },
			"projects": func() error {
				_, err := clients.NewProjects(base).Create(caller(), production.ProjectInput{})
				return err
			},
		}
	}
	all := calls(p.URL)
	const refused = `{"code":"validation_failed","fields":{"name":"required"}}`
	for _, c := range []struct {
		peer   string // "" for the three
		status int
		body   string
		want   int
		code   string
	}{
		{"", http.StatusForbidden, "", http.StatusForbidden, "forbidden"},
		{"", http.StatusUnauthorized, "", http.StatusForbidden, "forbidden"},
		{"", http.StatusInternalServerError, "", http.StatusServiceUnavailable, "unavailable"},
		{"", http.StatusTooManyRequests, "", http.StatusServiceUnavailable, "unavailable"},
		{"", http.StatusOK, "not json", http.StatusBadGateway, ""},
		{"finance", http.StatusNotFound, "", http.StatusBadGateway, ""},
		{"finance", http.StatusUnprocessableEntity, refused, http.StatusConflict, "finance_rejected"},
		{"finance", http.StatusConflict, "not json", http.StatusConflict, "finance_rejected"},
		{"projects", http.StatusNotFound, "", http.StatusNotFound, "project_not_found"},
		{"projects", http.StatusUnprocessableEntity, refused, http.StatusConflict, "project_rejected"},
		{"projects", http.StatusConflict, "not json", http.StatusConflict, "project_rejected"},
		{"projects", http.StatusCreated, "{}", http.StatusBadGateway, ""},
		{"inventory", http.StatusNotFound, "", http.StatusNotFound, "inventory_not_found"},
		{"inventory", http.StatusNotFound, `{"code":"item_not_found"}`, http.StatusNotFound, "item_not_found"},
		{"inventory", http.StatusConflict, `{"code":"not_consumable"}`, http.StatusConflict, "not_consumable"},
		{"inventory", http.StatusConflict, "not json", http.StatusConflict, "inventory_rejected"},
	} {
		p.status, p.body = c.status, c.body
		for name, call := range all {
			if c.peer != "" && c.peer != name {
				continue
			}
			err := call()
			got := problem.From(err)
			if err == nil || got.Status != c.want || c.code != "" && got.Code != c.code {
				t.Errorf("%s %d %q: %+v", name, c.status, c.body, got)
			}
			if c.body == refused && got.Fields["name"] != "required" {
				t.Errorf("%s: fields lost: %+v", name, got)
			}
		}
	}
	for name, call := range calls("http://127.0.0.1:1") {
		if err := call(); problem.From(err).Status != http.StatusServiceUnavailable {
			t.Errorf("unreachable %s: %v", name, err)
		}
	}
}

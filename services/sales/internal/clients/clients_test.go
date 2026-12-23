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

func TestFinanceUnreadableFiles(t *testing.T) {
	const key = "lines[1].personalization.design"
	p := newPeer(t, http.StatusUnprocessableEntity, `{"code":"validation_failed","fields":{"`+key+`":"not_readable"}}`)
	_, err := clients.NewFinance(p.URL).CreateQuote(caller(), order.DocInput{})
	if got := problem.From(err); got.Status != 422 || got.Code != "files_not_readable" || got.Fields[key] != "not_readable" {
		t.Fatalf("refusal %+v", got)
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
	id, err := c.Create(caller(), order.ProjectInput{Name: "Commande C-1", Description: "d", SiteID: "paris", CustomerID: "c1", OrderID: "o1", PresetID: "s1"})
	p.check(t, err, "POST /v1/projects", map[string]any{"name": "Commande C-1", "description": "d", "site_id": "paris", "customer_id": "c1",
		"order_id": "o1", "preset_id": "s1", "tags": []any{"vente"}})
	if id != "p1" {
		t.Fatalf("project %q", id)
	}
	id, err = c.CreateNeed(caller(), "p1", stock.NeedInput{Kind: "product", Description: "Blank", Quantity: 1, Unit: "piece"})
	p.check(t, err, "POST /v1/projects/p1/needs", map[string]any{"kind": "product", "description": "Blank", "quantity": 1.0, "unit": "piece"})
	if id != "p1" {
		t.Fatalf("need %q", id)
	}
	p.check(t, c.SyncProduction(caller(), "p1"), "POST /v1/projects/p1/production/sync", nil)
	p.status, p.body = http.StatusNoContent, ""
	p.check(t, c.Delete(caller(), "p/1"), "DELETE /v1/projects/p%2F1", nil)
}

func TestProjectItems(t *testing.T) {
	pages := map[string]string{
		"": `{"items":[{"id":"i1","kind":"unit","line_id":"l1","options":[{"id":"o1","kind":"option"}]},
			{"id":"g1","kind":"group","children":[{"id":"i2","kind":"unit"}]}],"next_cursor":"c2"}`,
		"c2": `{"items":[{"id":"o1","kind":"option"},{"id":"i3","kind":"unit","replaces_id":"i2","failure_reason":"trou"}]}`,
	}
	srv := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		if r.URL.Path == "/v1/projects/items/i1" {
			_, _ = w.Write([]byte(`{"id":"i1","order_id":"o","status":"todo"}`))
			return
		}
		if r.URL.Path != "/v1/projects/p1/production/items" {
			w.WriteHeader(http.StatusForbidden)
			return
		}
		_, _ = w.Write([]byte(pages[r.URL.Query().Get("cursor")]))
	}))
	t.Cleanup(srv.Close)
	c := clients.NewProjects(srv.URL)
	items, err := c.Items(caller(), "p1")
	var got string
	for _, it := range items {
		got += it.ID + " "
	}
	if err != nil || got != "i1 o1 g1 i2 i3 " || items[4].ReplacesID != "i2" || items[4].FailureReason != "trou" {
		t.Fatalf("items %+v %v", items, err)
	}
	if it, err := c.Item(caller(), "i1"); err != nil || it.OrderID != "o" || it.Status != "todo" {
		t.Fatalf("item %+v %v", it, err)
	}
	if _, err := c.Items(caller(), "p2"); problem.From(err).Status != http.StatusForbidden {
		t.Fatalf("hidden project: %v", err)
	}
}

func TestFiles(t *testing.T) {
	p := newPeer(t, http.StatusOK, `{"id":"f1","name":"logo.png","content_type":"image/png","sha256":"abc","size":12}`)
	c := clients.NewFiles(p.URL)
	f, err := c.Stat(caller(), "f/1")
	p.check(t, err, "GET /v1/files/f%2F1", nil)
	if f != (order.File{ID: "f1", Name: "logo.png", ContentType: "image/png", SHA256: "abc"}) {
		t.Fatalf("file %+v", f)
	}
	for status, want := range map[int]int{http.StatusNotFound: 404, http.StatusForbidden: 404, http.StatusInternalServerError: 503} {
		p.status = status
		if _, err := c.Stat(caller(), "f1"); problem.From(err).Status != want {
			t.Errorf("%d: %v", status, err)
		}
	}
}

func TestErrorsAreMapped(t *testing.T) {
	p := newPeer(t, 0, "")
	calls := func(base string) map[string]func() error {
		return map[string]func() error{
			"finance":   func() error { _, err := clients.NewFinance(base).CreateInvoice(caller(), order.DocInput{}); return err },
			"inventory": func() error { _, err := clients.NewInventory(base).Reserve(caller(), "i1", "k", 1, ""); return err },
			"projects": func() error {
				_, err := clients.NewProjects(base).Create(caller(), order.ProjectInput{})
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

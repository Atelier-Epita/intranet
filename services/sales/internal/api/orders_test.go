package api

import (
	"net/http"
	"testing"

	"github.com/Atelier-Epita/intranet/pkg/authzclient"
	"github.com/Atelier-Epita/intranet/pkg/testkit"
	"github.com/Atelier-Epita/intranet/services/sales/internal/catalog"
	"github.com/Atelier-Epita/intranet/services/sales/internal/testenv"
)

type orderBody struct {
	ID           string          `json:"id"`
	Number       string          `json:"number"`
	SiteID       string          `json:"site_id"`
	Status       string          `json:"status"`
	NextStatus   string          `json:"next_status"`
	Revision     int             `json:"revision"`
	Capabilities map[string]bool `json:"capabilities"`
	Lines        []struct {
		ID         string `json:"id"`
		NetCents   int64  `json:"net_cents"`
		ReceivedQt int64  `json:"received_quantity"`
	} `json:"lines"`
	Documents []struct {
		Kind   string `json:"kind"`
		Mode   string `json:"mode"`
		Number string `json:"number"`
	} `json:"documents"`
	Totals struct {
		GrossCents int64 `json:"gross_cents"`
	} `json:"totals"`
}

func (x *harness) service(t *testing.T) catalog.Product {
	t.Helper()
	p, err := x.env.Catalog.CreateProduct(testkit.As(testenv.Seller), catalog.ProductInput{SKU: "BRODERIE", Name: "Broderie",
		Kind: catalog.KindService, PriceCents: 800, VATRateBP: 2000, Active: true})
	if err != nil {
		t.Fatal(err)
	}
	return p
}

func orderBodyOf(site string, product string, qty int) map[string]any {
	return map[string]any{"site_id": site, "customer_id": testenv.Customer, "subject": "Club",
		"lines": []map[string]any{{"product_id": product, "quantity": qty}}}
}

func TestOrdersAPI(t *testing.T) {
	x := newHarness(t)
	p := x.service(t)
	var o orderBody
	x.expect(x.Call(http.MethodPost, "/v1/sales/orders", testenv.Reader, orderBodyOf("paris", p.ID, 2)), http.StatusForbidden, nil)
	x.expect(x.Call(http.MethodPost, "/v1/sales/orders", "", orderBodyOf("paris", p.ID, 2)), http.StatusUnauthorized, nil)
	x.expect(x.Call(http.MethodPost, "/v1/sales/orders", testenv.Seller, orderBodyOf("paris", p.ID, 0)), http.StatusUnprocessableEntity, nil)
	x.expect(x.Call(http.MethodPost, "/v1/sales/orders", testenv.Seller, orderBodyOf("paris", p.ID, 2)), http.StatusCreated, &o)
	if o.Number != "C-PARIS-2026-0001" || o.Status != "draft" || o.NextStatus != "confirmed" || o.Totals.GrossCents != 1920 || len(o.Lines) != 1 ||
		!o.Capabilities["edit"] || !o.Capabilities["delete"] || !o.Capabilities["confirm"] || !o.Capabilities["quote"] || o.Capabilities["invoice"] || o.Capabilities["advance"] {
		t.Fatalf("created %+v", o)
	}
	path := "/v1/sales/orders/" + o.ID
	var read orderBody
	x.expect(x.Call(http.MethodGet, path, testenv.Reader, nil), http.StatusOK, &read)
	if read.ID != o.ID || read.Capabilities["edit"] || read.Capabilities["confirm"] || read.Capabilities["delete"] {
		t.Fatalf("a reader cannot act: %+v", read.Capabilities)
	}
	x.expect(x.Call(http.MethodGet, path, testenv.Stranger, nil), http.StatusForbidden, nil)
	x.expect(x.Call(http.MethodGet, "/v1/sales/orders/nope", testenv.Seller, nil), http.StatusNotFound, nil)

	x.expect(x.Call(http.MethodPut, path, testenv.Reader, orderBodyOf("paris", p.ID, 3)), http.StatusForbidden, nil)
	x.expect(x.Call(http.MethodPut, path, testenv.Seller, orderBodyOf("lyon", p.ID, 3)), http.StatusOK, &o)
	if o.SiteID != "paris" || o.Totals.GrossCents != 2880 {
		t.Fatalf("the site cannot change: %+v", o)
	}
	x.expect(x.Call(http.MethodPost, path+"/status", testenv.Seller, map[string]string{"status": "ready"}), http.StatusConflict, nil)
	x.expect(x.Call(http.MethodPost, path+"/status", testenv.Seller, map[string]string{}), http.StatusUnprocessableEntity, nil)
	x.expect(x.Call(http.MethodPost, path+"/status", testenv.Reader, map[string]string{"status": "confirmed"}), http.StatusForbidden, nil)
	x.expect(x.Call(http.MethodPost, path+"/status", testenv.Seller, map[string]string{"status": "confirmed"}), http.StatusOK, &o)
	if o.Status != "confirmed" || o.NextStatus != "in_production" || !o.Capabilities["advance"] || !o.Capabilities["invoice"] || o.Capabilities["confirm"] {
		t.Fatalf("confirmed %+v", o)
	}
	x.expect(x.Call(http.MethodPut, path, testenv.Seller, orderBodyOf("paris", p.ID, 4)), http.StatusUnprocessableEntity, nil)
	amend := orderBodyOf("paris", p.ID, 4)
	amend["reason"] = "Plus de pièces"
	x.expect(x.Call(http.MethodPut, path, testenv.Seller, amend), http.StatusOK, &o)
	var revs struct {
		Items []struct {
			Reason string `json:"reason"`
		} `json:"items"`
	}
	x.expect(x.Call(http.MethodGet, path+"/revisions", testenv.Reader, nil), http.StatusOK, &revs)
	if o.Revision != 1 || len(revs.Items) != 1 || revs.Items[0].Reason != "Plus de pièces" {
		t.Fatalf("revisions %+v %+v", o, revs)
	}
	x.expect(x.Call(http.MethodDelete, path, testenv.Seller, nil), http.StatusConflict, nil)
}

func TestOrderDocumentsAndReceiptAPI(t *testing.T) {
	x := newHarness(t)
	p := x.service(t)
	body := orderBodyOf("paris", p.ID, 2)
	body["lines"].([]map[string]any)[0]["sourcing"] = "customer_supplied"
	var o orderBody
	x.expect(x.Call(http.MethodPost, "/v1/sales/orders", testenv.Seller, body), http.StatusCreated, &o)
	path := "/v1/sales/orders/" + o.ID
	x.expect(x.Call(http.MethodPost, path+"/quote", testenv.Reader, nil), http.StatusForbidden, nil)
	x.expect(x.Call(http.MethodPost, path+"/quote", testenv.Seller, nil), http.StatusCreated, &o)
	if len(o.Documents) != 1 || o.Documents[0].Kind != "quote" || o.Documents[0].Number != "D-0001" {
		t.Fatalf("quote %+v", o.Documents)
	}
	x.expect(x.Call(http.MethodPost, path+"/invoices", testenv.Seller, map[string]any{"mode": "full"}), http.StatusConflict, nil)
	x.expect(x.Call(http.MethodPost, path+"/status", testenv.Seller, map[string]string{"status": "confirmed"}), http.StatusOK, nil)
	x.expect(x.Call(http.MethodPost, path+"/invoices", testenv.Seller, map[string]any{"mode": "bogus"}), http.StatusUnprocessableEntity, nil)
	x.expect(x.Call(http.MethodPost, path+"/lines/"+o.Lines[0].ID+"/receipt", testenv.Seller,
		map[string]any{"received_quantity": 2, "notes": "Bon état"}), http.StatusOK, &o)
	if o.Lines[0].ReceivedQt != 2 {
		t.Fatalf("receipt %+v", o.Lines)
	}
	x.expect(x.Call(http.MethodPost, path+"/lines/nope/receipt", testenv.Seller, map[string]any{}), http.StatusNotFound, nil)
	x.expect(x.Call(http.MethodPost, path+"/invoices", testenv.Seller, map[string]any{"mode": "deposit", "deposit_bp": 3000}), http.StatusConflict, nil)
	if got := len(x.env.Finance.Invoices); got != 0 {
		t.Fatalf("a customer-supplied order has nothing to deposit: %d invoices", got)
	}
}

func TestOrderListScope(t *testing.T) {
	x := newHarness(t)
	p := x.service(t)
	for _, site := range []string{"paris", "lyon", "paris"} {
		x.expect(x.Call(http.MethodPost, "/v1/sales/orders", testenv.Seller, orderBodyOf(site, p.ID, 1)), http.StatusCreated, nil)
	}
	var all, mine, page listPage[orderBody]
	x.expect(x.Call(http.MethodGet, "/v1/sales/orders", testenv.Seller, nil), http.StatusOK, &all)
	x.expect(x.Call(http.MethodGet, "/v1/sales/orders", testenv.Reader, nil), http.StatusOK, &mine)
	if len(all.Items) != 3 || len(mine.Items) != 2 || !all.Items[0].Capabilities["edit"] || mine.Items[0].Capabilities["edit"] {
		t.Fatalf("scopes: %d %d", len(all.Items), len(mine.Items))
	}
	x.expect(x.Call(http.MethodGet, "/v1/sales/orders?site=lyon&status=draft,confirmed", testenv.Seller, nil), http.StatusOK, &page)
	if len(page.Items) != 1 || page.Items[0].SiteID != "lyon" {
		t.Fatalf("filters %+v", page.Items)
	}
	x.expect(x.Call(http.MethodGet, "/v1/sales/orders?limit=2", testenv.Seller, nil), http.StatusOK, &page)
	if len(page.Items) != 2 || page.NextCursor == "" {
		t.Fatalf("page %+v", page)
	}
	var rest listPage[orderBody]
	x.expect(x.Call(http.MethodGet, "/v1/sales/orders?limit=2&cursor="+page.NextCursor, testenv.Seller, nil), http.StatusOK, &rest)
	if len(rest.Items) != 1 || rest.NextCursor != "" {
		t.Fatalf("rest %+v", rest)
	}
	x.expect(x.Call(http.MethodGet, "/v1/sales/orders", testenv.Stranger, nil), http.StatusOK, &page)
	if len(page.Items) != 0 {
		t.Fatalf("a stranger sees %d orders", len(page.Items))
	}
	x.authz.Fail = true
	x.expect(x.Call(http.MethodGet, "/v1/sales/orders", testenv.Seller, nil), http.StatusServiceUnavailable, nil)
}

// TestOrderCostsAPI: the dashboard permission is not one of orders, authz refuses it on an order.
func TestOrderCostsAPI(t *testing.T) {
	x := newHarness(t)
	var o orderBody
	x.expect(x.Call(http.MethodPost, "/v1/sales/orders", testenv.Seller, orderBodyOf("paris", x.service(t).ID, 2)), http.StatusCreated, &o)
	x.authz.Grant("manager", PermDashboardRead, authzclient.Scope{Sites: []string{"paris"}})
	x.authz.Grant("elsewhere", PermDashboardRead, authzclient.Scope{Sites: []string{"lyon"}})
	for _, sub := range []string{"/purchases", "/trace", "/margin"} {
		path := "/v1/sales/orders/" + o.ID + sub
		x.expect(x.Call(http.MethodGet, path, testenv.Seller, nil), http.StatusOK, nil)
		x.expect(x.Call(http.MethodGet, path, "manager", nil), http.StatusOK, nil)
		x.expect(x.Call(http.MethodGet, path, "elsewhere", nil), http.StatusForbidden, nil)
		x.expect(x.Call(http.MethodGet, path, testenv.Reader, nil), http.StatusForbidden, nil)
		x.expect(x.Call(http.MethodGet, "/v1/sales/orders/nope"+sub, "manager", nil), http.StatusNotFound, nil)
	}
}

package api

import (
	"net/http"
	"testing"

	"github.com/Atelier-Epita/intranet/pkg/ids"
	"github.com/Atelier-Epita/intranet/pkg/testkit"
	"github.com/Atelier-Epita/intranet/services/sales/internal/catalog"
	"github.com/Atelier-Epita/intranet/services/sales/internal/testenv"
)

func TestStockAPI(t *testing.T) {
	x := newHarness(t)
	item := ids.New()
	x.env.Inventory.SetStock(item, 6)
	p, err := x.env.Catalog.CreateProduct(testkit.As(testenv.Seller), catalog.ProductInput{SKU: "SWEAT", Name: "Sweat blanc", Kind: catalog.KindGood,
		Unit: "pièce", PriceCents: 1500, VATRateBP: 2000, Active: true, InventoryItemID: item})
	if err != nil {
		t.Fatal(err)
	}
	var o projectOrder
	x.expect(x.Call(http.MethodPost, "/v1/sales/orders", testenv.Seller, orderBodyOf("paris", p.ID, 10)), http.StatusCreated, &o)
	base := "/v1/sales/orders/" + o.ID

	// A draft holds nothing.
	var view stockView
	x.expect(x.Call(http.MethodGet, base+"/stock", testenv.Seller, nil), http.StatusOK, &view)
	if len(view.Items) != 0 {
		t.Fatalf("draft %+v", view)
	}

	// Confirming reserves what the stock holds; the rest is missing.
	x.expect(x.Call(http.MethodPost, base+"/status", testenv.Seller, map[string]string{"status": "confirmed"}), http.StatusOK, &o)
	x.expect(x.Call(http.MethodGet, base+"/stock", "", nil), http.StatusUnauthorized, nil)
	x.expect(x.Call(http.MethodGet, base+"/stock", testenv.Stranger, nil), http.StatusForbidden, nil)
	x.expect(x.Call(http.MethodGet, base+"/stock", testenv.Reader, nil), http.StatusOK, &view)
	if len(view.Items) != 1 || view.Items[0].Status != "short" || view.Items[0].Held != 6 || view.Items[0].Missing != 4 ||
		view.Summary.Held != 6 || view.Summary.Missing != 4 {
		t.Fatalf("confirmed %+v", view)
	}

	// Syncing needs the update permission; it picks up stock that arrived.
	x.env.Inventory.SetStock(item, 10)
	x.expect(x.Call(http.MethodPost, base+"/stock/sync", testenv.Reader, nil), http.StatusForbidden, nil)
	x.expect(x.Call(http.MethodPost, base+"/stock/sync", testenv.Seller, nil), http.StatusOK, &view)
	if view.Items[0].Status != "reserved" || view.Items[0].Held != 10 {
		t.Fatalf("synced %+v", view)
	}

	// The project opens the need of nothing (the stock covers it); delivering consumes the stock.
	x.expect(x.Call(http.MethodPost, base+"/project", testenv.Seller, nil), http.StatusCreated, &o)
	for _, st := range []string{"ready", "delivered"} {
		x.expect(x.Call(http.MethodPost, base+"/status", testenv.Seller, map[string]string{"status": st}), http.StatusOK, &o)
	}
	x.expect(x.Call(http.MethodGet, base+"/stock", testenv.Seller, nil), http.StatusOK, &view)
	if view.Items[0].Status != "consumed" || x.env.Inventory.Quantity(item) != 0 || len(x.env.Projects.Needs) != 0 {
		t.Fatalf("delivered %+v stock %v needs %d", view, x.env.Inventory.Quantity(item), len(x.env.Projects.Needs))
	}
}

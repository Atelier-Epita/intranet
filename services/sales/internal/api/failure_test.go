package api

import (
	"net/http"
	"testing"

	"github.com/Atelier-Epita/intranet/pkg/ids"
	"github.com/Atelier-Epita/intranet/services/sales/internal/dashboard"
	"github.com/Atelier-Epita/intranet/services/sales/internal/purchasing"
	"github.com/Atelier-Epita/intranet/services/sales/internal/testenv"
)

type failureBody struct {
	Item        itemBody  `json:"item"`
	Replacement *itemBody `json:"replacement"`
	NeedID      string    `json:"need_id"`
}

func (x *harness) producedOrder(t *testing.T, qty int) (projectOrder, []itemBody) {
	t.Helper()
	o := x.hoodieOrder(t, qty)
	x.expect(x.call(http.MethodPost, "/v1/sales/orders/"+o.ID+"/project", testenv.Seller, nil), http.StatusCreated, &o)
	var items listPage[itemBody]
	x.expect(x.call(http.MethodGet, "/v1/sales/items?order="+o.ID, testenv.Seller, nil), http.StatusOK, &items)
	return o, items.Items
}

func TestFailureAPI(t *testing.T) {
	x := newHarness(t)
	_, items := x.producedOrder(t, 2)
	path := "/v1/sales/items/" + items[0].ID + "/failure"
	body := map[string]any{"reason": "Tache d'encre", "rebuy": true}

	x.expect(x.call(http.MethodPost, path, "", body), http.StatusUnauthorized, nil)
	x.expect(x.call(http.MethodPost, path, testenv.Reader, body), http.StatusForbidden, nil)
	x.expect(x.call(http.MethodPost, path, testenv.Seller, map[string]any{"reason": ""}), http.StatusUnprocessableEntity, nil)
	var f failureBody
	x.expect(x.call(http.MethodPost, path, testenv.Seller, body), http.StatusCreated, &f)
	if f.Item.Status != "failed" || f.Replacement == nil || f.NeedID == "" || len(x.env.Projects.Needs) != 1 {
		t.Fatalf("failure %+v", f)
	}
	x.expect(x.call(http.MethodPost, path, testenv.Seller, body), http.StatusConflict, nil)

	// A failed item no longer accepts work: its capabilities drop.
	var got itemBody
	x.expect(x.call(http.MethodGet, "/v1/sales/items/"+items[0].ID, testenv.Seller, nil), http.StatusOK, &got)
	if got.Status != "failed" || got.Capabilities["report_failure"] || got.Capabilities["update_task"] {
		t.Fatalf("failed item %+v", got)
	}
}

func TestDesignsAPI(t *testing.T) {
	x := newHarness(t)
	o, items := x.producedOrder(t, 3)
	base := "/v1/sales/orders/" + o.ID + "/designs"
	asset := ids.New()

	x.expect(x.call(http.MethodPost, base, testenv.Reader, map[string]any{"asset_id": asset, "scope": "order"}), http.StatusForbidden, nil)
	x.expect(x.call(http.MethodPost, base, testenv.Seller, map[string]any{"asset_id": asset, "scope": "galaxy"}), http.StatusUnprocessableEntity, nil)
	var created struct {
		Items []struct {
			ID    string `json:"id"`
			Scope string `json:"scope"`
		} `json:"items"`
	}
	x.expect(x.call(http.MethodPost, base, testenv.Seller, map[string]any{"asset_id": asset, "scope": "items", "item_ids": []string{items[0].ID}}),
		http.StatusCreated, &created)
	if len(created.Items) != 1 {
		t.Fatalf("created %+v", created)
	}
	id := created.Items[0].ID
	x.expect(x.call(http.MethodPatch, "/v1/sales/designs/"+id, testenv.Seller, map[string]any{"scope": "order"}), http.StatusOK, nil)
	x.expect(x.call(http.MethodPatch, "/v1/sales/designs/"+id, testenv.Reader, map[string]any{"scope": "order"}), http.StatusForbidden, nil)
	x.expect(x.call(http.MethodPatch, "/v1/sales/designs/"+id, testenv.Seller, map[string]any{"scope": "line"}), http.StatusUnprocessableEntity, nil)
	var listed struct {
		Items []struct {
			Scope string `json:"scope"`
		} `json:"items"`
	}
	x.expect(x.call(http.MethodGet, base, testenv.Reader, nil), http.StatusOK, &listed)
	if len(listed.Items) != 1 || listed.Items[0].Scope != "order" {
		t.Fatalf("listed %+v", listed)
	}
	x.expect(x.call(http.MethodDelete, "/v1/sales/designs/"+id, testenv.Reader, nil), http.StatusForbidden, nil)
	x.expect(x.call(http.MethodDelete, "/v1/sales/designs/"+id, testenv.Seller, nil), http.StatusNoContent, nil)
	x.expect(x.call(http.MethodDelete, "/v1/sales/designs/"+id, testenv.Seller, nil), http.StatusNotFound, nil)
}

func TestPurchasingAPI(t *testing.T) {
	x := newHarness(t)
	o, _ := x.producedOrder(t, 2)
	base := "/v1/sales/orders/" + o.ID
	purchase := ids.New()
	x.env.Finance.SetPurchase(purchasing.PurchaseInfo{ID: purchase, Title: "Tissu", Status: "ordered", NetCents: 2_500})
	in := map[string]any{"kind": "purchase", "ref_id": purchase, "note": "tissu"}

	x.expect(x.call(http.MethodPost, base+"/purchases", testenv.Reader, in), http.StatusForbidden, nil)
	x.expect(x.call(http.MethodPost, base+"/purchases", testenv.Seller, map[string]any{"kind": "gift", "ref_id": purchase}), http.StatusUnprocessableEntity, nil)
	var link struct {
		ID          string `json:"id"`
		AmountCents int64  `json:"amount_cents"`
	}
	x.expect(x.call(http.MethodPost, base+"/purchases", testenv.Seller, in), http.StatusCreated, &link)
	if link.AmountCents != 2_500 {
		t.Fatalf("link %+v", link)
	}
	x.expect(x.call(http.MethodPost, base+"/purchases", testenv.Seller, in), http.StatusConflict, nil)

	// Costs are for the dashboard permission only.
	for _, p := range []string{"/purchases", "/trace", "/margin"} {
		x.expect(x.call(http.MethodGet, base+p, testenv.Reader, nil), http.StatusForbidden, nil)
	}
	var margin purchasing.Margin
	x.expect(x.call(http.MethodGet, base+"/margin", testenv.Seller, nil), http.StatusOK, &margin)
	if margin.PurchasesCents != 2_500 || margin.Units != 2 {
		t.Fatalf("margin %+v", margin)
	}
	var trace purchasing.Trace
	x.expect(x.call(http.MethodGet, base+"/trace", testenv.Seller, nil), http.StatusOK, &trace)
	if len(trace.Lines) != 1 || len(trace.Lines[0].Items) != 2 || len(trace.Lines[0].Purchases)+len(trace.Unassigned) != 1 {
		t.Fatalf("trace %+v", trace)
	}
	x.expect(x.call(http.MethodGet, base+"/purchases", testenv.Seller, nil), http.StatusOK, nil)

	x.env.Finance.SetPurchase(purchasing.PurchaseInfo{ID: purchase, Title: "Tissu", Status: "invoiced", NetCents: 2_600})
	x.expect(x.call(http.MethodPost, base+"/purchases/"+link.ID+"/refresh", testenv.Seller, nil), http.StatusOK, &link)
	if link.AmountCents != 2_600 {
		t.Fatalf("refreshed %+v", link)
	}
	var other orderBody
	x.expect(x.call(http.MethodPost, "/v1/sales/orders", testenv.Seller, orderBodyOf("paris", x.service(t).ID, 1)), http.StatusCreated, &other)
	x.expect(x.call(http.MethodDelete, "/v1/sales/orders/"+other.ID+"/purchases/"+link.ID, testenv.Seller, nil), http.StatusNotFound, nil)
	x.expect(x.call(http.MethodDelete, base+"/purchases/"+link.ID, testenv.Reader, nil), http.StatusForbidden, nil)
	x.expect(x.call(http.MethodDelete, base+"/purchases/"+link.ID, testenv.Seller, nil), http.StatusNoContent, nil)
	x.expect(x.call(http.MethodDelete, base+"/purchases/"+link.ID, testenv.Seller, nil), http.StatusNotFound, nil)
}

func TestDashboardAPI(t *testing.T) {
	x := newHarness(t)
	o, items := x.producedOrder(t, 2)
	x.expect(x.call(http.MethodPost, "/v1/sales/items/"+items[0].ID+"/failure", testenv.Seller, map[string]any{"reason": "trou"}), http.StatusCreated, nil)

	x.expect(x.call(http.MethodGet, "/v1/sales/dashboard", "", nil), http.StatusUnauthorized, nil)
	x.expect(x.call(http.MethodGet, "/v1/sales/dashboard", testenv.Reader, nil), http.StatusForbidden, nil)
	var ov dashboard.Overview
	x.expect(x.call(http.MethodGet, "/v1/sales/dashboard", testenv.Seller, nil), http.StatusOK, &ov)
	if len(ov.Rows) != 1 || ov.Rows[0].OrderID != o.ID || ov.Rows[0].Failed != 1 || ov.Failed != 1 || ov.Units != 2 || ov.ReworkBP != 5000 {
		t.Fatalf("overview %+v", ov)
	}
	if ov.Progress.Items != 2 || len(ov.Activity) == 0 || len(ov.Workload) == 0 {
		t.Fatalf("progress %+v activity %d workload %d", ov.Progress, len(ov.Activity), len(ov.Workload))
	}
	x.expect(x.call(http.MethodGet, "/v1/sales/dashboard?site=lyon", testenv.Seller, nil), http.StatusOK, &ov)
	if len(ov.Rows) != 0 {
		t.Fatalf("other site %+v", ov.Rows)
	}
}

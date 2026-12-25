package api

import (
	"net/http"
	"slices"
	"strings"
	"testing"

	"github.com/Atelier-Epita/intranet/pkg/authzclient"
	"github.com/Atelier-Epita/intranet/services/inventory/internal/item"
	"github.com/Atelier-Epita/intranet/services/inventory/internal/testenv"
)

func TestItemsLifecycle(t *testing.T) {
	e := newAPI(t)
	loc := e.id("/v1/inventory/locations", map[string]any{"site_id": "paris", "type": "room", "name": "Salle A"})
	body := map[string]any{"kind": "tool", "name": "Perceuse", "site_id": "paris", "location_id": loc, "project_id": "p1",
		"tags": []string{"bois"}, "custom_fields": map[string]string{"voltage": "18V"}}
	created := e.expect(http.StatusCreated, http.MethodPost, "/v1/inventory/items", body).m()
	id, code := created["id"].(string), created["short_code"].(string)
	e.expect(http.StatusUnprocessableEntity, http.MethodPost, "/v1/inventory/items", map[string]any{"kind": "x"})
	e.expect(http.StatusBadRequest, http.MethodPost, "/v1/inventory/items", "{")

	got := e.expect(http.StatusOK, http.MethodGet, "/v1/inventory/items/"+id, nil).m()
	if got["name"] != "Perceuse" || got["location_path"] != nil {
		t.Fatalf("get %v", got)
	}
	e.expect(http.StatusNotFound, http.MethodGet, "/v1/inventory/items/missing", nil)

	e.expect(http.StatusCreated, http.MethodPost, "/v1/inventory/items", map[string]any{"kind": "tool", "name": "Scie", "site_id": "paris"})
	var page struct {
		Items      []item.Item `json:"items"`
		NextCursor string      `json:"next_cursor"`
	}
	e.expect(http.StatusOK, http.MethodGet, "/v1/inventory/items?limit=1", nil).json(&page)
	if len(page.Items) != 1 || page.NextCursor == "" {
		t.Fatalf("page %+v", page)
	}
	e.expect(http.StatusOK, http.MethodGet, "/v1/inventory/items?limit=1&cursor="+page.NextCursor, nil).json(&page)
	if len(page.Items) != 1 || page.Items[0].Name != "Scie" {
		t.Fatalf("second page %+v", page)
	}
	e.expect(http.StatusOK, http.MethodGet, "/v1/inventory/items?q=perc&location="+loc+"&kind=tool&tag=bois&project=p1", nil).json(&page)
	if len(page.Items) != 1 {
		t.Fatalf("filtered %+v", page)
	}
	e.expect(http.StatusBadRequest, http.MethodGet, "/v1/inventory/items?cursor=@@", nil)
	e.expect(http.StatusUnprocessableEntity, http.MethodGet, "/v1/inventory/items?kind=x", nil)
	e.expect(http.StatusNotFound, http.MethodGet, "/v1/inventory/items?location=missing", nil)

	e.expect(http.StatusOK, http.MethodPatch, "/v1/inventory/items/"+id, map[string]any{"name": "Perceuse 18V", "project_id": "p2"})
	e.expect(http.StatusBadRequest, http.MethodPatch, "/v1/inventory/items/"+id, "[")
	st := e.expect(http.StatusOK, http.MethodPut, "/v1/inventory/items/"+id+"/status", map[string]any{"status": "out_of_service", "reason": "moteur"}).m()
	if st["status"] != "out_of_service" {
		t.Fatal(st)
	}
	for _, body := range []map[string]any{{}, {"status": "lost", "reason": strings.Repeat("x", 501)}} {
		e.expect(http.StatusUnprocessableEntity, http.MethodPut, "/v1/inventory/items/"+id+"/status", body)
	}
	mv := e.expect(http.StatusOK, http.MethodPost, "/v1/inventory/items/"+id+"/move", map[string]any{"site_id": "strasbourg"}).m()
	if mv["site_id"] != "strasbourg" || e.lastCheck() != PermCreate+" atl:inventory:strasbourg:item/"+id {
		t.Fatalf("move %v %s", mv, e.lastCheck())
	}
	e.expect(http.StatusBadRequest, http.MethodPost, "/v1/inventory/items/"+id+"/move", "x")

	res := e.expect(http.StatusOK, http.MethodGet, "/v1/inventory/resolve/"+strings.ToLower(code), nil).m()
	if res["id"] != id {
		t.Fatal(res)
	}
	e.expect(http.StatusNotFound, http.MethodGet, "/v1/inventory/resolve/A-00000000", nil)

	svg := e.expect(http.StatusOK, http.MethodGet, "/v1/inventory/items/"+id+"/label.svg", nil)
	if svg.Header().Get("Content-Type") != "image/svg+xml" || !strings.Contains(svg.Body.String(), code) {
		t.Fatal(svg.Body.String())
	}
	pr := e.expect(http.StatusAccepted, http.MethodPost, "/v1/inventory/items/"+id+"/print-label", map[string]any{"copies": 2}).m()
	if pr["qr_url"] != "https://atelier.test/q/"+code || pr["copies"] != float64(2) {
		t.Fatal(pr)
	}
	e.expect(http.StatusAccepted, http.MethodPost, "/v1/inventory/items/"+id+"/print-label", nil)
	e.expect(http.StatusUnprocessableEntity, http.MethodPost, "/v1/inventory/items/"+id+"/print-label", map[string]any{"copies": 99})
	e.expect(http.StatusNotFound, http.MethodPost, "/v1/inventory/items/missing/print-label", nil)
	if got := e.EventTypes(t, "inventory.label.v1"); len(got) != 2 || got[0] != item.EventLabelPrint {
		t.Fatalf("label events %v", got)
	}

	var hist struct {
		Items []map[string]any `json:"items"`
	}
	e.expect(http.StatusOK, http.MethodGet, "/v1/inventory/items/"+id+"/history", nil).json(&hist)
	if len(hist.Items) != 4 || hist.Items[0]["kind"] != "move" {
		t.Fatalf("history %v", hist.Items)
	}
	e.expect(http.StatusBadRequest, http.MethodGet, "/v1/inventory/items/"+id+"/history?limit=x", nil)

	e.expect(http.StatusOK, http.MethodDelete, "/v1/inventory/items/"+id, nil)
	e.expect(http.StatusConflict, http.MethodPatch, "/v1/inventory/items/"+id, map[string]any{"name": "x"})
	e.expect(http.StatusForbidden, http.MethodGet, "/v1/inventory/items?include_deleted=true&limit=5", nil)
	e.expect(http.StatusOK, http.MethodPost, "/v1/inventory/items/"+id+"/restore", nil)
	e.expect(http.StatusForbidden, http.MethodDelete, "/v1/inventory/items/"+id+"?force=true", nil)
	e.user += "!"
	e.expect(http.StatusOK, http.MethodGet, "/v1/inventory/items?include_deleted=true", nil)
	e.expect(http.StatusNoContent, http.MethodDelete, "/v1/inventory/items/"+id+"?force=true", nil)
	e.expect(http.StatusNotFound, http.MethodGet, "/v1/inventory/items/"+id, nil)
}

func TestStockAndCosts(t *testing.T) {
	e := newAPI(t)
	id := e.id("/v1/inventory/items", map[string]any{"kind": "consumable", "name": "Fil PLA", "site_id": "paris", "unit": "g",
		"quantity": 1000, "unit_cost": 0.02, "low_stock_threshold": 100})
	r := e.expect(http.StatusCreated, http.MethodPost, "/v1/inventory/items/"+id+"/movements",
		map[string]any{"type": "out", "quantity": 250, "project_id": "p1", "reference": "impression"}).m()
	if r["item"].(map[string]any)["quantity"] != float64(750) || r["movement"].(map[string]any)["delta"] != float64(-250) {
		t.Fatal(r)
	}
	if e.lastCheck() != PermStockAdjust+" atl:inventory:paris:stock/"+id {
		t.Fatal(e.lastCheck())
	}
	e.expect(http.StatusConflict, http.MethodPost, "/v1/inventory/items/"+id+"/movements", map[string]any{"type": "out", "quantity": 5000})
	e.expect(http.StatusUnprocessableEntity, http.MethodPost, "/v1/inventory/items/"+id+"/movements", map[string]any{"type": "x", "quantity": 1})
	e.expect(http.StatusBadRequest, http.MethodPost, "/v1/inventory/items/"+id+"/movements", "x")
	e.expect(http.StatusNotFound, http.MethodPost, "/v1/inventory/items/missing/movements", map[string]any{"type": "in", "quantity": 1})
	var ms struct {
		Items []item.MovementView `json:"items"`
	}
	e.expect(http.StatusOK, http.MethodGet, "/v1/inventory/items/"+id+"/movements", nil).json(&ms)
	if len(ms.Items) != 1 || ms.Items[0].Reference != "impression" {
		t.Fatalf("movements %+v", ms)
	}
	e.expect(http.StatusBadRequest, http.MethodGet, "/v1/inventory/items/"+id+"/movements?cursor=x", nil)
	costs := e.expect(http.StatusOK, http.MethodGet, "/v1/inventory/projects/p1/costs", nil).m()
	if costs["total"] != float64(5) {
		t.Fatal(costs)
	}
	e.expect(http.StatusUnprocessableEntity, http.MethodGet, "/v1/inventory/projects/a%20b/costs", nil)

	s := e.expect(http.StatusOK, http.MethodGet, "/v1/inventory/sites/paris/settings", nil).m()
	if s["low_stock_alerts"] != false {
		t.Fatal(s)
	}
	e.expect(http.StatusOK, http.MethodPut, "/v1/inventory/sites/paris/settings", map[string]any{"low_stock_alerts": true})
	e.expect(http.StatusUnprocessableEntity, http.MethodPut, "/v1/inventory/sites/paris/settings", map[string]any{})
	e.expect(http.StatusUnprocessableEntity, http.MethodGet, "/v1/inventory/sites/Paris!/settings", nil)
	e.expect(http.StatusCreated, http.MethodPost, "/v1/inventory/items/"+id+"/movements", map[string]any{"type": "out", "quantity": 700})
	if got := e.EventTypes(t, "inventory.stock.v1"); !slices.Contains(got, item.EventStockLow) {
		t.Fatalf("stock events %v", got)
	}
	e.expect(http.StatusOK, http.MethodGet, "/v1/inventory/items?low_stock=true", nil)
}

func TestItemsAuthz(t *testing.T) {
	e := newAPI(t)
	id := e.id(itemsURL, map[string]any{"kind": "tool", "name": "Perceuse", "site_id": "paris"})
	get, post := http.MethodGet, http.MethodPost
	e.grant()
	for _, tc := range []struct {
		method, path string
		body         map[string]any
	}{
		{get, itemsURL, nil}, {get, itemsURL + "/" + id, nil}, {get, itemsURL + "/" + id + "/history", nil},
		{post, itemsURL, map[string]any{"kind": "tool", "name": "x", "site_id": "paris"}},
		{http.MethodPut, itemsURL + "/" + id + "/status", map[string]any{"status": "lost"}},
		{http.MethodDelete, itemsURL + "/" + id, nil}, {post, itemsURL + "/" + id + "/restore", nil},
		{get, "/v1/inventory/projects/p1/costs", nil}, {post, itemsURL + "/" + id + "/print-label", nil},
		{post, itemsURL + "/" + id + "/movements", map[string]any{"type": "in", "quantity": 1}},
		{post, itemsURL + "/" + id + "/reservations", map[string]any{"key": "k", "quantity": 1}},
		{post, itemsURL + "/" + id + "/reservations/consume", map[string]any{"key": "k"}},
		{post, itemsURL + "/" + id + "/reservations/release", map[string]any{"key": "k"}},
		{get, "/v1/inventory/sites/paris/settings", nil},
		{http.MethodPut, "/v1/inventory/sites/paris/settings", map[string]any{"low_stock_alerts": true}},
	} {
		var body any
		if tc.body != nil {
			body = tc.body
		}
		e.expect(http.StatusForbidden, tc.method, tc.path, body)
	}
	e.authz.Grant("*", PermUpdate, onSite("paris"))
	e.authz.Grant("*", PermRead, onSite("strasbourg"))
	var page struct {
		Items []item.Item `json:"items"`
	}
	e.expect(http.StatusOK, get, itemsURL, nil).json(&page)
	if len(page.Items) != 0 {
		t.Fatal("scope ignored")
	}
	e.expect(http.StatusForbidden, post, itemsURL+"/"+id+"/move", map[string]any{"site_id": "strasbourg"})
	e.authz.Grant("*", PermUpdate, authzclient.Scope{IDs: []string{"other"}})
	e.expect(http.StatusForbidden, http.MethodPatch, itemsURL+"/"+id, map[string]any{"name": "x"})
	e.authz.Fail = true
	e.expect(http.StatusServiceUnavailable, get, itemsURL, nil)
	e.user = ""
	e.expect(http.StatusUnauthorized, get, itemsURL, nil)
}

// TestProjectScope: a permission held through a project covers its items, and giving an item or its
// costs to another project also needs the permission there.
func TestProjectScope(t *testing.T) {
	e := newAPI(t)
	in := map[string]any{"kind": "consumable", "name": "Fil PLA", "site_id": "paris", "unit": "g", "quantity": 100, "project_id": "p1"}
	id := e.id(itemsURL, in)
	e.grant()
	for _, p := range []string{PermCreate, PermUpdate, PermStockAdjust} {
		e.authz.Grant(testenv.User, p, onProject("p1"))
		e.authz.Grant(other, p, onSite("paris"))
	}
	e.authz.Grant("both", PermStockAdjust, authzclient.Scope{Projects: []string{"p1", "p2"}})
	e.id(itemsURL, in)
	in["project_id"] = "p2"
	e.expect(http.StatusForbidden, http.MethodPost, itemsURL, in)
	e.expect(http.StatusOK, http.MethodPatch, itemsURL+"/"+id, map[string]any{"name": "PLA", "project_id": "p1"})
	e.expect(http.StatusForbidden, http.MethodPatch, itemsURL+"/"+id, map[string]any{"project_id": "p2"})

	for _, tc := range []struct {
		user, project string
		status        int
	}{
		{testenv.User, "", http.StatusCreated}, {testenv.User, "p1", http.StatusCreated},
		{testenv.User, "p2", http.StatusForbidden}, {testenv.User, "a b", http.StatusUnprocessableEntity},
		{"both", "p2", http.StatusCreated}, {other, "p2", http.StatusCreated},
	} {
		e.user = tc.user
		e.expect(tc.status, http.MethodPost, itemsURL+"/"+id+"/movements", map[string]any{"type": "out", "quantity": 1, "project_id": tc.project})
	}
	if n := len(e.Audits(t, "inventory.stock.out")); n != 4 {
		t.Fatalf("%d movements recorded", n)
	}
}

// TestDetachNeedsTheSite: leaving a project gives the item to the site, one by one or in bulk.
func TestDetachNeedsTheSite(t *testing.T) {
	e := newAPI(t)
	id := e.id(itemsURL, map[string]any{"kind": "tool", "name": "Scie", "site_id": "paris", "project_id": "p1"})
	e.grant(PermRead)
	e.authz.Grant(testenv.User, PermUpdate, onProject("p1"))
	e.authz.Grant(other, PermUpdate, onSite("paris"))
	bulk := map[string]any{"ids": []string{id}, "action": "update", "patch": map[string]any{"project_id": ""}}
	e.expect(http.StatusForbidden, http.MethodPatch, itemsURL+"/"+id, map[string]any{"project_id": ""})
	if rs := e.bulk(bulk); rs[0].Error != "forbidden" {
		t.Fatalf("bulk %+v", rs)
	}
	e.user = other
	if rs := e.bulk(bulk); !rs[0].OK {
		t.Fatalf("bulk on the site %+v", rs)
	}
	e.expect(http.StatusOK, http.MethodPatch, itemsURL+"/"+id, map[string]any{"project_id": ""})
}

func TestReservationsAPI(t *testing.T) {
	e := newAPI(t)
	id := e.id("/v1/inventory/items", map[string]any{"kind": "consumable", "name": "Sweat blanc", "site_id": "paris", "unit": "piece",
		"quantity": 10})
	base := "/v1/inventory/items/" + id + "/reservations"

	r := e.expect(http.StatusOK, http.MethodPost, base, map[string]any{"key": "order/1", "quantity": 6}).m()
	if r["held"] != float64(6) || r["item"].(map[string]any)["reserved"] != float64(6) {
		t.Fatal(r)
	}
	if e.lastCheck() != PermStockReserve+" atl:inventory:paris:stock/"+id {
		t.Fatal(e.lastCheck())
	}
	e.expect(http.StatusConflict, http.MethodPost, base, map[string]any{"key": "order/2", "quantity": 6})
	r = e.expect(http.StatusOK, http.MethodPost, base, map[string]any{"key": "order/2", "quantity": 6, "partial": true}).m()
	if r["held"] != float64(4) || r["short"] != float64(2) {
		t.Fatal(r)
	}
	e.expect(http.StatusUnprocessableEntity, http.MethodPost, base, map[string]any{"key": "", "quantity": 1})
	e.expect(http.StatusBadRequest, http.MethodPost, base, "x")
	e.expect(http.StatusNotFound, http.MethodPost, "/v1/inventory/items/missing/reservations", map[string]any{"key": "k", "quantity": 1})
	e.expect(http.StatusConflict, http.MethodPost, "/v1/inventory/items/"+id+"/movements", map[string]any{"type": "out", "quantity": 1})

	var list struct {
		Items     []item.Reservation `json:"items"`
		Available float64            `json:"available"`
	}
	e.expect(http.StatusOK, http.MethodGet, base, nil).json(&list)
	if len(list.Items) != 2 || list.Available != 0 {
		t.Fatalf("reservations %+v", list)
	}
	e.expect(http.StatusNotFound, http.MethodPost, base+"/consume", map[string]any{"key": "missing"})
	r = e.expect(http.StatusOK, http.MethodPost, base+"/consume", map[string]any{"key": "order/1", "reason": "livraison"}).m()
	if r["movement"].(map[string]any)["reference"] != "order/1" || r["item"].(map[string]any)["quantity"] != float64(4) {
		t.Fatal(r)
	}
	r = e.expect(http.StatusOK, http.MethodPost, base+"/release", map[string]any{"key": "order/2"}).m()
	if _, held := r["reserved"]; held {
		t.Fatalf("still reserved %v", r)
	}
	e.expect(http.StatusOK, http.MethodPost, base+"/release", map[string]any{"key": "order/2"})
	e.expect(http.StatusUnprocessableEntity, http.MethodPost, base+"/release", map[string]any{})
	e.expect(http.StatusOK, http.MethodGet, base, nil)
}

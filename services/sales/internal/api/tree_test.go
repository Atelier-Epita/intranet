package api

import (
	"net/http"
	"net/http/httptest"
	"strings"
	"testing"
	"time"

	"go.mongodb.org/mongo-driver/v2/bson"

	"github.com/Atelier-Epita/intranet/pkg/authzclient"
	"github.com/Atelier-Epita/intranet/pkg/ids"
	"github.com/Atelier-Epita/intranet/pkg/principal"
	"github.com/Atelier-Epita/intranet/pkg/testkit"
	"github.com/Atelier-Epita/intranet/services/sales/internal/catalog"
	"github.com/Atelier-Epita/intranet/services/sales/internal/order"
	"github.com/Atelier-Epita/intranet/services/sales/internal/store"
	"github.com/Atelier-Epita/intranet/services/sales/internal/testenv"
)

func TestCatalogueTreeAPI(t *testing.T) {
	x := newHarness(t)
	var a, b catalog.Category
	x.expect(x.Call(http.MethodPost, "/v1/sales/categories", seller, map[string]any{"name": "Broderies"}), http.StatusCreated, &a)
	x.expect(x.Call(http.MethodPost, "/v1/sales/categories", seller, map[string]any{"name": "Sweats", "parent_id": "",
		"option_groups": []map[string]any{{"category_id": a.ID, "max": 1}}, "fields": []map[string]any{{"key": "logo", "label": "Logo", "type": "image"}}}),
		http.StatusCreated, &b)
	w := x.Call(http.MethodGet, "/v1/sales/categories/"+a.ID, reader, nil)
	for _, part := range []string{`"parent_id":""`, `"option_groups":[]`, `"fields":[]`, `"tasks":[]`, `"vat_rate_bp":null`} {
		if !strings.Contains(w.Body.String(), part) {
			t.Errorf("category without %s: %s", part, w.Body)
		}
	}
	var eff catalog.Effective
	x.expect(x.Call(http.MethodGet, "/v1/sales/categories/"+b.ID+"/effective", reader, nil), http.StatusOK, &eff)
	if len(eff.OptionGroups) != 1 || eff.OptionGroups[0].Name != "Broderies" || len(eff.Fields) != 1 {
		t.Fatalf("effective %+v", eff)
	}
	x.expect(x.Call(http.MethodGet, "/v1/sales/categories/"+b.ID+"/effective", testenv.Stranger, nil), http.StatusForbidden, nil)

	var ps [3]catalog.Product
	for i, sku := range []string{"A", "B", "C"} {
		x.expect(x.Call(http.MethodPost, "/v1/sales/products", seller, map[string]any{"sku": sku, "name": sku, "kind": "good", "vat_rate_bp": 2000,
			"category_id": b.ID, "position": 3 - i}), http.StatusCreated, &ps[i])
	}
	var conf catalog.Configuration
	x.expect(x.Call(http.MethodGet, "/v1/sales/products/"+ps[0].ID+"/configuration", reader, nil), http.StatusOK, &conf)
	if len(conf.Fields) != 1 || len(conf.OptionGroups) != 1 {
		t.Fatalf("configuration %+v", conf)
	}
	x.expect(x.Call(http.MethodGet, "/v1/sales/products/"+ids.New()+"/configuration", reader, nil), http.StatusNotFound, nil)

	var got string
	for cursor := ""; ; {
		var page listPage[catalog.Product]
		x.expect(x.Call(http.MethodGet, "/v1/sales/products?limit=1&category_id="+b.ID+"&cursor="+cursor, reader, nil), http.StatusOK, &page)
		for _, p := range page.Items {
			got += p.SKU
		}
		if cursor = page.NextCursor; cursor == "" {
			break
		}
	}
	if got != "CBA" {
		t.Fatalf("position order %s", got)
	}

	move := map[string]any{"categories": []map[string]any{{"id": a.ID, "version": 1, "parent_id": b.ID, "position": 1}},
		"products": []map[string]any{{"id": ps[0].ID, "version": 1, "category_id": "", "position": 0}}}
	x.expect(x.Call(http.MethodPost, "/v1/sales/catalogue/arrange", reader, move), http.StatusForbidden, nil)
	var out catalog.Arranged
	x.expect(x.Call(http.MethodPost, "/v1/sales/catalogue/arrange", seller, move), http.StatusOK, &out)
	if out.Categories[0].ParentID != b.ID || out.Products[0].Version != 2 {
		t.Fatalf("arranged %+v", out)
	}
	x.expect(x.Call(http.MethodPost, "/v1/sales/catalogue/arrange", seller, move), http.StatusConflict, nil)
	var page listPage[catalog.Product]
	x.expect(x.Call(http.MethodGet, "/v1/sales/products?category_id=none", reader, nil), http.StatusOK, &page)
	if len(page.Items) != 1 || page.Items[0].SKU != "A" {
		t.Fatalf("without category %+v", page.Items)
	}

	// An import changes neither the options nor the position.
	x.expect(x.upload("/v1/sales/products/import", seller, "sku,name,price\nB,Bé,12\n"), http.StatusOK, nil)
	var p catalog.Product
	x.expect(x.Call(http.MethodGet, "/v1/sales/products/"+ps[1].ID, reader, nil), http.StatusOK, &p)
	if p.Position != 2 {
		t.Fatalf("imported %+v", p)
	}
}

func TestProjectAndPlanAPI(t *testing.T) {
	x := newHarness(t)
	p := x.service(t)
	var o orderBody
	x.expect(x.Call(http.MethodPost, "/v1/sales/orders", seller, orderBodyOf("paris", p.ID, 2)), http.StatusCreated, &o)
	path := "/v1/sales/orders/" + o.ID
	x.expect(x.Call(http.MethodPost, path+"/project", seller, nil), http.StatusConflict, nil)
	x.expect(x.Call(http.MethodPost, path+"/status", seller, map[string]string{"status": "confirmed"}), http.StatusOK, &o)
	if !o.Capabilities["project"] {
		t.Fatalf("capabilities %v", o.Capabilities)
	}
	x.expect(x.Call(http.MethodPost, path+"/project", reader, nil), http.StatusForbidden, nil)
	x.expect(x.Call(http.MethodPost, path+"/project", seller, "{"), http.StatusBadRequest, nil)
	x.expect(x.Call(http.MethodPost, path+"/project", seller, map[string]any{"preset_id": ids.New()}), http.StatusCreated, &o)
	if o.Status != "in_production" || o.Capabilities["project"] {
		t.Fatalf("project %+v", o)
	}
	if _, ok := o.Capabilities["sync"]; ok {
		t.Fatal("production is synced from the project")
	}
	var plan order.Plan
	x.expect(x.Call(http.MethodGet, path+"/plan", reader, nil), http.StatusOK, &plan)
	if plan.OrderID != o.ID || len(plan.Lines) != 1 || plan.Status != "in_production" {
		t.Fatalf("plan %+v", plan)
	}
	x.expect(x.Call(http.MethodGet, path+"/plan", testenv.Stranger, nil), http.StatusForbidden, nil)
	if err := x.env.Orders.SyncProduction(testkit.As(seller), order.ProductionEvent{OrderID: o.ID, ProjectID: x.env.Projects.IDs[0], Items: 2, Done: 1,
		Percent: 50, At: x.env.Clock.Now()}); err != nil {
		t.Fatal(err)
	}
	var view struct {
		Production *order.Production `json:"production"`
	}
	x.expect(x.Call(http.MethodGet, path, reader, nil), http.StatusOK, &view)
	if view.Production == nil || view.Production.Done != 1 {
		t.Fatalf("production %+v", view.Production)
	}
}

func (x *harness) attachment(user, owner, action string) *httptest.ResponseRecorder {
	return x.Call(http.MethodPost, "/internal/v1/attachments/authorize", user, map[string]any{"owner": owner, "action": action})
}

func TestAttachments(t *testing.T) {
	x := newHarness(t)
	ctx := testkit.As(seller)
	const maker = "00000000-0000-4000-8000-0000000000d4"
	p := x.service(t)
	var o orderBody
	x.expect(x.Call(http.MethodPost, "/v1/sales/orders", seller, orderBodyOf("paris", p.ID, 1)), http.StatusCreated, &o)
	owner := "atl:sales:paris:order/" + o.ID
	project := ids.New()
	x.authz.Grant(maker, PermItemRead, authzclient.Scope{Projects: []string{project}})
	x.expect(x.attachment(seller, owner, "write"), http.StatusNoContent, nil)
	x.expect(x.attachment(reader, owner, "read"), http.StatusNoContent, nil)
	x.expect(x.attachment(reader, owner, "write"), http.StatusForbidden, nil)
	x.expect(x.attachment(maker, owner, "read"), http.StatusForbidden, nil)
	if _, err := x.env.Store.Orders.UpdateByID(ctx, o.ID, bson.D{{Key: "$set", Value: bson.D{{Key: "project_id", Value: project}}}}); err != nil {
		t.Fatal(err)
	}
	x.expect(x.attachment(maker, owner, "read"), http.StatusNoContent, nil)
	x.expect(x.attachment(maker, owner, "write"), http.StatusForbidden, nil)
	x.expect(x.attachment(testenv.Stranger, owner, "read"), http.StatusForbidden, nil)
	x.expect(x.attachment(seller, "atl:sales:lyon:order/"+o.ID, "read"), http.StatusNotFound, nil)
	x.expect(x.attachment(seller, "atl:sales:paris:order/"+ids.New(), "read"), http.StatusNotFound, nil)
	x.expect(x.attachment(seller, "atl:sales:paris:product/"+p.ID, "read"), http.StatusNotFound, nil)

	// The files of the former items follow the permissions of projects.
	item := ids.New()
	if _, err := x.env.Store.Legacy[store.LegacyItems].InsertOne(ctx, bson.M{"_id": item, "site_id": "paris", "project_id": project}); err != nil {
		t.Fatal(err)
	}
	x.expect(x.attachment(maker, "atl:sales:paris:item/"+item, "read"), http.StatusNoContent, nil)
	x.expect(x.attachment(maker, "atl:sales:paris:item/"+item, "write"), http.StatusForbidden, nil)
	x.expect(x.attachment(maker, "atl:sales:lyon:item/"+item, "read"), http.StatusNotFound, nil)
	x.expect(x.attachment(maker, "atl:sales:paris:item/"+ids.New(), "read"), http.StatusNotFound, nil)
}

func TestLegacyProductionIsReservedToServices(t *testing.T) {
	x := newHarness(t)
	const service = "service:projects"
	x.User = func(user string) principal.Principal {
		if user == service {
			return principal.Principal{Kind: principal.KindService, ID: "projects"}
		}
		return testkit.User(user)
	}
	at := time.Date(2026, 5, 4, 3, 2, 1, 0, time.UTC)
	for _, id := range []string{"A", "B", "C"} {
		if _, err := x.env.Store.Legacy[store.LegacyTasks].InsertOne(t.Context(), bson.M{"_id": id, "version": int64(2), "created_at": at,
			"asset_ids": bson.A{"x"}, "detail": bson.D{{Key: "code", Value: "P-1"}}}); err != nil {
			t.Fatal(err)
		}
	}
	const path = "/internal/v1/production/legacy?collection="
	x.expect(x.Call(http.MethodGet, path+"tasks", "", nil), http.StatusUnauthorized, nil)
	x.expect(x.Call(http.MethodGet, path+"tasks", seller, nil), http.StatusForbidden, nil)
	x.expect(x.Call(http.MethodGet, path+"orders", service, nil), http.StatusUnprocessableEntity, nil)
	type page struct {
		Items []map[string]any `json:"items"`
		Next  string           `json:"next"`
	}
	var got page
	x.expect(x.Call(http.MethodGet, path+"tasks&limit=2", service, nil), http.StatusOK, &got)
	if len(got.Items) != 2 || got.Next != "B" || got.Items[0]["_id"] != "A" || got.Items[0]["id"] != "A" || got.Items[0]["created_at"] != "2026-05-04T03:02:01Z" ||
		got.Items[0]["detail"].(map[string]any)["code"] != "P-1" {
		t.Fatalf("first page %+v", got)
	}
	x.expect(x.Call(http.MethodGet, path+"tasks&after=B", service, nil), http.StatusOK, &got)
	if len(got.Items) != 1 || got.Next != "" {
		t.Fatalf("last page %+v", got)
	}
	x.expect(x.Call(http.MethodGet, path+"events", service, nil), http.StatusOK, &got)
	if got.Items == nil || len(got.Items) != 0 {
		t.Fatalf("empty collection %+v", got)
	}
	if x.Call(http.MethodGet, "/v1/sales/items", seller, nil).Code != http.StatusNotFound {
		t.Fatal("items are served by projects")
	}
}

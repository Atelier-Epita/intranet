package api

import (
	"net/http"
	"slices"
	"strings"
	"testing"

	"github.com/Atelier-Epita/intranet/pkg/ids"
	"github.com/Atelier-Epita/intranet/services/sales/internal/catalog"
	"github.com/Atelier-Epita/intranet/services/sales/internal/testenv"
)

const (
	seller = testenv.Seller
	reader = testenv.Reader
)

func categoryBody() map[string]any {
	return map[string]any{"name": "Vêtements", "attributes": []map[string]any{
		{"key": "size", "label": "Taille", "type": "enum", "required": true, "options": []string{"S", "M", "L"}},
	}}
}

func productBody(sku, categoryID string) map[string]any {
	return map[string]any{"sku": sku, "name": "Polo " + sku, "kind": "good", "price_cents": 1500, "vat_rate_bp": 2000,
		"active": true, "category_id": categoryID, "attributes": map[string]string{"size": "M"}}
}

func TestPermissions(t *testing.T) {
	x := newHarness(t)
	x.expect(x.Call(http.MethodGet, "/v1/sales/products", "", nil), http.StatusUnauthorized, nil)
	x.expect(x.Call(http.MethodGet, "/v1/sales/products", testenv.Stranger, nil), http.StatusForbidden, nil)
	x.expect(x.Call(http.MethodGet, "/v1/sales/products", reader, nil), http.StatusOK, nil)
	x.expect(x.Call(http.MethodGet, "/v1/sales/products?deleted=true", reader, nil), http.StatusForbidden, nil)
	x.expect(x.Call(http.MethodPost, "/v1/sales/products", reader, productBody("A", "")), http.StatusForbidden, nil)
	x.expect(x.Call(http.MethodPost, "/v1/sales/categories", reader, categoryBody()), http.StatusForbidden, nil)
	x.expect(x.Call(http.MethodPost, "/v1/sales/products/bulk", reader, map[string]any{"ids": []string{ids.New()}, "action": "delete"}),
		http.StatusForbidden, nil)
	x.expect(x.Call(http.MethodGet, "/v1/sales/products/export.csv", testenv.Stranger, nil), http.StatusForbidden, nil)
	x.expect(x.upload("/v1/sales/products/import", reader, "sku,name,price\nA,A,1\n"), http.StatusForbidden, nil)
	x.authz.Fail = true
	x.expect(x.Call(http.MethodGet, "/v1/sales/categories", reader, nil), http.StatusServiceUnavailable, nil)
	x.authz.Fail = false
	for _, check := range x.authz.Checks() {
		if !strings.HasSuffix(check, " atl:sales:*:product/*") {
			t.Fatalf("permission checked: %s", check)
		}
	}
}

func TestCategoriesAPI(t *testing.T) {
	x := newHarness(t)
	var c catalog.Category
	x.expect(x.Call(http.MethodPost, "/v1/sales/categories", seller, categoryBody()), http.StatusCreated, &c)
	x.expect(x.Call(http.MethodPost, "/v1/sales/categories", seller, map[string]any{"name": ""}), http.StatusUnprocessableEntity, nil)
	x.expect(x.Call(http.MethodGet, "/v1/sales/categories/"+c.ID, reader, nil), http.StatusOK, nil)
	x.expect(x.Call(http.MethodGet, "/v1/sales/categories/nope", reader, nil), http.StatusNotFound, nil)
	body := categoryBody()
	body["name"] = "Textile"
	x.expect(x.Call(http.MethodPut, "/v1/sales/categories/"+c.ID, seller, body), http.StatusOK, &c)
	x.expect(x.Call(http.MethodPut, "/v1/sales/categories/"+c.ID, seller, "{"), http.StatusBadRequest, nil)
	var list listPage[catalog.Category]
	x.expect(x.Call(http.MethodGet, "/v1/sales/categories?limit=1", reader, nil), http.StatusOK, &list)
	if len(list.Items) != 1 || list.Items[0].Name != "Textile" {
		t.Fatalf("list: %+v", list)
	}
	x.expect(x.Call(http.MethodGet, "/v1/sales/categories?cursor=bad", reader, nil), http.StatusBadRequest, nil)
	x.expect(x.Call(http.MethodDelete, "/v1/sales/categories/"+c.ID, seller, nil), http.StatusNoContent, nil)
	x.expect(x.Call(http.MethodGet, "/v1/sales/categories?deleted=true", seller, nil), http.StatusOK, &list)
	if len(list.Items) != 1 {
		t.Fatalf("trash: %+v", list)
	}
	x.expect(x.Call(http.MethodPost, "/v1/sales/categories/"+c.ID+"/restore", reader, nil), http.StatusForbidden, nil)
	x.expect(x.Call(http.MethodPost, "/v1/sales/categories/"+c.ID+"/restore", seller, nil), http.StatusOK, &c)
	x.expect(x.Call(http.MethodPost, "/v1/sales/categories/"+c.ID+"/restore", seller, nil), http.StatusNotFound, nil)
}

func TestProductsAPI(t *testing.T) {
	x := newHarness(t)
	var c catalog.Category
	x.expect(x.Call(http.MethodPost, "/v1/sales/categories", seller, categoryBody()), http.StatusCreated, &c)
	var p catalog.Product
	x.expect(x.Call(http.MethodPost, "/v1/sales/products", seller, productBody("polo-m", c.ID)), http.StatusCreated, &p)
	if p.SKU != "POLO-M" || p.Version != 1 {
		t.Fatalf("create: %+v", p)
	}
	x.expect(x.Call(http.MethodPost, "/v1/sales/products", seller, productBody("POLO-M", c.ID)), http.StatusConflict, nil)
	bad := productBody("x", c.ID)
	bad["attributes"] = map[string]string{"size": "XXL"}
	x.expect(x.Call(http.MethodPost, "/v1/sales/products", seller, bad), http.StatusUnprocessableEntity, nil)
	x.expect(x.Call(http.MethodPost, "/v1/sales/products", seller, "{"), http.StatusBadRequest, nil)
	x.expect(x.Call(http.MethodGet, "/v1/sales/products/"+p.ID, reader, nil), http.StatusOK, nil)
	x.expect(x.Call(http.MethodGet, "/v1/sales/products/"+ids.New(), reader, nil), http.StatusNotFound, nil)

	body := productBody("POLO-M", c.ID)
	body["name"] = "Polo navy"
	x.expect(x.Call(http.MethodPut, "/v1/sales/products/"+p.ID, seller, body), http.StatusOK, &p)
	x.expect(x.Call(http.MethodPut, "/v1/sales/products/"+p.ID, reader, body), http.StatusForbidden, nil)
	x.expect(x.Call(http.MethodPut, "/v1/sales/products/"+p.ID, seller, "{"), http.StatusBadRequest, nil)

	var other catalog.Product
	x.expect(x.Call(http.MethodPost, "/v1/sales/products", seller, map[string]any{"sku": "SRV", "name": "Digitalisation",
		"kind": "service", "price_cents": 3000, "vat_rate_bp": 2000}), http.StatusCreated, &other)
	var list listPage[catalog.Product]
	for query, want := range map[string]int{
		"": 2, "?q=navy": 1, "?kind=service": 1, "?active=true": 1, "?category_id=" + c.ID: 1, "?limit=1": 1,
	} {
		x.expect(x.Call(http.MethodGet, "/v1/sales/products"+query, reader, nil), http.StatusOK, &list)
		if len(list.Items) != want {
			t.Errorf("list %q: %d items, want %d", query, len(list.Items), want)
		}
	}
	x.expect(x.Call(http.MethodGet, "/v1/sales/products?kind=car", reader, nil), http.StatusUnprocessableEntity, nil)
	x.expect(x.Call(http.MethodGet, "/v1/sales/products?limit=0&cursor=x", reader, nil), http.StatusBadRequest, nil)

	var bulk struct {
		Results []catalog.BulkResult `json:"results"`
	}
	x.expect(x.Call(http.MethodPost, "/v1/sales/products/bulk", seller, map[string]any{"ids": []string{p.ID, other.ID}, "action": "deactivate"}),
		http.StatusOK, &bulk)
	if len(bulk.Results) != 2 || !bulk.Results[0].OK {
		t.Fatalf("bulk: %+v", bulk)
	}
	x.expect(x.Call(http.MethodPost, "/v1/sales/products/bulk", seller, map[string]any{"ids": []string{}, "action": "delete"}),
		http.StatusUnprocessableEntity, nil)
	x.expect(x.Call(http.MethodDelete, "/v1/sales/products/"+other.ID, reader, nil), http.StatusForbidden, nil)
	x.expect(x.Call(http.MethodDelete, "/v1/sales/products/"+other.ID, seller, nil), http.StatusNoContent, nil)
	x.expect(x.Call(http.MethodGet, "/v1/sales/products?deleted=true", seller, nil), http.StatusOK, &list)
	if len(list.Items) != 1 {
		t.Fatalf("trash: %+v", list)
	}
	x.expect(x.Call(http.MethodPost, "/v1/sales/products/"+other.ID+"/restore", reader, nil), http.StatusForbidden, nil)
	x.expect(x.Call(http.MethodPost, "/v1/sales/products/"+other.ID+"/restore", seller, nil), http.StatusOK, nil)
	x.expect(x.Call(http.MethodPost, "/v1/sales/products/"+other.ID+"/restore", seller, nil), http.StatusNotFound, nil)
}

func TestAssetsAPI(t *testing.T) {
	x := newHarness(t)
	var p catalog.Product
	x.expect(x.Call(http.MethodPost, "/v1/sales/products", seller, map[string]any{"sku": "DOS", "name": "Dos", "kind": "design", "vat_rate_bp": 2000}),
		http.StatusCreated, &p)
	base := "/v1/sales/products/" + p.ID + "/assets"
	var a catalog.Asset
	x.expect(x.Call(http.MethodPost, base, seller, map[string]any{"file_id": ids.New(), "name": "dos.dst", "role": "design", "scope": "order"}),
		http.StatusCreated, &a)
	x.expect(x.Call(http.MethodPost, base, reader, map[string]any{"file_id": ids.New(), "name": "x", "role": "design"}), http.StatusForbidden, nil)
	x.expect(x.Call(http.MethodPost, base, seller, map[string]any{"file_id": "x", "name": "x", "role": "design"}), http.StatusUnprocessableEntity, nil)
	x.expect(x.Call(http.MethodPost, base, seller, "{"), http.StatusBadRequest, nil)
	x.expect(x.Call(http.MethodPost, "/v1/sales/products/"+ids.New()+"/assets", seller, map[string]any{"file_id": ids.New(), "name": "x", "role": "design"}),
		http.StatusNotFound, nil)
	var list listPage[catalog.Asset]
	x.expect(x.Call(http.MethodGet, base, reader, nil), http.StatusOK, &list)
	if len(list.Items) != 1 {
		t.Fatalf("list: %+v", list)
	}
	x.expect(x.Call(http.MethodGet, base+"?cursor=x", reader, nil), http.StatusBadRequest, nil)
	x.expect(x.Call(http.MethodGet, base, testenv.Stranger, nil), http.StatusForbidden, nil)
	x.expect(x.Call(http.MethodPatch, base+"/"+a.ID, seller, map[string]any{"name": "Dos", "role": "design", "scope": "unit"}), http.StatusOK, &a)
	if a.Scope != "unit" {
		t.Fatalf("patch: %+v", a)
	}
	x.expect(x.Call(http.MethodPatch, base+"/"+a.ID, seller, "{"), http.StatusBadRequest, nil)
	x.expect(x.Call(http.MethodPatch, base+"/"+ids.New(), seller, map[string]any{"name": "x", "role": "design"}), http.StatusNotFound, nil)
	x.expect(x.Call(http.MethodDelete, base+"/"+a.ID, reader, nil), http.StatusForbidden, nil)
	x.expect(x.Call(http.MethodDelete, base+"/"+a.ID, seller, nil), http.StatusNoContent, nil)
	x.expect(x.Call(http.MethodDelete, base+"/"+a.ID, seller, nil), http.StatusNotFound, nil)
	if !slices.Contains(x.authz.Checks(), PermAssetRead+" atl:sales:*:asset/*") {
		t.Fatal("asset permission not checked")
	}
}

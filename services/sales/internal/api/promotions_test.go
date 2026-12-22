package api

import (
	"net/http"
	"testing"

	"github.com/Atelier-Epita/intranet/services/sales/internal/testenv"
)

type promotionBody struct {
	ID     string `json:"id"`
	Name   string `json:"name"`
	Code   string `json:"code"`
	Active bool   `json:"active"`
	Value  int64  `json:"value"`
}

func TestPromotionsAPI(t *testing.T) {
	x := newHarness(t)
	in := map[string]any{"name": "Rentrée", "code": "rentree", "kind": "percent", "value": 1000, "scope": "order", "active": true}
	x.expect(x.Call(http.MethodPost, "/v1/sales/promotions", testenv.Reader, in), http.StatusForbidden, nil)
	x.expect(x.Call(http.MethodPost, "/v1/sales/promotions", "", in), http.StatusUnauthorized, nil)
	x.expect(x.Call(http.MethodPost, "/v1/sales/promotions", testenv.Seller, map[string]any{"name": "x"}), http.StatusUnprocessableEntity, nil)
	var p promotionBody
	x.expect(x.Call(http.MethodPost, "/v1/sales/promotions", testenv.Seller, in), http.StatusCreated, &p)
	if p.Code != "RENTREE" || !p.Active || p.Value != 1000 {
		t.Fatalf("created %+v", p)
	}
	x.expect(x.Call(http.MethodPost, "/v1/sales/promotions", testenv.Seller, in), http.StatusConflict, nil)

	path := "/v1/sales/promotions/" + p.ID
	x.expect(x.Call(http.MethodGet, path, testenv.Reader, nil), http.StatusOK, &p)
	x.expect(x.Call(http.MethodGet, "/v1/sales/promotions/nope", testenv.Seller, nil), http.StatusNotFound, nil)
	in["value"], in["code"] = 1500, ""
	x.expect(x.Call(http.MethodPut, path, testenv.Reader, in), http.StatusForbidden, nil)
	x.expect(x.Call(http.MethodPut, path, testenv.Seller, in), http.StatusOK, &p)
	if p.Value != 1500 || p.Code != "" {
		t.Fatalf("updated %+v", p)
	}

	var list listPage[promotionBody]
	x.expect(x.Call(http.MethodGet, "/v1/sales/promotions?active=true&q=rent", testenv.Reader, nil), http.StatusOK, &list)
	if len(list.Items) != 1 {
		t.Fatalf("list %+v", list)
	}
	x.expect(x.Call(http.MethodGet, "/v1/sales/promotions?active=maybe", testenv.Reader, nil), http.StatusUnprocessableEntity, nil)
	x.expect(x.Call(http.MethodGet, "/v1/sales/promotions?deleted=true", testenv.Reader, nil), http.StatusForbidden, nil)

	x.expect(x.Call(http.MethodDelete, path, testenv.Reader, nil), http.StatusForbidden, nil)
	x.expect(x.Call(http.MethodDelete, path, testenv.Seller, nil), http.StatusNoContent, nil)
	x.expect(x.Call(http.MethodGet, path, testenv.Seller, nil), http.StatusNotFound, nil)
	x.expect(x.Call(http.MethodGet, "/v1/sales/promotions?deleted=true", testenv.Seller, nil), http.StatusOK, &list)
	if len(list.Items) != 1 {
		t.Fatalf("trash %+v", list)
	}
	x.expect(x.Call(http.MethodPost, path+"/restore", testenv.Seller, nil), http.StatusOK, &p)
	x.expect(x.Call(http.MethodGet, path, testenv.Seller, nil), http.StatusOK, nil)
}

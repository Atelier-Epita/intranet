package financeclient

import (
	"context"
	"encoding/json"
	"net/http"
	"net/http/httptest"
	"testing"

	"github.com/Atelier-Epita/intranet/pkg/principal"
	"github.com/Atelier-Epita/intranet/pkg/problem"
	"github.com/Atelier-Epita/intranet/services/sales/internal/order"
)

func newServer(t *testing.T, h http.HandlerFunc) *Client {
	t.Helper()
	srv := httptest.NewServer(h)
	t.Cleanup(srv.Close)
	return New(srv.URL + "/")
}

func caller() context.Context {
	return principal.WithToken(principal.WithContext(context.Background(), principal.Principal{ID: "u", Kind: principal.KindUser, RequestID: "rid"}), "tok")
}

func TestCreateDocuments(t *testing.T) {
	var got struct {
		Path, Token, Request string
		Body                 order.DocInput
	}
	c := newServer(t, func(w http.ResponseWriter, r *http.Request) {
		got.Path, got.Token, got.Request = r.URL.Path, r.Header.Get(principal.Header), r.Header.Get("X-Request-Id")
		_ = json.NewDecoder(r.Body).Decode(&got.Body)
		w.WriteHeader(http.StatusCreated)
		_, _ = w.Write([]byte(`{"id":"q1","number":"D-1","status":"draft","totals":{"gross_cents":1200}}`))
	})
	in := order.DocInput{SiteID: "paris", OrderID: "o1", Subject: "Commande", Lines: []order.FinanceLine{
		{Kind: order.AdjustmentKind, Description: "Remise", Quantity: -1000, UnitPriceCents: 100, VATRateBP: 2000}}}
	doc, err := c.CreateQuote(caller(), in)
	if err != nil || doc != (order.Doc{ID: "q1", Number: "D-1", Status: "draft", GrossCents: 1200}) {
		t.Fatalf("quote %+v %v", doc, err)
	}
	if got.Path != "/v1/finance/quotes" || got.Token != "tok" || got.Request != "rid" || got.Body.OrderID != "o1" ||
		len(got.Body.Lines) != 1 || got.Body.Lines[0].Kind != "adjustment" {
		t.Fatalf("request %+v", got)
	}
	if _, err := c.CreateInvoice(caller(), in); err != nil || got.Path != "/v1/finance/invoices" {
		t.Fatalf("invoice %v %s", err, got.Path)
	}
}

func TestErrorsAreMapped(t *testing.T) {
	status, body := http.StatusOK, ""
	c := newServer(t, func(w http.ResponseWriter, _ *http.Request) {
		w.WriteHeader(status)
		_, _ = w.Write([]byte(body))
	})
	for _, tc := range []struct {
		status int
		body   string
		want   int
		code   string
	}{
		{http.StatusForbidden, "", http.StatusForbidden, "forbidden"},
		{http.StatusUnauthorized, "", http.StatusForbidden, "forbidden"},
		{http.StatusNotFound, "", http.StatusBadGateway, ""},
		{http.StatusInternalServerError, "", http.StatusServiceUnavailable, ""},
		{http.StatusTooManyRequests, "", http.StatusServiceUnavailable, ""},
		{http.StatusUnprocessableEntity, `{"code":"validation_failed","fields":{"lines[0].quantity":"range"}}`, http.StatusConflict, "finance_rejected"},
		{http.StatusConflict, `not json`, http.StatusConflict, "finance_rejected"},
		{http.StatusOK, `not json`, http.StatusBadGateway, ""},
	} {
		status, body = tc.status, tc.body
		_, err := c.CreateInvoice(caller(), order.DocInput{})
		p := problem.From(err)
		if err == nil || p.Status != tc.want || tc.code != "" && p.Code != tc.code {
			t.Errorf("%d %q: %+v", tc.status, tc.body, p)
		}
		if tc.code == "finance_rejected" && tc.body[0] == '{' && p.Fields["lines[0].quantity"] != "range" {
			t.Errorf("fields lost: %+v", p)
		}
	}
}

func TestCheckCustomer(t *testing.T) {
	status := http.StatusOK
	var path string
	c := newServer(t, func(w http.ResponseWriter, r *http.Request) {
		path = r.URL.Path
		w.WriteHeader(status)
	})
	if err := c.CheckCustomer(caller(), "c1"); err != nil || path != "/v1/finance/customers/c1" {
		t.Fatalf("known customer: %v %s", err, path)
	}
	status = http.StatusNotFound
	if err := c.CheckCustomer(caller(), "c2"); problem.From(err).Status != http.StatusNotFound {
		t.Fatalf("unknown customer: %v", err)
	}
	down := New("http://127.0.0.1:1")
	if err := down.CheckCustomer(caller(), "c"); problem.From(err).Status != http.StatusServiceUnavailable {
		t.Fatalf("unreachable finance: %v", err)
	}
}

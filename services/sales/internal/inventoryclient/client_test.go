package inventoryclient

import (
	"context"
	"encoding/json"
	"net/http"
	"net/http/httptest"
	"testing"

	"github.com/Atelier-Epita/intranet/pkg/principal"
	"github.com/Atelier-Epita/intranet/pkg/problem"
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

func TestReserveReleaseAndConsume(t *testing.T) {
	var got struct {
		Method, Path, Token, Request string
		Body                         map[string]any
	}
	c := newServer(t, func(w http.ResponseWriter, r *http.Request) {
		got.Method, got.Path, got.Token, got.Request = r.Method, r.URL.EscapedPath(), r.Header.Get(principal.Header), r.Header.Get("X-Request-Id")
		got.Body = nil
		_ = json.NewDecoder(r.Body).Decode(&got.Body)
		_, _ = w.Write([]byte(`{"key":"sales:order/o/line/l","requested":5,"held":3,"short":2}`))
	})

	h, err := c.Reserve(caller(), "item/1", "sales:order/o/line/l", 5, "Commande C-1")
	if err != nil || h.Held != 3 || h.Short != 2 || h.Requested != 5 {
		t.Fatalf("reserve %+v %v", h, err)
	}
	if got.Method != http.MethodPost || got.Path != "/v1/inventory/items/item%2F1/reservations" || got.Token != "tok" || got.Request != "rid" ||
		got.Body["key"] != "sales:order/o/line/l" || got.Body["quantity"] != float64(5) || got.Body["partial"] != true || got.Body["reason"] != "Commande C-1" {
		t.Fatalf("reserve request %+v", got)
	}

	if err := c.Release(caller(), "i1", "k"); err != nil || got.Path != "/v1/inventory/items/i1/reservations/release" || got.Body["key"] != "k" {
		t.Fatalf("release %v %+v", err, got)
	}
	if err := c.Consume(caller(), "i1", "k", "Livraison"); err != nil || got.Path != "/v1/inventory/items/i1/reservations/consume" || got.Body["reason"] != "Livraison" {
		t.Fatalf("consume %v %+v", err, got)
	}
}

func TestConsumingWhatIsNotReservedIsNotAnError(t *testing.T) {
	c := newServer(t, func(w http.ResponseWriter, _ *http.Request) {
		w.WriteHeader(http.StatusNotFound)
		_, _ = w.Write([]byte(`{"code":"reservation_not_found"}`))
	})
	if err := c.Consume(caller(), "i1", "k", ""); err != nil {
		t.Fatalf("missing reservation: %v", err)
	}
	if err := c.Release(caller(), "i1", "k"); problem.From(err).Code != "reservation_not_found" {
		t.Fatalf("release keeps the code: %v", err)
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
		{http.StatusNotFound, "", http.StatusNotFound, "inventory_not_found"},
		{http.StatusNotFound, `{"code":"item_not_found"}`, http.StatusNotFound, "item_not_found"},
		{http.StatusInternalServerError, "", http.StatusServiceUnavailable, ""},
		{http.StatusTooManyRequests, "", http.StatusServiceUnavailable, ""},
		{http.StatusConflict, `{"code":"not_consumable"}`, http.StatusConflict, "not_consumable"},
		{http.StatusConflict, `not json`, http.StatusConflict, "inventory_rejected"},
		{http.StatusOK, `not json`, http.StatusBadGateway, ""},
	} {
		status, body = tc.status, tc.body
		_, err := c.Reserve(caller(), "i1", "k", 1, "")
		p := problem.From(err)
		if err == nil || p.Status != tc.want || tc.code != "" && p.Code != tc.code {
			t.Errorf("%d %q: %+v", tc.status, tc.body, p)
		}
	}
	down := New("http://127.0.0.1:1")
	if _, err := down.Reserve(caller(), "i1", "k", 1, ""); problem.From(err).Status != http.StatusServiceUnavailable {
		t.Fatalf("unreachable inventory: %v", err)
	}
	if err := (&Client{Base: "http://[::1"}).Release(caller(), "i1", "k"); problem.From(err).Status != http.StatusInternalServerError {
		t.Fatalf("bad URL: %v", err)
	}
}

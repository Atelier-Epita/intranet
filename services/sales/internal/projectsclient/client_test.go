package projectsclient

import (
	"context"
	"encoding/json"
	"net/http"
	"net/http/httptest"
	"testing"

	"github.com/Atelier-Epita/intranet/pkg/principal"
	"github.com/Atelier-Epita/intranet/pkg/problem"
	"github.com/Atelier-Epita/intranet/services/sales/internal/production"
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

func TestCreate(t *testing.T) {
	var got struct {
		Method, Path, Token, Request string
		Body                         map[string]any
	}
	c := newServer(t, func(w http.ResponseWriter, r *http.Request) {
		got.Method, got.Path, got.Token, got.Request = r.Method, r.URL.Path, r.Header.Get(principal.Header), r.Header.Get("X-Request-Id")
		_ = json.NewDecoder(r.Body).Decode(&got.Body)
		w.WriteHeader(http.StatusCreated)
		_, _ = w.Write([]byte(`{"id":"01JCQSTM0R0000000000000001"}`))
	})
	id, err := c.Create(caller(), production.ProjectInput{Name: "Commande C-1", Description: "d", SiteID: "paris", CustomerID: "c1", OrderID: "o1"})
	if err != nil || id != "01JCQSTM0R0000000000000001" {
		t.Fatalf("create %q %v", id, err)
	}
	if got.Method != http.MethodPost || got.Path != "/v1/projects" || got.Token != "tok" || got.Request != "rid" || got.Body["name"] != "Commande C-1" ||
		got.Body["order_id"] != "o1" || got.Body["customer_id"] != "c1" || got.Body["site_id"] != "paris" {
		t.Fatalf("request %+v", got)
	}
	if tags, _ := got.Body["tags"].([]any); len(tags) != 1 || tags[0] != "vente" {
		t.Fatalf("tags %v", got.Body["tags"])
	}
}

func TestDelete(t *testing.T) {
	var method, path string
	c := newServer(t, func(w http.ResponseWriter, r *http.Request) {
		method, path = r.Method, r.URL.Path
		w.WriteHeader(http.StatusNoContent)
	})
	if err := c.Delete(caller(), "p/1"); err != nil || method != http.MethodDelete || path != "/v1/projects/p/1" {
		t.Fatalf("delete %v %s %s", err, method, path)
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
		{http.StatusNotFound, "", http.StatusNotFound, "project_not_found"},
		{http.StatusInternalServerError, "", http.StatusServiceUnavailable, ""},
		{http.StatusTooManyRequests, "", http.StatusServiceUnavailable, ""},
		{http.StatusUnprocessableEntity, `{"code":"validation_failed","fields":{"name":"required"}}`, http.StatusConflict, "project_rejected"},
		{http.StatusConflict, `not json`, http.StatusConflict, "project_rejected"},
		{http.StatusCreated, `not json`, http.StatusBadGateway, ""},
		{http.StatusCreated, `{}`, http.StatusBadGateway, ""},
	} {
		status, body = tc.status, tc.body
		_, err := c.Create(caller(), production.ProjectInput{})
		p := problem.From(err)
		if err == nil || p.Status != tc.want || tc.code != "" && p.Code != tc.code {
			t.Errorf("%d %q: %+v", tc.status, tc.body, p)
		}
		if tc.code == "project_rejected" && tc.body[0] == '{' && p.Fields["name"] != "required" {
			t.Errorf("fields lost: %+v", p)
		}
	}
	down := New("http://127.0.0.1:1")
	if _, err := down.Create(caller(), production.ProjectInput{}); problem.From(err).Status != http.StatusServiceUnavailable {
		t.Fatalf("unreachable projects: %v", err)
	}
	if err := (&Client{Base: "http://[::1"}).Delete(caller(), "x"); problem.From(err).Status != http.StatusInternalServerError {
		t.Fatalf("bad URL: %v", err)
	}
}

func TestCreateNeed(t *testing.T) {
	var path string
	var body map[string]any
	c := newServer(t, func(w http.ResponseWriter, r *http.Request) {
		path = r.URL.Path
		_ = json.NewDecoder(r.Body).Decode(&body)
		_, _ = w.Write([]byte(`{"id":"01JCQSTM0R0000000000000002"}`))
	})
	id, err := c.CreateNeed(caller(), "p1", production.NeedInput{Kind: "product", Description: "Blank", Quantity: 1, Unit: "piece"})
	if err != nil || id != "01JCQSTM0R0000000000000002" || path != "/v1/projects/p1/needs" {
		t.Fatalf("need %q %v %s", id, err, path)
	}
	if body["kind"] != "product" || body["description"] != "Blank" || body["quantity"] != float64(1) || body["unit"] != "piece" {
		t.Fatalf("body %v", body)
	}
	empty := newServer(t, func(w http.ResponseWriter, _ *http.Request) { _, _ = w.Write([]byte(`{}`)) })
	if _, err := empty.CreateNeed(caller(), "p1", production.NeedInput{}); problem.From(err).Status != http.StatusBadGateway {
		t.Fatalf("empty id %v", err)
	}
}

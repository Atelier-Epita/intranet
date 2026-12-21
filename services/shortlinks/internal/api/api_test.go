package api

import (
	"bytes"
	"context"
	"encoding/json"
	"net/http"
	"net/http/httptest"
	"testing"

	"github.com/gin-gonic/gin"

	"github.com/Atelier-Epita/intranet/pkg/principal"
	"github.com/Atelier-Epita/intranet/services/shortlinks/internal/link"
)

type fakeLinks struct{ created string }

func (f *fakeLinks) Create(_ context.Context, path string) (link.Link, error) {
	if _, err := link.NormalizePath(path); err != nil {
		return link.Link{}, err
	}
	f.created = path
	return link.Link{ID: "abcdef", Path: path, URL: "https://intra.test/s/abcdef"}, nil
}

func (f *fakeLinks) Get(_ context.Context, id string) (link.Link, error) {
	if id != "abcdef" {
		return link.Link{}, link.ErrNotFound
	}
	return link.Link{ID: id, Path: "/app/search?q=x"}, nil
}

func router(f *fakeLinks, p *principal.Principal) *gin.Engine {
	gin.SetMode(gin.TestMode)
	r := gin.New()
	if p != nil {
		r.Use(func(c *gin.Context) {
			c.Request = c.Request.WithContext(principal.WithContext(c.Request.Context(), *p))
		})
	}
	(&Handler{Links: f}).Register(r)
	return r
}

func call(r http.Handler, method, path, body string) *httptest.ResponseRecorder {
	req := httptest.NewRequest(method, path, bytes.NewReader([]byte(body)))
	req.Header.Set("Content-Type", "application/json")
	w := httptest.NewRecorder()
	r.ServeHTTP(w, req)
	return w
}

func TestHandlers(t *testing.T) {
	f := &fakeLinks{}
	r := router(f, &principal.Principal{Kind: principal.KindUser, ID: "u1"})

	w := call(r, http.MethodPost, "/v1/shortlinks", `{"path":"/app/members/1?tab=history"}`)
	var got link.Link
	if w.Code != http.StatusOK || json.Unmarshal(w.Body.Bytes(), &got) != nil || got.URL != "https://intra.test/s/abcdef" ||
		f.created != "/app/members/1?tab=history" || w.Header().Get("Cache-Control") != "no-store" {
		t.Fatalf("create: %d %s", w.Code, w.Body)
	}
	if w := call(r, http.MethodPost, "/v1/shortlinks", `{"path":"//evil.test"}`); w.Code != http.StatusUnprocessableEntity {
		t.Fatalf("invalid path: %d", w.Code)
	}
	if w := call(r, http.MethodPost, "/v1/shortlinks", `{}`); w.Code != http.StatusUnprocessableEntity && w.Code != http.StatusBadRequest {
		t.Fatalf("missing path: %d", w.Code)
	}
	if w := call(r, http.MethodGet, "/v1/shortlinks/abcdef", ""); w.Code != http.StatusOK || !bytes.Contains(w.Body.Bytes(), []byte(`"path":"/app/search?q=x"`)) {
		t.Fatalf("get: %d %s", w.Code, w.Body)
	}
	if w := call(r, http.MethodGet, "/v1/shortlinks/zzz", ""); w.Code != http.StatusNotFound {
		t.Fatalf("unknown: %d", w.Code)
	}
}

func TestOnlyUserSessions(t *testing.T) {
	f := &fakeLinks{}
	if w := call(router(f, nil), http.MethodGet, "/v1/shortlinks/abcdef", ""); w.Code != http.StatusUnauthorized {
		t.Fatalf("anonymous: %d", w.Code)
	}
	for _, k := range []principal.Kind{principal.KindAPIKey, principal.KindService} {
		r := router(f, &principal.Principal{Kind: k, ID: "x"})
		w := call(r, http.MethodPost, "/v1/shortlinks", `{"path":"/app"}`)
		if w.Code != http.StatusForbidden {
			t.Fatalf("%s: %d", k, w.Code)
		}
	}
}

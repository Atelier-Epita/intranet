package api

import (
	"context"
	"net/http"
	"testing"
	"time"

	"github.com/Atelier-Epita/intranet/pkg/mongox/mongotest"
	"github.com/Atelier-Epita/intranet/pkg/principal"
	"github.com/Atelier-Epita/intranet/pkg/testkit"
	"github.com/Atelier-Epita/intranet/services/shortlinks/internal/link"
	"github.com/Atelier-Epita/intranet/services/shortlinks/internal/store"
)

func newAPI(t *testing.T) *testkit.API {
	t.Helper()
	st := store.New(mongotest.Start(t))
	if err := st.EnsureIndexes(context.Background()); err != nil {
		t.Fatal(err)
	}
	h := &Handler{Links: &link.Service{Store: st, PublicWebURL: "https://intra.test", TTL: time.Hour, MinLength: 6}}
	return testkit.NewAPI(t, h.Register)
}

func TestHandlers(t *testing.T) {
	a := newAPI(t)
	const path = "/app/members/1?tab=history"
	var created, got link.Link
	w := a.Call(http.MethodPost, "/v1/shortlinks", "u1", map[string]string{"path": path})
	a.Expect(w, http.StatusOK, &created)
	if created.Path != path || created.URL != "https://intra.test/s/"+created.ID || w.Header().Get("Cache-Control") != "no-store" {
		t.Fatalf("create: %+v %v", created, w.Header())
	}
	w = a.Call(http.MethodGet, "/v1/shortlinks/"+created.ID, "u2", nil)
	a.Expect(w, http.StatusOK, &got)
	if got.Path != path || w.Header().Get("Cache-Control") != "no-store" {
		t.Fatalf("get: %+v %v", got, w.Header())
	}
	a.Expect(a.Call(http.MethodPost, "/v1/shortlinks", "u1", map[string]string{"path": "//evil.test"}), http.StatusUnprocessableEntity, nil)
	a.Expect(a.Call(http.MethodPost, "/v1/shortlinks", "u1", map[string]string{}), http.StatusUnprocessableEntity, nil)
	a.Expect(a.Call(http.MethodGet, "/v1/shortlinks/zzz", "u1", nil), http.StatusNotFound, nil)
}

func TestOnlyUserSessions(t *testing.T) {
	a := newAPI(t)
	body := map[string]string{"path": "/app"}
	a.Expect(a.Call(http.MethodPost, "/v1/shortlinks", "", body), http.StatusUnauthorized, nil)
	a.Expect(a.Call(http.MethodPost, "/v1/shortlinks", "ukey:u1", body), http.StatusForbidden, nil)
	a.Expect(a.Call(http.MethodGet, "/v1/shortlinks/abcdef", "ukey:u1", nil), http.StatusForbidden, nil)
	a.User = func(string) principal.Principal { return principal.Principal{ID: "x", Kind: principal.KindService} }
	a.Expect(a.Call(http.MethodPost, "/v1/shortlinks", "x", body), http.StatusForbidden, nil)
}

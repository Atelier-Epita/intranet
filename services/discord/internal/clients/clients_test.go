package clients

import (
	"context"
	"crypto/ed25519"
	"encoding/base64"
	"encoding/json"
	"errors"
	"net/http"
	"net/http/httptest"
	"testing"
	"time"

	"github.com/Atelier-Epita/intranet/pkg/principal"
	"github.com/Atelier-Epita/intranet/pkg/problem"
)

func eventsServer(t *testing.T) *httptest.Server {
	mux := http.NewServeMux()
	mux.HandleFunc("GET /v1/public/events/E1", func(w http.ResponseWriter, _ *http.Request) {
		_, _ = w.Write([]byte(`{"id":"E1","title":"A","next":{"starts_at":"2026-12-05T18:00:00+01:00","ends_at":"2026-12-05T20:00:00+01:00"}}`))
	})
	mux.HandleFunc("GET /v1/public/events/E2", func(w http.ResponseWriter, _ *http.Request) { w.WriteHeader(http.StatusNotFound) })
	mux.HandleFunc("GET /v1/public/events/E3", func(w http.ResponseWriter, _ *http.Request) { w.WriteHeader(http.StatusBadGateway) })
	mux.HandleFunc("GET /v1/public/events/E4", func(w http.ResponseWriter, _ *http.Request) { w.WriteHeader(http.StatusTeapot) })
	mux.HandleFunc("GET /v1/public/events/E5", func(w http.ResponseWriter, _ *http.Request) { _, _ = w.Write([]byte("{")) })
	mux.HandleFunc("GET /v1/public/events", func(w http.ResponseWriter, r *http.Request) {
		q := r.URL.Query()
		if q.Get("from") == "" || q.Get("limit") != "200" {
			t.Errorf("query %v", q)
		}
		page := map[string]any{"items": []map[string]any{{"id": "E1"}, {"id": "P", "busy": true}, {"id": "E1"}}, "next_cursor": "c"}
		if q.Get("cursor") == "c" {
			page = map[string]any{"items": []map[string]any{{"id": "E9"}}}
		}
		_ = json.NewEncoder(w).Encode(page)
	})
	srv := httptest.NewServer(mux)
	t.Cleanup(srv.Close)
	return srv
}

func TestEvents(t *testing.T) {
	srv := eventsServer(t)
	e := &Events{BaseURL: srv.URL + "/", HTTP: srv.Client()}
	ctx := context.Background()
	ev, found, err := e.Event(ctx, "E1")
	if err != nil || !found || ev.Title != "A" || ev.Next == nil || ev.Next.EndsAt.Sub(ev.Next.StartsAt) != 2*time.Hour {
		t.Fatalf("event %+v %v %v", ev, found, err)
	}
	if _, found, err := e.Event(ctx, "E2"); found || err != nil {
		t.Fatal("404 is not found")
	}
	for id, want := range map[string]int{"E3": http.StatusServiceUnavailable, "E4": http.StatusBadGateway, "E5": http.StatusBadGateway} {
		if _, _, err := e.Event(ctx, id); problem.From(err).Status != want {
			t.Errorf("%s: %v", id, err)
		}
	}
	ids, err := e.Upcoming(ctx, time.Now(), time.Now().Add(time.Hour))
	if err != nil || len(ids) != 2 || ids[0] != "E1" || ids[1] != "E9" {
		t.Fatalf("upcoming %v %v", ids, err)
	}
	down := &Events{BaseURL: "http://127.0.0.1:1", HTTP: srv.Client()}
	if _, err := down.Upcoming(ctx, time.Now(), time.Now()); problem.From(err).Status != http.StatusServiceUnavailable {
		t.Fatal(err)
	}
	bad := &Events{BaseURL: "://", HTTP: srv.Client()}
	if _, _, err := bad.Event(ctx, "E1"); err == nil {
		t.Fatal("bad url")
	}
}

type fakeLookup struct{ ctx context.Context }

func (f *fakeLookup) UserRoles(ctx context.Context, ids []string) (map[string][]string, error) {
	f.ctx = ctx
	return map[string][]string{ids[0]: {"R"}}, nil
}

type failSigner struct{}

func (failSigner) Sign(principal.Principal) (string, error) { return "", errors.New("no key") }

func TestRoles(t *testing.T) {
	signer, _ := principal.NewSigner(base64.StdEncoding.EncodeToString(make([]byte, ed25519.SeedSize)))
	f := &fakeLookup{}
	r := &Roles{Authz: f, Signer: signer}
	got, err := r.UserRoles(context.Background(), []string{"u1"})
	if err != nil || got["u1"][0] != "R" {
		t.Fatal(err)
	}
	if p := principal.FromContext(f.ctx); p.Kind != principal.KindService || p.ID != "discord" || principal.TokenFromContext(f.ctx) == "" {
		t.Fatalf("service principal expected: %+v", p)
	}
	r.Signer = failSigner{}
	if _, err := r.UserRoles(context.Background(), []string{"u1"}); err == nil {
		t.Fatal("sign error")
	}
}

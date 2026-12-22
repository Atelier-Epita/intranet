package link

import (
	"bytes"
	"context"
	"errors"
	"net/http"
	"strings"
	"testing"
	"time"

	"github.com/Atelier-Epita/intranet/pkg/mongox/mongotest"
	"github.com/Atelier-Epita/intranet/pkg/problem"
	"github.com/Atelier-Epita/intranet/pkg/testkit"
	"github.com/Atelier-Epita/intranet/services/shortlinks/internal/store"
)

// zeros always draws the same ID, forcing collisions.
type zeros struct{}

func (zeros) Read(b []byte) (int, error) {
	clear(b)
	return len(b), nil
}

type failing struct{}

func (failing) Read([]byte) (int, error) { return 0, errors.New("no entropy") }

const ttl = 180 * 24 * time.Hour

func newService(t *testing.T) (*Service, *testkit.Clock) {
	t.Helper()
	st := store.New(mongotest.Start(t))
	if err := st.EnsureIndexes(context.Background()); err != nil {
		t.Fatal(err)
	}
	clock := testkit.NewClock(time.Date(2026, 12, 21, 10, 0, 0, 0, time.UTC))
	return &Service{Store: st, PublicWebURL: "https://intra.test/", TTL: ttl, MinLength: 6, Clock: clock.Now}, clock
}

func TestCreateReuseAndResolve(t *testing.T) {
	s, clock := newService(t)
	ctx := testkit.As("u1")
	a, err := s.Create(ctx, "/app/search?q=dupont")
	if err != nil {
		t.Fatal(err)
	}
	if len(a.ID) != 6 || a.URL != "https://intra.test/s/"+a.ID || !a.ExpiresAt.Equal(clock.Now().Add(ttl)) {
		t.Fatalf("created %+v", a)
	}
	got, err := s.Get(ctx, a.ID)
	if err != nil || got.Path != "/app/search?q=dupont" || got.URL != a.URL {
		t.Fatalf("get %+v, %v", got, err)
	}

	// Sharing the same path again reuses the ID and renews its lifetime.
	clock.Advance(24 * time.Hour)
	b, err := s.Create(ctx, "/app/search?q=dupont")
	if err != nil || b.ID != a.ID || !b.ExpiresAt.Equal(clock.Now().Add(ttl)) || !b.CreatedAt.Equal(a.CreatedAt) {
		t.Fatalf("reuse %+v, %v", b, err)
	}
	if c, err := s.Create(ctx, "/app/search?q=martin"); err != nil || c.ID == a.ID {
		t.Fatalf("other path %+v, %v", c, err)
	}
	out := testkit.Outbox{DB: s.Store.DB}
	created, renewed := out.Audits(t, ActionCreate), out.Audits(t, ActionRenew)
	if len(created) != 2 || len(renewed) != 1 || renewed[0].Resource != "atl:shortlinks:*:link/"+a.ID {
		t.Fatalf("audit records: %+v %+v", created, renewed)
	}
	for _, raw := range out.Raw(t, "") {
		if bytes.Contains(raw, []byte("dupont")) {
			t.Fatalf("shared path in the audit log: %s", raw)
		}
	}

	// Expired links resolve to 404 even before the TTL index purges them.
	clock.Set(b.ExpiresAt)
	if _, err := s.Get(ctx, a.ID); !errors.Is(err, ErrNotFound) {
		t.Fatalf("expired: %v", err)
	}
	for _, id := range []string{"nope00", "bad+id", strings.Repeat("a", 40)} {
		if _, err := s.Get(ctx, id); problem.From(err).Status != http.StatusNotFound {
			t.Fatalf("get %q: %v", id, err)
		}
	}
	if _, err := s.Create(ctx, "https://evil.test"); problem.From(err).Status != http.StatusUnprocessableEntity {
		t.Fatalf("invalid path: %v", err)
	}
}

func TestCollisionsGrowTheID(t *testing.T) {
	s, clock := newService(t)
	s.Rand = zeros{}
	ctx := testkit.As("u1")
	first, err := s.Create(ctx, "/app/members/1")
	if err != nil || first.ID != "AAAAAA" {
		t.Fatalf("first %+v, %v", first, err)
	}
	second, err := s.Create(ctx, "/app/members/2")
	if err != nil || second.ID != "AAAAAAA" {
		t.Fatalf("collision must grow the ID: %+v, %v", second, err)
	}

	// Once expired, the short ID is free again and taken over before the TTL purge.
	clock.Advance(ttl)
	third, err := s.Create(ctx, "/app/members/3")
	if err != nil || third.ID != "AAAAAA" {
		t.Fatalf("expired ID not reclaimed: %+v, %v", third, err)
	}
	if got, err := s.Get(ctx, "AAAAAA"); err != nil || got.Path != "/app/members/3" {
		t.Fatalf("reclaimed %+v, %v", got, err)
	}
	// The expired link to /app/members/1 is not reused: a new one is made.
	if again, err := s.Create(ctx, "/app/members/1"); err != nil || again.ID == first.ID || len(again.ID) != 7 {
		t.Fatalf("expired reuse %+v, %v", again, err)
	}
}

func TestCreateFailures(t *testing.T) {
	s, _ := newService(t)
	ctx := testkit.As("u1")
	s.Rand, s.MinLength = zeros{}, MaxLength
	if _, err := s.Create(ctx, "/app/a"); err != nil {
		t.Fatal(err)
	}
	if _, err := s.Create(ctx, "/app/b"); problem.From(err).Status != http.StatusServiceUnavailable {
		t.Fatalf("exhausted: %v", err)
	}
	s.Rand = failing{}
	if _, err := s.Create(ctx, "/app/c"); problem.From(err).Status != http.StatusInternalServerError {
		t.Fatalf("entropy failure: %v", err)
	}
	cancelled, cancel := context.WithCancel(ctx)
	cancel()
	if _, err := s.Create(cancelled, "/app/d"); err == nil {
		t.Fatal("cancelled context accepted")
	}
	if _, err := s.Get(cancelled, "AAAAAA"); err == nil || errors.Is(err, ErrNotFound) {
		t.Fatalf("cancelled get: %v", err)
	}
}

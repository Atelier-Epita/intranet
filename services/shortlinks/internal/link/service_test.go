package link

import (
	"bytes"
	"context"
	"errors"
	"net/http"
	"strings"
	"testing"
	"time"

	"go.mongodb.org/mongo-driver/v2/bson"

	"github.com/Atelier-Epita/intranet/pkg/mongox/mongotest"
	"github.com/Atelier-Epita/intranet/pkg/outbox"
	"github.com/Atelier-Epita/intranet/pkg/principal"
	"github.com/Atelier-Epita/intranet/pkg/problem"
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

func newService(t *testing.T) (*Service, *time.Time) {
	t.Helper()
	client, db := mongotest.Start(t)
	st := store.New(client, db)
	if err := st.EnsureIndexes(context.Background()); err != nil {
		t.Fatal(err)
	}
	now := time.Date(2026, 12, 21, 10, 0, 0, 0, time.UTC)
	return &Service{Store: st, PublicWebURL: "https://intra.test/", TTL: ttl, MinLength: 6, Now: func() time.Time { return now }}, &now
}

func userCtx() context.Context {
	return principal.WithContext(context.Background(), principal.Principal{Kind: principal.KindUser, ID: "u1"})
}

func outboxCount(t *testing.T, s *Service) int64 {
	t.Helper()
	n, err := s.Store.DB.Collection(outbox.Collection).CountDocuments(context.Background(), bson.D{})
	if err != nil {
		t.Fatal(err)
	}
	return n
}

func TestCreateReuseAndResolve(t *testing.T) {
	s, now := newService(t)
	ctx := userCtx()
	a, err := s.Create(ctx, "/app/search?q=dupont")
	if err != nil {
		t.Fatal(err)
	}
	if len(a.ID) != 6 || a.URL != "https://intra.test/s/"+a.ID || !a.ExpiresAt.Equal(now.Add(ttl)) {
		t.Fatalf("created %+v", a)
	}
	got, err := s.Get(ctx, a.ID)
	if err != nil || got.Path != "/app/search?q=dupont" || got.URL != a.URL {
		t.Fatalf("get %+v, %v", got, err)
	}

	// Sharing the same path again reuses the ID and renews its lifetime.
	*now = now.Add(24 * time.Hour)
	b, err := s.Create(ctx, "/app/search?q=dupont")
	if err != nil || b.ID != a.ID || !b.ExpiresAt.Equal(now.Add(ttl)) || !b.CreatedAt.Equal(a.CreatedAt) {
		t.Fatalf("reuse %+v, %v", b, err)
	}
	if c, err := s.Create(ctx, "/app/search?q=martin"); err != nil || c.ID == a.ID {
		t.Fatalf("other path %+v, %v", c, err)
	}
	if n := outboxCount(t, s); n != 3 {
		t.Fatalf("audit records: %d", n)
	}

	// Expired links resolve to 404 even before the TTL index purges them.
	*now = b.ExpiresAt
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
	s, now := newService(t)
	s.Rand = zeros{}
	ctx := userCtx()
	first, err := s.Create(ctx, "/app/members/1")
	if err != nil || first.ID != "AAAAAA" {
		t.Fatalf("first %+v, %v", first, err)
	}
	second, err := s.Create(ctx, "/app/members/2")
	if err != nil || second.ID != "AAAAAAA" {
		t.Fatalf("collision must grow the ID: %+v, %v", second, err)
	}

	// Once expired, the short ID is free again and taken over before the TTL purge.
	*now = now.Add(ttl)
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
	ctx := userCtx()
	s.Rand, s.MinLength = zeros{}, maxLength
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
	s.Rand = bytes.NewReader(nil)
	cancelled, cancel := context.WithCancel(ctx)
	cancel()
	if _, err := s.Create(cancelled, "/app/d"); err == nil {
		t.Fatal("cancelled context accepted")
	}
	if _, err := s.Get(cancelled, "AAAAAA"); err == nil || errors.Is(err, ErrNotFound) {
		t.Fatalf("cancelled get: %v", err)
	}
}

func TestDefaults(t *testing.T) {
	s := &Service{}
	if s.rand() == nil || time.Since(s.now()) > time.Minute {
		t.Fatal("defaults")
	}
	if ARN("abc").String() != "atl:shortlinks:*:link/abc" {
		t.Fatal(ARN("abc").String())
	}
}

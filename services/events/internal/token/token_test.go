package token_test

import (
	"context"
	"strings"
	"testing"

	"go.mongodb.org/mongo-driver/v2/bson"

	"github.com/Atelier-Epita/intranet/pkg/audit"
	"github.com/Atelier-Epita/intranet/pkg/outbox"
	"github.com/Atelier-Epita/intranet/pkg/problem"
	"github.com/Atelier-Epita/intranet/services/events/internal/testenv"
	"github.com/Atelier-Epita/intranet/services/events/internal/token"
)

func TestHash(t *testing.T) {
	if h := token.Hash("abc"); len(h) != 64 || h == token.Hash("abd") {
		t.Fatalf("hash %q", h)
	}
	s := &token.Service{PublicURL: "https://api.test"}
	if u := s.FeedURL("tok"); u != "https://api.test/v1/public/calendar/tok.ics" {
		t.Fatal(u)
	}
}

func TestLifecycle(t *testing.T) {
	env := testenv.New(t)
	ctx := testenv.As("u1")
	if _, err := env.Tokens.Get(ctx, "u1"); problem.From(err).Code != "calendar_token_not_found" {
		t.Fatalf("get before issue: %v", err)
	}
	first, err := env.Tokens.Issue(ctx, "u1")
	if err != nil || len(first.Token) != 43 || !strings.HasSuffix(first.URL, "/"+first.Token+".ics") ||
		!first.CreatedAt.Equal(env.Clock.Now()) {
		t.Fatalf("issue %+v %v", first, err)
	}
	// Only the hash is stored.
	raw, _ := env.Store.Tokens.FindOne(context.Background(), bson.D{}).Raw()
	if strings.Contains(raw.String(), first.Token) || raw.Lookup("hash").StringValue() != token.Hash(first.Token) {
		t.Fatalf("stored %s", raw)
	}
	if uid, err := env.Tokens.Resolve(ctx, first.Token); err != nil || uid != "u1" {
		t.Fatalf("resolve %q %v", uid, err)
	}
	if got, err := env.Tokens.Get(ctx, "u1"); err != nil || !got.CreatedAt.Equal(first.CreatedAt) {
		t.Fatalf("get %+v %v", got, err)
	}

	// Rotation revokes the previous token.
	second, err := env.Tokens.Issue(ctx, "u1")
	if err != nil || second.Token == first.Token {
		t.Fatal("rotate")
	}
	if _, err := env.Tokens.Resolve(ctx, first.Token); problem.From(err).Status != 404 {
		t.Fatal("old token still valid")
	}
	for _, bad := range []string{"", "short", strings.Repeat("!", 43)} {
		if _, err := env.Tokens.Resolve(ctx, bad); problem.From(err).Status != 404 {
			t.Fatalf("malformed %q", bad)
		}
	}

	if err := env.Tokens.Revoke(ctx, "u1"); err != nil {
		t.Fatal(err)
	}
	if _, err := env.Tokens.Resolve(ctx, second.Token); problem.From(err).Status != 404 {
		t.Fatal("revoked token still valid")
	}
	if err := env.Tokens.Revoke(ctx, "u1"); problem.From(err).Code != "calendar_token_not_found" {
		t.Fatalf("revoke twice: %v", err)
	}
	n, _ := env.Store.DB.Collection(outbox.Collection).CountDocuments(context.Background(),
		bson.D{{Key: "topic", Value: audit.Topic}})
	if n != 3 {
		t.Fatalf("audit records %d", n)
	}
}

func TestUnavailable(t *testing.T) {
	env := testenv.New(t)
	ctx := testenv.As("u1")
	_ = env.Store.Client.Disconnect(context.Background())
	if _, err := env.Tokens.Issue(ctx, "u1"); problem.From(err).Status != 503 {
		t.Fatalf("issue: %v", err)
	}
	if _, err := env.Tokens.Get(ctx, "u1"); problem.From(err).Status != 503 {
		t.Fatal("get")
	}
	if err := env.Tokens.Revoke(ctx, "u1"); problem.From(err).Status != 503 {
		t.Fatal("revoke")
	}
	if _, err := env.Tokens.Resolve(ctx, strings.Repeat("a", 43)); problem.From(err).Status != 503 {
		t.Fatal("resolve")
	}
	if err := env.Tokens.Erase(ctx, "u1"); problem.From(err).Status != 503 {
		t.Fatal("erase")
	}
}

func TestErase(t *testing.T) {
	env := testenv.New(t)
	ctx := testenv.As("events")
	issued, err := env.Tokens.Issue(ctx, "u1")
	if err != nil {
		t.Fatal(err)
	}
	// Idempotent: the second call finds no token and still succeeds.
	for range 2 {
		if err := env.Tokens.Erase(ctx, "u1"); err != nil {
			t.Fatal(err)
		}
	}
	if _, err := env.Tokens.Resolve(ctx, issued.Token); problem.From(err).Status != 404 {
		t.Fatal("erased token still valid")
	}
}

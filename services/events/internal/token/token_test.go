package token_test

import (
	"context"
	"strings"
	"testing"

	"go.mongodb.org/mongo-driver/v2/bson"

	"github.com/Atelier-Epita/intranet/pkg/problem"
	"github.com/Atelier-Epita/intranet/pkg/testkit"
	"github.com/Atelier-Epita/intranet/services/events/internal/testenv"
	"github.com/Atelier-Epita/intranet/services/events/internal/token"
)

func TestLifecycle(t *testing.T) {
	env := testenv.New(t)
	ctx := testkit.As("u1")
	if _, err := env.Tokens.Get(ctx, "u1"); problem.From(err).Code != "calendar_token_not_found" {
		t.Fatalf("get before issue: %v", err)
	}
	first, err := env.Tokens.Issue(ctx, "u1")
	if err != nil || len(first.Token) != 43 || first.URL != "https://api.test/v1/public/calendar/"+first.Token+".ics" ||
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
	if i, r := env.Audits(t, "events.calendar_token.issue"), env.Audits(t, "events.calendar_token.revoke"); len(i) != 2 || len(r) != 1 {
		t.Fatalf("audit records %v %v", i, r)
	}
}

func TestSuspend(t *testing.T) {
	env := testenv.New(t)
	ctx := testkit.As("u1")
	first, err := env.Tokens.Issue(ctx, "u1")
	if err != nil {
		t.Fatal(err)
	}
	other, err := env.Tokens.Issue(ctx, "u2")
	if err != nil {
		t.Fatal(err)
	}
	resolves := func(tok string, want bool) {
		t.Helper()
		if _, err := env.Tokens.Resolve(ctx, tok); (err == nil) != want || err != nil && problem.From(err).Code != "calendar_token_not_found" {
			t.Fatalf("resolve: %v, want %v", err, want)
		}
	}
	apply := func(fn func(context.Context, string) error) {
		t.Helper()
		for range 2 { // idempotent
			if err := fn(ctx, "u1"); err != nil {
				t.Fatal(err)
			}
		}
	}
	apply(env.Tokens.Suspend)
	if err := env.Tokens.Suspend(ctx, "u3"); err != nil { // several members at once
		t.Fatal(err)
	}
	resolves(first.Token, false)
	resolves(other.Token, true)
	second, err := env.Tokens.Issue(ctx, "u1")
	if err != nil {
		t.Fatal(err)
	}
	resolves(second.Token, false)
	apply(env.Tokens.Resume)
	resolves(second.Token, true)

	apply(env.Tokens.Suspend)
	apply(env.Tokens.Erase)
	resolves(second.Token, false)
	if n, err := env.Store.Tokens.CountDocuments(ctx, bson.D{{Key: "_id", Value: bson.D{{Key: "$regex", Value: "u1"}}}}); err != nil || n != 0 {
		t.Fatalf("%d documents left after the erasure (%v)", n, err)
	}
	if s, r := env.Audits(t, "events.calendar_token.suspend"), env.Audits(t, "events.calendar_token.resume"); len(s) != 5 || len(r) != 2 {
		t.Fatalf("audit records: %d %d", len(s), len(r))
	}
}

func TestUnavailable(t *testing.T) {
	env := testenv.New(t)
	ctx := testkit.As("u1")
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
	if err := env.Tokens.Suspend(ctx, "u1"); problem.From(err).Status != 503 {
		t.Fatal("suspend")
	}
}

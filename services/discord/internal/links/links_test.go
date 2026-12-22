package links_test

import (
	"context"
	"net/http"
	"net/url"
	"strings"
	"testing"
	"time"

	"github.com/Atelier-Epita/intranet/pkg/problem"
	"github.com/Atelier-Epita/intranet/pkg/testkit"
	"github.com/Atelier-Epita/intranet/services/discord/internal/discordapi"
	"github.com/Atelier-Epita/intranet/services/discord/internal/store"
	. "github.com/Atelier-Epita/intranet/services/discord/internal/testenv"
)

// start opens a linking and returns the state and the verifier stored server-side.
func start(t *testing.T, e *Env, user string) (string, string) {
	t.Helper()
	raw, err := e.Links.Start(testkit.As(user), user)
	if err != nil {
		t.Fatal(err)
	}
	u, _ := url.Parse(raw)
	q := u.Query()
	if !strings.HasPrefix(raw, "https://discord.com/oauth2/authorize?") || q.Get("scope") != "identify" ||
		q.Get("code_challenge_method") != "S256" || q.Get("client_id") != "42" || q.Get("code_challenge") == "" {
		t.Fatalf("authorize url %s", raw)
	}
	var st struct {
		Verifier string `bson:"verifier"`
	}
	if err := e.Store.LinkStates.FindOne(context.Background(), store.Eq("user_id", user)).Decode(&st); err != nil {
		t.Fatal(err)
	}
	return q.Get("state"), st.Verifier
}

func TestLinkFlow(t *testing.T) {
	e := New(t)
	ctx := testkit.As(User1)
	if v, err := e.Links.Get(ctx, User1); err != nil || v.Linked {
		t.Fatalf("unlinked %+v %v", v, err)
	}
	state, verifier := start(t, e, User1)
	e.Discord.AddCode("code1", verifier, discordapi.User{ID: Discord1, Username: "alice", AvatarURL: "https://cdn/a.png"})
	// The state belongs to User1 only.
	if _, err := e.Links.Callback(testkit.As("other"), "other", "code1", state); problem.From(err).Code != "invalid_state" {
		t.Fatalf("foreign state: %v", err)
	}
	v, err := e.Links.Callback(ctx, User1, "code1", state)
	if err != nil || !v.Linked || v.DiscordUserID != Discord1 || v.Username != "alice" || v.LinkedAt == nil {
		t.Fatalf("callback %+v %v", v, err)
	}
	// Single use.
	if _, err := e.Links.Callback(ctx, User1, "code1", state); problem.From(err).Code != "invalid_state" {
		t.Fatalf("replay: %v", err)
	}
	// Another user cannot link the same Discord account.
	state2, verifier2 := start(t, e, "u2")
	e.Discord.AddCode("code2", verifier2, discordapi.User{ID: Discord1})
	if _, err := e.Links.Callback(testkit.As("u2"), "u2", "code2", state2); problem.From(err).Status != http.StatusConflict {
		t.Fatalf("duplicate: %v", err)
	}
	// Relinking to another account replaces the link.
	state3, verifier3 := start(t, e, User1)
	e.Discord.AddCode("code3", verifier3, discordapi.User{ID: "600", Username: "bob"})
	if v, err := e.Links.Callback(ctx, User1, "code3", state3); err != nil || v.DiscordUserID != "600" {
		t.Fatalf("relink %+v %v", v, err)
	}
	if err := e.Links.Unlink(ctx, User1); err != nil {
		t.Fatal(err)
	}
	if v, _ := e.Links.Get(ctx, User1); v.Linked {
		t.Fatal("unlinked expected")
	}
	if err := e.Links.Unlink(ctx, User1); err != nil {
		t.Fatal("unlink is idempotent")
	}
}

func TestCallbackErrors(t *testing.T) {
	e := New(t)
	ctx := testkit.As(User1)
	state, _ := start(t, e, User1)
	if _, err := e.Links.Callback(ctx, User1, "bad", state); problem.From(err).Code != "invalid_code" {
		t.Fatalf("bad code: %v", err)
	}
	state, verifier := start(t, e, User1)
	e.Discord.AddCode("c", verifier, discordapi.User{ID: Discord1})
	e.Clock.Set(e.Clock.Now().Add(11 * time.Minute))
	if _, err := e.Links.Callback(ctx, User1, "c", state); problem.From(err).Code != "invalid_state" {
		t.Fatalf("expired: %v", err)
	}
	state, _ = start(t, e, User1)
	e.Discord.Fail = true
	if _, err := e.Links.Callback(ctx, User1, "c", state); problem.From(err).Status != http.StatusServiceUnavailable {
		t.Fatalf("discord down: %v", err)
	}
	e.Discord.Fail = false
	e.Link(t, User1, "700") // unknown on Discord: shown without username
	if v, err := e.Links.Get(ctx, User1); err != nil || v.Username != "" || !v.Linked {
		t.Fatalf("unknown user %+v %v", v, err)
	}
	e.Discord.Fail = true
	if _, err := e.Links.Get(ctx, User1); err == nil {
		t.Fatal("discord down")
	}
}

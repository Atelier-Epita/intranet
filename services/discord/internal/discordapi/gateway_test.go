package discordapi

import (
	"context"
	"errors"
	"net/http"
	"net/http/httptest"
	"strings"
	"sync"
	"testing"
	"time"

	"github.com/disgoorg/disgo/discord"
	"github.com/disgoorg/disgo/gateway"
	"github.com/gorilla/websocket"

	"github.com/Atelier-Epita/intranet/pkg/problem"
)

// TestGatewayRun runs against a fake gateway that dispatches GUILD_CREATE, then closes with
// 4014 (disallowed intents), which is fatal.
func TestGatewayRun(t *testing.T) {
	if raceEnabled {
		t.Skip("disgo v0.20.0 gateway races between heartbeat and close")
	}
	up := websocket.Upgrader{}
	srv := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		c, err := up.Upgrade(w, r, nil)
		if err != nil {
			return
		}
		defer func() { _ = c.Close() }()
		_ = c.WriteMessage(websocket.TextMessage, []byte(`{"op":10,"d":{"heartbeat_interval":45000}}`))
		var identify map[string]any
		if err := c.ReadJSON(&identify); err != nil {
			return
		}
		d, _ := identify["d"].(map[string]any)
		if d["intents"] != float64(3) {
			t.Errorf("intents %v", d["intents"])
		}
		_ = c.WriteMessage(websocket.TextMessage, []byte(`{"op":0,"t":"READY","s":1,"d":{"v":10,"session_id":"s","resume_gateway_url":"`+
			"ws://"+r.Host+`","user":{"id":"1","username":"bot"},"guilds":[],"application":{"id":"42"}}}`))
		_ = c.WriteMessage(websocket.TextMessage, []byte(`{"op":0,"t":"GUILD_CREATE","s":2,"d":{"id":"100","name":"Lab"}}`))
		time.Sleep(50 * time.Millisecond)
		_ = c.WriteMessage(websocket.CloseMessage, websocket.FormatCloseMessage(4014, "Disallowed intent(s)."))
		time.Sleep(50 * time.Millisecond)
	}))
	defer srv.Close()
	r := &recorder{called: make(chan struct{}, 4)}
	ctx, cancel := context.WithTimeout(context.Background(), 10*time.Second)
	defer cancel()
	g := &DisgoGateway{Token: "x", URL: "ws" + strings.TrimPrefix(srv.URL, "http"),
		Options: []gateway.ConfigOpt{gateway.WithCompression(gateway.CompressionNone)}}
	err := g.Run(ctx, r)
	if err == nil || ctx.Err() != nil {
		t.Fatalf("fatal close expected: %v", err)
	}
	select {
	case <-r.called:
	case <-time.After(time.Second):
		t.Fatal("GUILD_CREATE not dispatched")
	}
}

type recorder struct {
	mu     sync.Mutex
	calls  []string
	called chan struct{}
}

func (r *recorder) add(s string) {
	r.mu.Lock()
	r.calls = append(r.calls, s)
	r.mu.Unlock()
	r.called <- struct{}{}
}

func (r *recorder) GuildAvailable(_ context.Context, id string) { r.add("available " + id) }
func (r *recorder) GuildRemoved(_ context.Context, id string)   { r.add("removed " + id) }
func (r *recorder) MemberJoined(_ context.Context, g, u string) { r.add("joined " + g + " " + u) }

func TestDispatch(t *testing.T) {
	r := &recorder{called: make(chan struct{}, 8)}
	ctx := context.Background()
	evs := []gateway.EventData{
		gateway.EventGuildCreate{GatewayGuild: discord.GatewayGuild{CacheGuild: discord.CacheGuild{Guild: discord.Guild{ID: 100}}}},
		gateway.EventGuildDelete{UnavailableGuild: discord.UnavailableGuild{ID: 100, Unavailable: true}},
		gateway.EventGuildDelete{UnavailableGuild: discord.UnavailableGuild{ID: 200}},
		gateway.EventGuildMemberAdd{Member: discord.Member{GuildID: 100, User: discord.User{ID: 500}}},
		gateway.EventGuildMemberAdd{Member: discord.Member{GuildID: 100, User: discord.User{ID: 600, Bot: true}}},
		gateway.EventReady{},
	}
	for _, ev := range evs {
		Dispatch(ctx, r, ev)
	}
	for range 3 {
		select {
		case <-r.called:
		case <-time.After(time.Second):
			t.Fatalf("calls %v", r.calls)
		}
	}
	time.Sleep(20 * time.Millisecond)
	if len(r.calls) != 3 {
		t.Fatalf("calls %v", r.calls)
	}
}

func TestGatewayRunStopsWithContext(t *testing.T) {
	ctx, cancel := context.WithTimeout(context.Background(), 50*time.Millisecond)
	defer cancel()
	g := &DisgoGateway{Token: "x", URL: "ws://127.0.0.1:1", Log: nil}
	if err := g.Run(ctx, &recorder{called: make(chan struct{}, 1)}); err == nil {
		t.Fatal("open must fail")
	}
}

func TestDisabled(t *testing.T) {
	d, ctx := Disabled{}, context.Background()
	reads := []func() error{
		func() error { _, err := d.BotUserID(ctx); return err },
		func() error { _, err := d.Guilds(ctx); return err },
		func() error { _, err := d.Guild(ctx, "1"); return err },
		func() error { _, err := d.Channels(ctx, "1"); return err },
		func() error { _, err := d.Roles(ctx, "1"); return err },
		func() error { _, err := d.Member(ctx, "1", "2"); return err },
		func() error { _, err := d.Members(ctx, "1", "", 1); return err },
		func() error { _, err := d.SearchMembers(ctx, "1", "a", 1); return err },
		func() error { return d.AddRole(ctx, "1", "2", "3", "") },
		func() error { _, err := d.CreateEvent(ctx, "1", ScheduledEvent{}, ""); return err },
		func() error { return d.UpdateEvent(ctx, "1", "2", ScheduledEvent{}, true, "") },
		func() error { _, err := d.User(ctx, "1"); return err },
		func() error { _, err := d.ExchangeCode(ctx, "c", "v", "r"); return err },
	}
	for i, call := range reads {
		if err := call(); problem.From(err).Status != http.StatusServiceUnavailable {
			t.Errorf("%d: %v", i, err)
		}
	}
	if err := errors.Join(d.RemoveRole(ctx, "1", "2", "3", ""), d.LeaveGuild(ctx, "1"), d.DeleteEvent(ctx, "1", "2", "")); err != nil {
		t.Fatal("removals are no-ops")
	}
}

package discordapi

import (
	"context"
	"errors"
	"net/http"
	"sync"
	"testing"
	"time"

	"github.com/disgoorg/disgo/discord"
	"github.com/disgoorg/disgo/gateway"

	"github.com/Atelier-Epita/intranet/pkg/problem"
)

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

func TestFake(t *testing.T) {
	f, ctx := NewFake(), context.Background()
	f.AddGuild(Guild{ID: "100"}, Role{ID: "110", Position: 2})
	f.AddChannels("100", Channel{ID: "10"})
	f.AddMember("100", User{ID: "500", Username: "alice"}, "120")
	f.AddMember("100", User{ID: "600", Username: "bob"})
	if cs, err := f.Channels(ctx, "100"); err != nil || len(cs) != 1 {
		t.Fatal(err)
	}
	if _, err := f.Guild(ctx, "999"); !errors.Is(err, ErrNotFound) {
		t.Fatal(err)
	}
	if ms, _ := f.Members(ctx, "100", "500", 10); len(ms) != 1 || ms[0].User.ID != "600" {
		t.Fatalf("members after %v", ms)
	}
	if ms, _ := f.SearchMembers(ctx, "100", "AL", 10); len(ms) != 1 {
		t.Fatalf("search %v", ms)
	}
	if err := f.AddRole(ctx, "100", "500", "120", "r"); err != nil || len(f.MemberRoles("100", "500")) != 1 {
		t.Fatal("add is idempotent")
	}
	if err := f.AddRole(ctx, "100", "999", "120", "r"); !errors.Is(err, ErrNotFound) {
		t.Fatal(err)
	}
	if err := f.RemoveRole(ctx, "100", "999", "120", "r"); err != nil {
		t.Fatal(err)
	}
	if f.MemberRoles("100", "999") != nil {
		t.Fatal("not a member")
	}
	if _, err := f.CreateEvent(ctx, "999", ScheduledEvent{}, ""); !errors.Is(err, ErrNotFound) {
		t.Fatal(err)
	}
	if err := f.UpdateEvent(ctx, "100", "1", ScheduledEvent{}, true, ""); !errors.Is(err, ErrNotFound) {
		t.Fatal(err)
	}
	if _, err := f.User(ctx, "999"); !errors.Is(err, ErrNotFound) {
		t.Fatal(err)
	}
	f.Fail = true
	for _, call := range []func() error{
		func() error { _, err := f.BotUserID(ctx); return err },
		func() error { _, err := f.Guilds(ctx); return err },
		func() error { _, err := f.Guild(ctx, "100"); return err },
		func() error { _, err := f.Channels(ctx, "100"); return err },
		func() error { _, err := f.Roles(ctx, "100"); return err },
		func() error { _, err := f.Member(ctx, "100", "500"); return err },
		func() error { _, err := f.Members(ctx, "100", "", 1); return err },
		func() error { _, err := f.SearchMembers(ctx, "100", "a", 1); return err },
		func() error { return f.AddRole(ctx, "100", "500", "1", "") },
		func() error { return f.RemoveRole(ctx, "100", "500", "1", "") },
		func() error { return f.LeaveGuild(ctx, "100") },
		func() error { _, err := f.CreateEvent(ctx, "100", ScheduledEvent{}, ""); return err },
		func() error { return f.UpdateEvent(ctx, "100", "1", ScheduledEvent{}, true, "") },
		func() error { return f.DeleteEvent(ctx, "100", "1", "") },
		func() error { _, err := f.User(ctx, "500"); return err },
		func() error { _, err := f.ExchangeCode(ctx, "c", "v", ""); return err },
	} {
		if err := call(); err == nil {
			t.Fatal("fail mode")
		}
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

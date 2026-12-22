package bot

import (
	"context"
	"errors"
	"sync"
	"sync/atomic"
	"testing"
	"time"

	"github.com/Atelier-Epita/intranet/pkg/testkit"
	"github.com/Atelier-Epita/intranet/services/discord/internal/discordapi"
	"github.com/Atelier-Epita/intranet/services/discord/internal/eventsync"
	"github.com/Atelier-Epita/intranet/services/discord/internal/model"
	"github.com/Atelier-Epita/intranet/services/discord/internal/testenv"
)

func TestHandlerAndReconcile(t *testing.T) {
	e := testenv.New(t)
	b := &Bot{Guilds: e.Guilds, Roles: e.Roles, Events: e.Events, Log: testkit.Logger()}
	ctx := context.Background()
	e.Discord.AddGuild(discordapi.Guild{ID: testenv.G}, discordapi.Role{ID: testenv.BotRole, Position: 10},
		discordapi.Role{ID: testenv.RoleA, Position: 1})
	b.GuildAvailable(ctx, testenv.G)
	g, err := e.Guilds.Get(ctx, testenv.G)
	if err != nil || g.Status != model.StatusPending {
		t.Fatalf("joined %+v %v", g, err)
	}
	if _, err := e.Guilds.Authorize(testkit.As(testenv.User1), testenv.G); err != nil {
		t.Fatal(err)
	}
	if _, err := e.Roles.PutMapping(ctx, testenv.G, "DEF", []string{testenv.RoleA}); err != nil {
		t.Fatal(err)
	}
	e.Link(t, testenv.User1, testenv.Discord1)
	e.Discord.AddMember(testenv.G, discordapi.User{ID: testenv.Discord1})
	b.MemberJoined(ctx, testenv.G, testenv.Discord1)
	if got := e.Discord.MemberRoles(testenv.G, testenv.Discord1); len(got) != 1 {
		t.Fatalf("member roles %v", got)
	}
	// A guild joined while offline is discovered by the reconcile.
	e.Discord.AddGuild(discordapi.Guild{ID: "200"}, discordapi.Role{ID: "210", Position: 1})
	e.Source.Put(eventsync.PublicEvent{ID: "E1"})
	if err := b.Reconcile(testenv.Service()); err != nil {
		t.Fatal(err)
	}
	if _, err := e.Guilds.Get(ctx, "200"); err != nil {
		t.Fatal(err)
	}
	b.GuildRemoved(ctx, "200")
	if _, err := e.Guilds.Get(ctx, "200"); err == nil {
		t.Fatal("200 must be forgotten")
	}
	e.Discord.Fail = true
	b.MemberJoined(ctx, testenv.G, testenv.Discord1) // logged
	if err := b.Reconcile(testenv.Service()); err == nil {
		t.Fatal("reconcile errors surface")
	}
}

type fakeLease struct {
	mu   sync.Mutex
	held bool
	err  error
}

func (l *fakeLease) set(held bool, err error) {
	l.mu.Lock()
	defer l.mu.Unlock()
	l.held, l.err = held, err
}

func (l *fakeLease) Acquire(context.Context) (bool, error) {
	l.mu.Lock()
	defer l.mu.Unlock()
	return l.held, l.err
}

func (l *fakeLease) Release(context.Context) error { return nil }

func TestRunLeased(t *testing.T) {
	l := &fakeLease{held: true}
	var running, starts atomic.Int32
	fn := func(ctx context.Context) error {
		starts.Add(1)
		running.Add(1)
		defer running.Add(-1)
		if starts.Load() == 1 {
			return errors.New("closed") // returns early: restarted
		}
		<-ctx.Done()
		return nil
	}
	ctx, cancel := context.WithCancel(context.Background())
	done := make(chan struct{})
	go func() {
		RunLeased(ctx, l, 5*time.Millisecond, testkit.Logger(), fn)
		close(done)
	}()
	wait := func(cond func() bool) {
		t.Helper()
		for range 200 {
			if cond() {
				return
			}
			time.Sleep(5 * time.Millisecond)
		}
		t.Fatal("condition not reached")
	}
	wait(func() bool { return starts.Load() >= 2 && running.Load() == 1 })
	l.set(false, errors.New("mongo down")) // lease lost: fn stops
	wait(func() bool { return running.Load() == 0 })
	l.set(true, nil)
	wait(func() bool { return running.Load() == 1 })
	cancel()
	<-done
	if running.Load() != 0 {
		t.Fatal("fn must stop with ctx")
	}
}

package guilds_test

import (
	"context"
	"net/http"
	"testing"
	"time"

	"github.com/Atelier-Epita/intranet/pkg/problem"
	"github.com/Atelier-Epita/intranet/services/discord/internal/eventsync"
	. "github.com/Atelier-Epita/intranet/services/discord/internal/testenv"
)

func TestSetEventSync(t *testing.T) {
	e := New(t)
	e.Authorized(t, G)
	ctx := Service()
	if _, err := e.Guilds.SetEventSync(ctx, "999", true); problem.From(err).Status != http.StatusNotFound {
		t.Fatalf("unknown guild: %v", err)
	}
	g, err := e.Guilds.SetEventSync(ctx, G, true)
	if err != nil || !g.EventSync || !g.UpdatedAt.Equal(e.Clock.Now()) {
		t.Fatalf("on %+v %v", g, err)
	}
	// Setting the current value is a no-op.
	e.Clock.Set(e.Clock.Now().Add(time.Hour))
	if g, err := e.Guilds.SetEventSync(ctx, G, true); err != nil || g.UpdatedAt.Equal(e.Clock.Now()) {
		t.Fatalf("no-op %+v %v", g, err)
	}
	now := e.Clock.Now()
	e.Source.Put(eventsync.PublicEvent{ID: "E1", Title: "A", Next: &eventsync.Slot{StartsAt: now.Add(time.Hour), EndsAt: now.Add(2 * time.Hour)}})
	if err := e.Events.SyncAll(ctx); err != nil || len(e.Discord.Events(G)) != 1 {
		t.Fatal(err)
	}
	// Disabling fails while the pushed events cannot be deleted, and the sync stays on.
	e.Discord.Fail = true
	if _, err := e.Guilds.SetEventSync(ctx, G, false); err == nil {
		t.Fatal("discord failure must surface")
	}
	e.Discord.Fail = false
	if g, err := e.Guilds.Get(ctx, G); err != nil || !g.EventSync {
		t.Fatalf("still on %+v %v", g, err)
	}
	if g, err := e.Guilds.SetEventSync(ctx, G, false); err != nil || g.EventSync || len(e.Discord.Events(G)) != 0 {
		t.Fatalf("off %+v %v", g, err)
	}
}

func TestLeftStoreFailure(t *testing.T) {
	e := New(t)
	e.Authorized(t, G)
	cancelled, cancel := context.WithCancel(Service())
	cancel()
	if err := e.Guilds.Left(cancelled, G); err == nil {
		t.Fatal("store failure must surface")
	}
	if _, err := e.Guilds.Get(Service(), G); err != nil {
		t.Fatal("the guild must be kept", err)
	}
}

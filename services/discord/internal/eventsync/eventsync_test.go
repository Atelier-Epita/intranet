package eventsync_test

import (
	"context"
	"strings"
	"sync/atomic"
	"testing"
	"time"
	"unicode/utf8"

	"github.com/Atelier-Epita/intranet/pkg/testkit"
	"github.com/Atelier-Epita/intranet/services/discord/internal/discordapi"
	"github.com/Atelier-Epita/intranet/services/discord/internal/eventsync"
	"github.com/Atelier-Epita/intranet/services/discord/internal/model"
	. "github.com/Atelier-Epita/intranet/services/discord/internal/testenv"
)

func slot(start time.Time, d time.Duration) *eventsync.Slot {
	return &eventsync.Slot{StartsAt: start, EndsAt: start.Add(d)}
}

func TestContent(t *testing.T) {
	start := time.Date(2026, 12, 5, 18, 0, 0, 0, time.FixedZone("CET", 3600))
	e := eventsync.PublicEvent{ID: "E1", Title: strings.Repeat("t", 150), Description: strings.Repeat("d", 2000), Next: slot(start, time.Hour)}
	c := eventsync.Content(e, "https://atelier.test/")
	if utf8.RuneCountInString(c.Name) != 100 || utf8.RuneCountInString(c.Description) > 1000 ||
		!strings.HasSuffix(c.Description, "\n\nhttps://atelier.test/events/E1") || c.Location != "https://atelier.test/events/E1" ||
		!c.Start.Equal(start) || c.Start.Location() != time.UTC {
		t.Fatalf("content %+v", c)
	}
	c = eventsync.Content(eventsync.PublicEvent{ID: "E2", Location: "Lab", Next: slot(start, time.Hour)}, "https://a.test")
	if c.Name != "Événement" || c.Description != "https://a.test/events/E2" || c.Location != "Lab" {
		t.Fatalf("content %+v", c)
	}
	if eventsync.Hash(c) == eventsync.Hash(discordapi.ScheduledEvent{}) {
		t.Fatal("hash")
	}
}

func only(t *testing.T, e *Env) (string, discordapi.ScheduledEvent) {
	t.Helper()
	evs := e.Discord.Events(G)
	if len(evs) != 1 {
		t.Fatalf("want 1 Discord event, got %v", evs)
	}
	for id, ev := range evs {
		return id, ev
	}
	return "", discordapi.ScheduledEvent{}
}

func TestSyncLifecycle(t *testing.T) {
	e := New(t)
	e.Authorized(t, G)
	ctx := Service()
	if _, err := e.Guilds.SetEventSync(ctx, G, true); err != nil {
		t.Fatal(err)
	}
	now := e.Clock.Now()
	// Weekly series: only the next occurrence is pushed.
	e.Source.Put(eventsync.PublicEvent{ID: "E1", Title: "Atelier", Recurring: true, Next: slot(now.Add(24*time.Hour), 2*time.Hour)})
	// Beyond the 15-day window.
	e.Source.Put(eventsync.PublicEvent{ID: "E2", Title: "Later", Next: slot(now.Add(20*24*time.Hour), time.Hour)})
	if err := e.Events.SyncAll(ctx); err != nil {
		t.Fatal(err)
	}
	id, ev := only(t, e)
	if ev.Name != "Atelier" || !ev.Start.Equal(now.Add(24*time.Hour)) {
		t.Fatalf("pushed %+v", ev)
	}
	// Unchanged: no call.
	calls := e.Discord.Calls["UpdateEvent"] + e.Discord.Calls["CreateEvent"]
	if err := e.Events.SyncEvent(ctx, "E1"); err != nil || e.Discord.Calls["UpdateEvent"]+e.Discord.Calls["CreateEvent"] != calls {
		t.Fatalf("idempotence: %v", err)
	}
	// Content change: updated in place.
	e.Source.Put(eventsync.PublicEvent{ID: "E1", Title: "Atelier ouvert", Recurring: true, Next: slot(now.Add(24*time.Hour), 2*time.Hour)})
	if err := e.Events.SyncEvent(ctx, "E1"); err != nil {
		t.Fatal(err)
	}
	if id2, ev := only(t, e); id2 != id || ev.Name != "Atelier ouvert" {
		t.Fatalf("update %s %+v", id2, ev)
	}
	// The occurrence ends: the next one replaces it.
	e.Clock.Set(now.Add(27 * time.Hour))
	e.Source.Put(eventsync.PublicEvent{ID: "E1", Title: "Atelier ouvert", Recurring: true, Next: slot(now.Add(8*24*time.Hour), 2*time.Hour)})
	if err := e.Events.SyncAll(ctx); err != nil {
		t.Fatal(err)
	}
	if id3, ev := only(t, e); id3 == id || !ev.Start.Equal(now.Add(8*24*time.Hour)) {
		t.Fatalf("next occurrence %s %+v", id3, ev)
	}
	page, err := e.Events.Page(ctx, G, "", 10)
	if err != nil || len(page) != 1 || page[0].IntranetEventID != "E1" {
		t.Fatalf("page %+v %v", page, err)
	}
	// Made private: removed.
	e.Source.Delete("E1")
	if err := e.Events.SyncEvent(ctx, "E1"); err != nil || len(e.Discord.Events(G)) != 0 {
		t.Fatalf("removal: %v", err)
	}
}

func TestSyncEdgeCases(t *testing.T) {
	e := New(t)
	e.Authorized(t, G)
	ctx := Service()
	now := e.Clock.Now()
	e.Source.Put(eventsync.PublicEvent{ID: "E1", Title: "A", Next: slot(now.Add(time.Hour), time.Hour)})
	// Event sync disabled: nothing pushed.
	if err := e.Events.SyncAll(ctx); err != nil || len(e.Discord.Events(G)) != 0 {
		t.Fatalf("disabled guild: %v", err)
	}
	if _, err := e.Guilds.SetEventSync(ctx, G, true); err != nil {
		t.Fatal(err)
	}
	// Already started and never pushed: Discord refuses past starts.
	e.Source.Put(eventsync.PublicEvent{ID: "E3", Title: "Ongoing", Next: slot(now.Add(-time.Hour), 2*time.Hour)})
	if err := e.Events.SyncAll(ctx); err != nil || len(e.Discord.Events(G)) != 1 {
		t.Fatalf("ongoing: %v %v", err, e.Discord.Events(G))
	}
	// Deleted by hand on Discord: pushed again on the next change.
	id, _ := only(t, e)
	e.Discord.DeleteEventByHand(G, id)
	e.Source.Put(eventsync.PublicEvent{ID: "E1", Title: "B", Next: slot(now.Add(time.Hour), time.Hour)})
	if err := e.Events.SyncEvent(ctx, "E1"); err != nil {
		t.Fatal(err)
	}
	if id2, ev := only(t, e); id2 == id || ev.Name != "B" {
		t.Fatalf("recreated %s %+v", id2, ev)
	}
	// Failures surface.
	e.Source.Fail = true
	if err := e.Events.SyncAll(ctx); err == nil {
		t.Fatal("source failure")
	}
	if err := e.Events.SyncEvent(ctx, "E1"); err == nil {
		t.Fatal("source failure")
	}
	e.Source.Fail = false
	e.Source.Put(eventsync.PublicEvent{ID: "E1", Title: "C", Next: slot(now.Add(time.Hour), time.Hour)})
	e.Discord.Fail = true
	if err := e.Events.SyncEvent(ctx, "E1"); err == nil {
		t.Fatal("discord failure")
	}
	e.Discord.Fail = false
	// Disabling the sync removes the events.
	if _, err := e.Guilds.SetEventSync(ctx, G, false); err != nil || len(e.Discord.Events(G)) != 0 {
		t.Fatalf("sync off: %v", err)
	}
	if err := e.Events.ForgetGuild(ctx, G); err != nil {
		t.Fatal(err)
	}
}

func TestStaleMapping(t *testing.T) {
	e := New(t)
	e.Authorized(t, G)
	ctx := Service()
	if _, err := e.Guilds.SetEventSync(ctx, G, true); err != nil {
		t.Fatal(err)
	}
	now := e.Clock.Now()
	// A mapping whose Discord event is gone is pushed again.
	_, _ = e.Store.SyncedEvents.InsertOne(context.Background(), model.Synced{ID: "other", GuildID: G, IntranetEventID: "E1",
		DiscordEventID: "1", StartsAt: now.Add(time.Hour), EndsAt: now.Add(2 * time.Hour)})
	e.Source.Put(eventsync.PublicEvent{ID: "E1", Title: "A", Next: slot(now.Add(time.Hour), time.Hour)})
	if err := e.Events.SyncEvent(ctx, "E1"); err != nil {
		t.Fatal(err)
	}
}

func TestDebouncer(t *testing.T) {
	var n atomic.Int32
	done := make(chan string, 4)
	d := &eventsync.Debouncer{Delay: 20 * time.Millisecond, Log: testkit.Logger(), Sync: func(_ context.Context, id string) error {
		n.Add(1)
		done <- id
		return context.Canceled
	}}
	for range 3 {
		d.Schedule(context.Background(), "E1")
	}
	if id := <-done; id != "E1" {
		t.Fatal(id)
	}
	time.Sleep(50 * time.Millisecond)
	if n.Load() != 1 {
		t.Fatalf("debounced %d times", n.Load())
	}
}

func TestCreateUndoneWhenRevokedInFlight(t *testing.T) {
	e := New(t)
	e.Authorized(t, G)
	ctx := Service()
	if _, err := e.Guilds.SetEventSync(ctx, G, true); err != nil {
		t.Fatal(err)
	}
	now := e.Clock.Now()
	e.Source.Put(eventsync.PublicEvent{ID: "E1", Title: "A", Next: slot(now.Add(time.Hour), time.Hour)})
	e.Discord.Before = func(name string) {
		if name == "CreateEvent" {
			_, _ = e.Store.Guilds.UpdateOne(context.Background(), map[string]string{"_id": G},
				map[string]any{"$set": map[string]string{"status": model.StatusRevoking}})
		}
	}
	if err := e.Events.SyncEvent(ctx, "E1"); err != nil {
		t.Fatal(err)
	}
	if n, _ := e.Store.SyncedEvents.CountDocuments(context.Background(), map[string]string{}); n != 0 || len(e.Discord.Events(G)) != 0 {
		t.Fatalf("event must be undone: %v", e.Discord.Events(G))
	}
}

func TestPage(t *testing.T) {
	e := New(t)
	e.Authorized(t, G)
	ctx := Service()
	if _, err := e.Guilds.SetEventSync(ctx, G, true); err != nil {
		t.Fatal(err)
	}
	now := e.Clock.Now()
	for _, id := range []string{"E1", "E2", "E3"} {
		e.Source.Put(eventsync.PublicEvent{ID: id, Title: id, Next: slot(now.Add(time.Hour), time.Hour)})
	}
	if err := e.Events.SyncAll(ctx); err != nil {
		t.Fatal(err)
	}
	first, err := e.Events.Page(ctx, G, "", 2)
	if err != nil || len(first) != 2 || first[0].IntranetEventID != "E1" {
		t.Fatalf("first %+v %v", first, err)
	}
	if second, err := e.Events.Page(ctx, G, first[1].ID, 2); err != nil || len(second) != 1 || second[0].IntranetEventID != "E3" {
		t.Fatalf("second %+v %v", second, err)
	}
	if other, err := e.Events.Page(ctx, "999", "", 2); err != nil || len(other) != 0 {
		t.Fatalf("other guild %+v %v", other, err)
	}
}

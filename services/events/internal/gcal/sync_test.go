package gcal

import (
	"context"
	"errors"
	"testing"
	"time"

	"go.mongodb.org/mongo-driver/v2/bson"

	"github.com/Atelier-Epita/intranet/pkg/cloudevent"
	"github.com/Atelier-Epita/intranet/pkg/testkit"
	"github.com/Atelier-Epita/intranet/services/events/internal/event"
	"github.com/Atelier-Epita/intranet/services/events/internal/testenv"
)

func newEvent(t *testing.T, env *testenv.Env, vis string) event.Event {
	t.Helper()
	start := time.Date(2026, 10, 6, 18, 0, 0, 0, paris)
	return env.Create(t, "u1", event.Details{Title: "Soirée", StartsAt: start, EndsAt: start.Add(time.Hour),
		SiteID: "paris", Visibility: vis, Recurrence: &event.Recurrence{RRule: "FREQ=WEEKLY"}})
}

func TestSyncLifecycle(t *testing.T) {
	env := testenv.New(t)
	fake := NewFake(testkit.Logger())
	s := &Syncer{Store: env.Store, Calendar: fake}
	ctx := context.Background()
	pub := newEvent(t, env, event.Public)
	priv := newEvent(t, env, event.Private)

	if err := s.Handle(ctx, cloudevent.Event{Subject: pub.ID}); err != nil {
		t.Fatal(err)
	}
	if err := s.Handle(ctx, cloudevent.Event{Subject: priv.ID}); err != nil {
		t.Fatal(err)
	}
	if got, ok := fake.Events[GoogleID(pub.ID)]; !ok || got.Summary != "Soirée" || len(fake.Events) != 1 {
		t.Fatalf("pushed %+v", got)
	}
	// Redelivery of an already pushed version is a no-op.
	if err := s.Handle(ctx, cloudevent.Event{Subject: pub.ID}); err != nil || fake.Puts != 1 {
		t.Fatal("redelivery pushed again")
	}
	// Update, then make private: the Google event is removed.
	title := "Soirée (hebdo)"
	next, fields, _ := env.Events.Apply(pub, event.Patch{Title: &title})
	if next, _ = env.Events.Update(testkit.As("u1"), next, fields); s.Sync(ctx, pub.ID) != nil {
		t.Fatal("sync update")
	}
	if got := fake.Events[GoogleID(pub.ID)]; got.Summary != title {
		t.Fatal("update not pushed")
	}
	vis := event.Private
	next, fields, _ = env.Events.Apply(next, event.Patch{Visibility: &vis})
	_, _ = env.Events.Update(testkit.As("u1"), next, fields)
	if err := s.Handle(ctx, cloudevent.Event{Subject: pub.ID}); err != nil || len(fake.Events) != 0 {
		t.Fatal("private event kept in google")
	}
	if n, _ := env.Store.Google.CountDocuments(ctx, bson.D{}); n != 0 {
		t.Fatal("mapping kept")
	}
}

func TestSyncAllAndFailures(t *testing.T) {
	env := testenv.New(t)
	fake := NewFake(testkit.Logger())
	s := &Syncer{Store: env.Store, Calendar: fake}
	ctx := context.Background()
	a, b := newEvent(t, env, event.Public), newEvent(t, env, event.Public)
	_ = newEvent(t, env, event.Private)

	boom := errors.New("google down")
	fake.FailPut, fake.FailDelete = boom, boom
	if n, err := s.SyncAll(ctx); !errors.Is(err, boom) || n != 2 {
		t.Fatalf("sync all failing: %d %v", n, err)
	}
	fake.FailPut, fake.FailDelete = nil, nil
	if n, err := s.SyncAll(ctx); err != nil || n != 2 || len(fake.Events) != 2 {
		t.Fatalf("sync all: %d %v", n, err)
	}

	// Deleted then purged events are removed from Google by the reconciliation.
	_ = env.Events.Delete(testkit.As("u1"), a)
	env.Clock.Set(env.Clock.Now().Add(48 * time.Hour))
	if n, err := env.Events.PurgeDue(context.Background()); err != nil || n != 1 {
		t.Fatal("purge", err)
	}
	fake.FailPut, fake.FailDelete = nil, boom
	if _, err := s.SyncAll(ctx); !errors.Is(err, boom) {
		t.Fatal("delete failure not reported")
	}
	fake.FailPut, fake.FailDelete = nil, nil
	if n, err := s.SyncAll(ctx); err != nil || n != 2 || len(fake.Events) != 1 {
		t.Fatalf("after purge: %d %v %d", n, err, len(fake.Events))
	}
	if _, ok := fake.Events[GoogleID(b.ID)]; !ok {
		t.Fatal("live event removed")
	}

	_ = env.Store.Client.Disconnect(context.Background())
	if _, err := s.SyncAll(ctx); err == nil {
		t.Fatal("sync all on closed store")
	}
	if err := s.Sync(ctx, b.ID); err == nil {
		t.Fatal("sync on closed store")
	}
}

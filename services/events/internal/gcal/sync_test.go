package gcal

import (
	"context"
	"encoding/json"
	"errors"
	"testing"
	"time"

	"github.com/twmb/franz-go/pkg/kgo"
	"go.mongodb.org/mongo-driver/v2/bson"

	"github.com/Atelier-Epita/intranet/pkg/cloudevent"
	"github.com/Atelier-Epita/intranet/services/events/internal/event"
	"github.com/Atelier-Epita/intranet/services/events/internal/testenv"
)

func newEvent(t *testing.T, env *testenv.Env, vis string) event.Event {
	t.Helper()
	ctx := testenv.As("u1")
	start := time.Date(2026, 10, 6, 18, 0, 0, 0, paris)
	e, err := env.Events.Prepare(ctx, event.Details{Title: "Soirée", StartsAt: start, EndsAt: start.Add(time.Hour),
		SiteID: "paris", Visibility: vis, Recurrence: &event.Recurrence{RRule: "FREQ=WEEKLY"}})
	if err != nil {
		t.Fatal(err)
	}
	if e, err = env.Events.Create(ctx, e); err != nil {
		t.Fatal(err)
	}
	return e
}

func record(t *testing.T, typ, subject string) *kgo.Record {
	t.Helper()
	ev, err := cloudevent.New(context.Background(), "events", typ, subject, struct{}{})
	if err != nil {
		t.Fatal(err)
	}
	b, _ := json.Marshal(ev)
	return &kgo.Record{Topic: event.Topic, Value: b}
}

func TestSyncLifecycle(t *testing.T) {
	env := testenv.New(t)
	fake := NewFake(testenv.Logger())
	s := &Syncer{Store: env.Store, Calendar: fake, Log: testenv.Logger()}
	h := s.Handler()
	ctx := context.Background()
	pub := newEvent(t, env, event.Public)
	priv := newEvent(t, env, event.Private)

	if err := h(ctx, record(t, event.EventCreated, pub.ID)); err != nil {
		t.Fatal(err)
	}
	if err := h(ctx, record(t, event.EventCreated, priv.ID)); err != nil {
		t.Fatal(err)
	}
	if got, ok := fake.Get(GoogleID(pub.ID)); !ok || got.Summary != "Soirée" || fake.Len() != 1 {
		t.Fatalf("pushed %+v", got)
	}
	// Redelivery of an already pushed version is a no-op.
	if err := h(ctx, record(t, event.EventCreated, pub.ID)); err != nil || fake.PutCalls != 1 {
		t.Fatal("redelivery pushed again")
	}
	// Malformed and foreign records are dropped.
	for _, r := range []*kgo.Record{{Value: []byte("{")}, record(t, "events.other.created", pub.ID),
		record(t, event.EventCreated, "")} {
		if err := h(ctx, r); err != nil {
			t.Fatal(err)
		}
	}

	// Update, then make private: the Google event is removed.
	title := "Soirée (hebdo)"
	next, fields, _ := env.Events.Apply(pub, event.Patch{Title: &title})
	if next, _ = env.Events.Update(testenv.As("u1"), next, fields); s.Sync(ServiceContext(ctx), pub.ID) != nil {
		t.Fatal("sync update")
	}
	if got, _ := fake.Get(GoogleID(pub.ID)); got.Summary != title {
		t.Fatal("update not pushed")
	}
	vis := event.Private
	next, fields, _ = env.Events.Apply(next, event.Patch{Visibility: &vis})
	_, _ = env.Events.Update(testenv.As("u1"), next, fields)
	if err := h(ctx, record(t, event.EventUpdated, pub.ID)); err != nil || fake.Len() != 0 {
		t.Fatal("private event kept in google")
	}
	if n, _ := env.Store.Google.CountDocuments(ctx, bson.D{}); n != 0 {
		t.Fatal("mapping kept")
	}
}

func TestSyncAllAndFailures(t *testing.T) {
	env := testenv.New(t)
	fake := NewFake(testenv.Logger())
	s := &Syncer{Store: env.Store, Calendar: fake, Log: testenv.Logger()}
	ctx := ServiceContext(context.Background())
	a, b := newEvent(t, env, event.Public), newEvent(t, env, event.Public)
	_ = newEvent(t, env, event.Private)

	boom := errors.New("google down")
	fake.SetFailures(boom, boom)
	if n, err := s.SyncAll(ctx); !errors.Is(err, boom) || n != 2 {
		t.Fatalf("sync all failing: %d %v", n, err)
	}
	fake.SetFailures(nil, nil)
	if n, err := s.SyncAll(ctx); err != nil || n != 2 || fake.Len() != 2 {
		t.Fatalf("sync all: %d %v", n, err)
	}

	// Deleted then purged events are removed from Google by the reconciliation.
	_ = env.Events.Delete(testenv.As("u1"), a)
	env.Clock.Set(env.Clock.Now().Add(48 * time.Hour))
	if n, err := env.Events.PurgeDue(context.Background()); err != nil || n != 1 {
		t.Fatal("purge", err)
	}
	fake.SetFailures(nil, boom)
	if _, err := s.SyncAll(ctx); !errors.Is(err, boom) {
		t.Fatal("delete failure not reported")
	}
	fake.SetFailures(nil, nil)
	if n, err := s.SyncAll(ctx); err != nil || n != 2 || fake.Len() != 1 {
		t.Fatalf("after purge: %d %v %d", n, err, fake.Len())
	}
	if _, ok := fake.Get(GoogleID(b.ID)); !ok {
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

package testenv

import (
	"testing"
	"time"

	"go.mongodb.org/mongo-driver/v2/bson"

	"github.com/Atelier-Epita/intranet/pkg/principal"
	"github.com/Atelier-Epita/intranet/services/notifications/internal/store"
)

func TestEnvReadsOutboxAndCollections(t *testing.T) {
	e := New(t)
	if err := e.Store.Publish(Service(), "notifications.test.created", "s1", map[string]string{"k": "v"}); err != nil {
		t.Fatal(err)
	}
	if err := e.Store.Audit(As(Alice), store.Record(As(Alice), "notifications.test.create", "r1")); err != nil {
		t.Fatal(err)
	}
	if evs := e.Published(t, "notifications.test.v1", "notifications.test.created"); len(evs) != 1 || evs[0].Subject != "s1" {
		t.Fatalf("published: %+v", evs)
	}
	if evs := e.Published(t, "notifications.test.v1", "notifications.test.deleted"); len(evs) != 0 {
		t.Fatalf("other type: %+v", evs)
	}
	recs := e.Audits(t, "notifications.test.create")
	if len(recs) != 1 || recs[0].ActorID != Alice {
		t.Fatalf("audits: %+v", recs)
	}
	if n := Count(t, e.Store.DB.Collection("outbox"), bson.D{}); n != 2 {
		t.Fatalf("outbox count = %d, want 2", n)
	}
}

func TestPrincipalsAndClock(t *testing.T) {
	if p := principal.FromContext(As(Bob)); p.ID != Bob || p.Kind != principal.KindUser {
		t.Fatalf("As: %+v", p)
	}
	if p := principal.FromContext(Service()); p.Kind != principal.KindService {
		t.Fatalf("Service: %+v", p)
	}
	start := time.Date(2026, 10, 7, 10, 0, 0, 0, time.UTC)
	c := &Clock{T: start}
	c.Advance(time.Hour)
	if got := c.Now(); !got.Equal(start.Add(time.Hour)) {
		t.Fatalf("Now() = %v", got)
	}
	Logger().Info("discarded")
}

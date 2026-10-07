package store_test

import (
	"context"
	"errors"
	"testing"

	"go.mongodb.org/mongo-driver/v2/bson"

	"github.com/Atelier-Epita/intranet/pkg/audit"
	"github.com/Atelier-Epita/intranet/pkg/mongox/mongotest"
	"github.com/Atelier-Epita/intranet/pkg/outbox"
	"github.com/Atelier-Epita/intranet/pkg/principal"
	"github.com/Atelier-Epita/intranet/services/events/internal/store"
)

type doc struct {
	ID string `bson:"_id"`
	N  int    `bson:"n"`
}

func TestStore(t *testing.T) {
	client, db := mongotest.Start(t)
	s := store.New(client, db)
	ctx := principal.WithContext(context.Background(), principal.Principal{ID: "u1", Kind: principal.KindUser})
	if err := s.EnsureIndexes(ctx); err != nil {
		t.Fatal(err)
	}
	if err := s.EnsureIndexes(ctx); err != nil {
		t.Fatal("indexes are not idempotent:", err)
	}
	rec := store.Record(ctx, "events.test", "atl:events:paris:event/A")
	if rec.Service != store.Service || rec.ActorID != "u1" {
		t.Fatalf("record %+v", rec)
	}
	err := s.Tx(ctx, []audit.Record{rec}, func(ctx context.Context) error {
		for i, id := range []string{"A", "B", "C"} {
			if _, err := s.Calendar.InsertOne(ctx, doc{ID: id, N: i}); err != nil {
				return err
			}
		}
		return nil
	})
	if err != nil {
		t.Fatal(err)
	}
	boom := errors.New("boom")
	if err := s.Tx(ctx, []audit.Record{rec}, func(ctx context.Context) error {
		_, _ = s.Calendar.InsertOne(ctx, doc{ID: "D"})
		return boom
	}); !errors.Is(err, boom) {
		t.Fatalf("tx error %v", err)
	}
	if n, _ := s.Calendar.CountDocuments(ctx, bson.D{}); n != 3 {
		t.Fatalf("rolled back tx kept writes: %d", n)
	}
	if n, _ := db.Collection(outbox.Collection).CountDocuments(ctx, bson.D{}); n != 1 {
		t.Fatalf("outbox %d", n)
	}

	page, err := store.Page[doc](ctx, s.Calendar, bson.D{}, "A", 1)
	if err != nil || len(page) != 1 || page[0].ID != "B" {
		t.Fatalf("page %+v %v", page, err)
	}
	if d, found, err := store.Get[doc](ctx, s.Calendar, store.ByID("C")); err != nil || !found || d.N != 2 {
		t.Fatalf("get %+v %v %v", d, found, err)
	}
	if _, found, err := store.Get[doc](ctx, s.Calendar, store.ByID("Z")); err != nil || found {
		t.Fatal("missing found")
	}

	_ = client.Disconnect(context.Background())
	if _, err := store.Find[doc](ctx, s.Calendar, bson.D{}); err == nil {
		t.Fatal("find on closed client")
	}
	if _, _, err := store.Get[doc](ctx, s.Calendar, bson.D{}); err == nil {
		t.Fatal("get on closed client")
	}
	if err := s.EnsureIndexes(ctx); err == nil {
		t.Fatal("indexes on closed client")
	}
}

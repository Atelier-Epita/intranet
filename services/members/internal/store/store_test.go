package store_test

import (
	"context"
	"errors"
	"testing"

	"go.mongodb.org/mongo-driver/v2/bson"

	"github.com/Atelier-Epita/intranet/pkg/audit"
	"github.com/Atelier-Epita/intranet/pkg/mongox/mongotest"
	"github.com/Atelier-Epita/intranet/services/members/internal/store"
)

type doc struct {
	ID string `bson:"_id"`
}

func TestStore(t *testing.T) {
	client, db := mongotest.Start(t)
	s := store.New(client, db)
	ctx := context.Background()
	if err := s.EnsureIndexes(ctx); err != nil {
		t.Fatal(err)
	}
	rec := store.Record(ctx, "members.test.create", "atl:members:*:member/x")
	if rec.Service != "members" || rec.Outcome != audit.Success {
		t.Fatalf("record: %+v", rec)
	}
	err := s.Tx(ctx, []audit.Record{rec}, func(ctx context.Context) error {
		_, err := s.Mandates.InsertMany(ctx, []any{doc{ID: "a"}, doc{ID: "b"}, doc{ID: "c"}})
		return err
	})
	if err != nil {
		t.Fatal(err)
	}
	if n, _ := db.Collection("outbox").CountDocuments(ctx, bson.D{}); n != 1 {
		t.Fatalf("audit not enqueued: %d", n)
	}
	if err := s.Tx(ctx, nil, func(context.Context) error { return errors.New("abort") }); err == nil {
		t.Fatal("tx error")
	}
	page, err := store.Page[doc](ctx, s.Mandates, bson.D{}, "a", 1)
	if err != nil || len(page) != 1 || page[0].ID != "b" {
		t.Fatalf("page: %v %+v", err, page)
	}
	if d, found, err := store.Get[doc](ctx, s.Mandates, "c"); err != nil || !found || d.ID != "c" {
		t.Fatal("get")
	}
	if _, found, err := store.Get[doc](ctx, s.Mandates, "z"); err != nil || found {
		t.Fatal("get missing")
	}
	if _, err := store.Page[int](ctx, s.Mandates, bson.D{}, "", 10); err == nil {
		t.Fatal("decode error")
	}
	if _, _, err := store.Get[int](ctx, s.Mandates, "a"); err == nil {
		t.Fatal("get decode error")
	}
	cctx, cancel := context.WithCancel(ctx)
	cancel()
	if _, err := store.Page[doc](cctx, s.Mandates, bson.D{}, "", 1); err == nil {
		t.Fatal("find error")
	}
}

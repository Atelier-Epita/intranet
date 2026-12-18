package store

import (
	"context"
	"errors"
	"testing"

	"go.mongodb.org/mongo-driver/v2/bson"

	"github.com/Atelier-Epita/intranet/pkg/audit"
	"github.com/Atelier-Epita/intranet/pkg/cloudevent"
	"github.com/Atelier-Epita/intranet/pkg/mongox/mongotest"
	"github.com/Atelier-Epita/intranet/pkg/outbox"
)

type doc struct {
	ID string `bson:"_id"`
}

func TestStore(t *testing.T) {
	client, db := mongotest.Start(t)
	ctx := context.Background()
	s := New(client, db)
	if err := s.EnsureIndexes(ctx); err != nil {
		t.Fatal(err)
	}
	ev, _ := cloudevent.New(ctx, Service, "signatures.envelope.created", "a", nil)
	rec := Record(ctx, "signatures.envelope.create", "atl:signatures:paris:envelope/a")
	err := s.Tx(ctx, []audit.Record{rec}, []cloudevent.Event{ev}, func(ctx context.Context) error {
		_, err := s.Envelopes.InsertOne(ctx, doc{"a"})
		return err
	})
	if err != nil {
		t.Fatal(err)
	}
	if n, _ := db.Collection(outbox.Collection).CountDocuments(ctx, bson.D{}); n != 2 {
		t.Fatalf("outbox: %d", n)
	}
	if err := s.Tx(ctx, nil, nil, func(context.Context) error { return errors.New("x") }); err == nil {
		t.Fatal("tx error")
	}
	if err := s.Tx(ctx, nil, []cloudevent.Event{{Data: []byte("{")}}, func(context.Context) error { return nil }); err == nil {
		t.Fatal("invalid event must fail")
	}
	if d, found, err := Get[doc](ctx, s.Envelopes, bson.D{{Key: "_id", Value: "a"}}); err != nil || !found || d.ID != "a" {
		t.Fatalf("get: %v", err)
	}
	if _, found, err := Get[doc](ctx, s.Envelopes, bson.D{{Key: "_id", Value: "z"}}); err != nil || found {
		t.Fatal("missing")
	}
	if _, _, err := Get[int](ctx, s.Envelopes, bson.D{{Key: "_id", Value: "a"}}); err == nil {
		t.Fatal("decode error")
	}
}

package store

import (
	"context"
	"errors"
	"testing"

	"go.mongodb.org/mongo-driver/v2/bson"

	"github.com/Atelier-Epita/intranet/pkg/audit"
	"github.com/Atelier-Epita/intranet/pkg/mongox/mongotest"
	"github.com/Atelier-Epita/intranet/pkg/outbox"
)

func TestStore(t *testing.T) {
	client, db := mongotest.Start(t)
	ctx := context.Background()
	s := New(client, db)
	if err := s.EnsureIndexes(ctx); err != nil {
		t.Fatal(err)
	}
	err := s.Tx(ctx, func(ctx context.Context) ([]audit.Record, error) {
		_, err := s.Links.InsertOne(ctx, bson.D{{Key: "_id", Value: "a"}})
		return []audit.Record{audit.New(ctx, Service, "shortlinks.link.create", "atl:shortlinks:*:link/a", audit.Success)}, err
	})
	if err != nil {
		t.Fatal(err)
	}
	if n, _ := db.Collection(outbox.Collection).CountDocuments(ctx, bson.D{}); n != 1 {
		t.Fatalf("outbox: %d", n)
	}
	if err := s.Tx(ctx, func(context.Context) ([]audit.Record, error) { return nil, errors.New("x") }); err == nil {
		t.Fatal("tx error")
	}
	if n, _ := s.Links.CountDocuments(ctx, bson.D{}); n != 1 {
		t.Fatalf("links: %d", n)
	}
}

package store

import (
	"context"
	"errors"
	"testing"
	"time"

	"go.mongodb.org/mongo-driver/v2/bson"

	"github.com/Atelier-Epita/intranet/pkg/audit"
	"github.com/Atelier-Epita/intranet/pkg/mongox/mongotest"
	"github.com/Atelier-Epita/intranet/pkg/outbox"
	"github.com/Atelier-Epita/intranet/pkg/principal"
)

type doc struct {
	ID   string `bson:"_id"`
	Site string `bson:"site_id"`
}

func TestStore(t *testing.T) {
	client, db := mongotest.Start(t)
	s := New(client, db)
	ctx := principal.WithContext(context.Background(), principal.Principal{ID: "u", Kind: principal.KindUser})
	if err := s.EnsureIndexes(ctx); err != nil {
		t.Fatal(err)
	}
	m, err := Message(ctx, "bank.connection.created", "C1", "paris", map[string]string{"a": "b"})
	if err != nil || m.Topic != "bank.connection.v1" || m.Key != "C1" {
		t.Fatalf("message %+v %v", m, err)
	}
	if _, err := Message(ctx, "x.y.z", "s", "", func() {}); err == nil {
		t.Fatal("unencodable data")
	}
	rec := Record(ctx, "bank.account.read", "atl:finance:paris:account/A")
	err = s.Tx(ctx, []audit.Record{rec}, func(ctx context.Context) error {
		if _, err := s.Connections.InsertMany(ctx, []doc{{ID: "A", Site: "paris"}, {ID: "B", Site: "paris"}}); err != nil {
			return err
		}
		return s.Enqueue(ctx, m)
	})
	if err != nil {
		t.Fatal(err)
	}
	if n, _ := db.Collection(outbox.Collection).CountDocuments(ctx, bson.D{}); n != 2 {
		t.Fatalf("outbox %d", n)
	}
	if err := s.Tx(ctx, nil, func(context.Context) error { return errors.New("boom") }); err == nil {
		t.Fatal("tx error")
	}
	page, err := Page[doc](ctx, s.Connections, bson.D{}, "A", 10)
	if err != nil || len(page) != 1 || page[0].ID != "B" {
		t.Fatalf("page %+v %v", page, err)
	}
	if d, found, err := Get[doc](ctx, s.Connections, ByID("A")); err != nil || !found || d.Site != "paris" {
		t.Fatal("get")
	}
	if _, found, err := Get[doc](ctx, s.Connections, ByID("Z")); err != nil || found {
		t.Fatal("missing")
	}
	if _, _, err := Get[doc](ctx, s.Connections, bson.D{{Key: "$bad", Value: 1}}); err == nil {
		t.Fatal("get error")
	}
	if _, err := Find[doc](ctx, s.Connections, bson.D{{Key: "$bad", Value: 1}}); err == nil {
		t.Fatal("find error")
	}
	if _, err := Find[struct {
		Site int `bson:"site_id"`
	}](ctx, s.Connections, bson.D{}); err == nil {
		t.Fatal("decode error")
	}
	if err := s.Audit(ctx, audit.Record{Time: time.Date(10000, 1, 1, 0, 0, 0, 0, time.UTC)}); err == nil {
		t.Fatal("unencodable audit record")
	}
	_ = client.Disconnect(ctx)
	if err := s.EnsureIndexes(ctx); err == nil {
		t.Fatal("indexes on closed client")
	}
}

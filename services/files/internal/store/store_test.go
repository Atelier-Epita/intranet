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
	ev, _ := cloudevent.New(ctx, Service, "files.file.uploaded", "a", nil)
	rec := Record(ctx, "files.file.upload", "atl:files:paris:file/a")
	err := s.Tx(ctx, []audit.Record{rec}, []cloudevent.Event{ev}, func(ctx context.Context) error {
		_, err := s.Files.InsertMany(ctx, []any{doc{"a"}, doc{"b"}, doc{"c"}})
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
	bad := audit.Record{Refs: map[string]string{}}
	if err := s.Tx(ctx, []audit.Record{bad}, []cloudevent.Event{{Data: []byte("{")}}, func(context.Context) error { return nil }); err == nil {
		t.Fatal("invalid event must fail")
	}
	got, err := Find[doc](ctx, s.Files, bson.D{}, "a", 1)
	if err != nil || len(got) != 1 || got[0].ID != "b" {
		t.Fatalf("find: %v %v", err, got)
	}
	if d, found, err := Get[doc](ctx, s.Files, "c"); err != nil || !found || d.ID != "c" {
		t.Fatalf("get: %v", err)
	}
	if _, found, err := Get[doc](ctx, s.Files, "z"); err != nil || found {
		t.Fatal("missing")
	}
	if _, err := Find[doc](ctx, s.Files, bson.D{{Key: "$bad", Value: 1}}, "", 1); err == nil {
		t.Fatal("find error")
	}
	if _, _, err := Get[int](ctx, s.Files, "a"); err == nil {
		t.Fatal("decode error")
	}
	if _, err := Find[int](ctx, s.Files, bson.D{}, "", 1); err == nil {
		t.Fatal("decode error")
	}
}

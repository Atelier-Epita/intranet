package eventstore

import (
	"context"
	"errors"
	"testing"

	"go.mongodb.org/mongo-driver/v2/bson"

	"github.com/Atelier-Epita/intranet/pkg/audit"
	"github.com/Atelier-Epita/intranet/pkg/mongox/mongotest"
	"github.com/Atelier-Epita/intranet/pkg/outbox"
	"github.com/Atelier-Epita/intranet/pkg/principal"
)

type itemState struct {
	ID      string `bson:"_id"`
	Name    string `bson:"name"`
	Version int64  `bson:"version"`
}

type renamed struct {
	Name string `bson:"name" json:"name"`
}

func TestSaveAndLoad(t *testing.T) {
	client, db := mongotest.Start(t)
	ctx := principal.WithContext(context.Background(), principal.Principal{ID: "u1", Kind: principal.KindUser})
	s := New(client, db, "inventory")
	if err := s.EnsureIndexes(ctx); err != nil {
		t.Fatal(err)
	}
	items := db.Collection("items")
	id := NewID()
	commit := func(expected int64, name string) (int64, error) {
		return s.Save(ctx, Commit{
			AggregateType: "item", AggregateID: id, Site: "paris", ExpectedVersion: expected,
			Changes: []Change{{Type: "inventory.item.renamed", Data: renamed{Name: name}}},
			State:   itemState{ID: "ignored", Name: name, Version: 99}, StateColl: items,
			Audit: []audit.Record{audit.New(ctx, "inventory", "inventory.item.update", "atl:inventory:paris:item/"+id, audit.Success)},
		})
	}
	v, err := commit(0, "drill")
	if err != nil || v != 1 {
		t.Fatalf("first commit: %d %v", v, err)
	}
	if _, err := commit(0, "dup"); !errors.Is(err, ErrConcurrency) {
		t.Fatalf("expected concurrency on insert, got %v", err)
	}
	if v, err = commit(1, "saw"); err != nil || v != 2 {
		t.Fatalf("second commit: %d %v", v, err)
	}
	if _, err := commit(1, "stale"); !errors.Is(err, ErrConcurrency) {
		t.Fatalf("expected concurrency, got %v", err)
	}

	var st itemState
	if err := items.FindOne(ctx, bson.D{{Key: "_id", Value: id}}).Decode(&st); err != nil {
		t.Fatal(err)
	}
	if st.Name != "saw" || st.Version != 2 {
		t.Fatalf("state = %+v", st)
	}
	evs, err := s.Load(ctx, id, 0)
	if err != nil || len(evs) != 2 || evs[1].Meta.ActorID != "u1" {
		t.Fatalf("load: %v %+v", err, evs)
	}
	var r renamed
	if err := evs[0].Decode(&r); err != nil || r.Name != "drill" {
		t.Fatalf("decode: %v %+v", err, r)
	}
	n, _ := db.Collection(outbox.Collection).CountDocuments(ctx, bson.D{})
	if n != 4 {
		t.Fatalf("outbox messages = %d, want 4", n)
	}
}

func TestSaveStateOnly(t *testing.T) {
	client, db := mongotest.Start(t)
	s := New(client, db, "authz")
	ctx := context.Background()
	v, err := s.Save(ctx, Commit{AggregateID: "x", State: bson.M{"a": 1}, StateColl: db.Collection("c")})
	if err != nil || v != 0 {
		t.Fatalf("state only: %d %v", v, err)
	}
	if _, err := s.Save(ctx, Commit{Changes: []Change{{Type: "a.b.c", Data: make(chan int)}}}); err == nil {
		t.Fatal("expected marshal error")
	}
}

package store_test

import (
	"context"
	"testing"

	"go.mongodb.org/mongo-driver/v2/bson"

	"github.com/Atelier-Epita/intranet/services/inventory/internal/store"
	"github.com/Atelier-Epita/intranet/services/inventory/internal/testenv"
)

type doc struct {
	ID string `bson:"_id"`
}

func TestStore(t *testing.T) {
	e := testenv.New(t)
	ctx := testenv.Ctx()
	if err := e.Store.Publish(ctx, "inventory.label.print_requested", "i1", "paris", map[string]string{"item_id": "i1"},
		store.Record(ctx, "inventory.label.print", "atl:inventory:paris:label/i1")); err != nil {
		t.Fatal(err)
	}
	if got := e.EventTypes(t, "inventory.label.v1"); len(got) != 1 {
		t.Fatalf("events %v", got)
	}
	if _, err := store.Message(ctx, "t", "s", "paris", func() {}); err == nil {
		t.Fatal("unmarshalable data accepted")
	}
	if err := e.Store.Publish(ctx, "t", "s", "paris", func() {}); err == nil {
		t.Fatal("unmarshalable data accepted")
	}
	for _, id := range []string{"a", "b", "c"} {
		if _, err := e.Store.Items.InsertOne(ctx, doc{ID: id}); err != nil {
			t.Fatal(err)
		}
	}
	page, err := store.Page[doc](ctx, e.Store.Items, bson.D{}, "a", 1)
	if err != nil || len(page) != 1 || page[0].ID != "b" {
		t.Fatalf("page %v %v", page, err)
	}
	if _, found, err := store.Get[doc](ctx, e.Store.Items, "zz"); found || err != nil {
		t.Fatal(found, err)
	}
	cancelled, cancel := context.WithCancel(ctx)
	cancel()
	if _, err := store.Page[doc](cancelled, e.Store.Items, bson.D{}, "", 1); err == nil {
		t.Fatal("cancelled page succeeded")
	}
	if _, _, err := store.Get[doc](cancelled, e.Store.Items, "a"); err == nil {
		t.Fatal("cancelled get succeeded")
	}
	if _, err := store.Page[doc](ctx, e.Store.Items, bson.D{{Key: "$bad", Value: 1}}, "", 1); err == nil {
		t.Fatal("bad filter accepted")
	}
}

package store_test

import (
	"context"
	"errors"
	"testing"

	"go.mongodb.org/mongo-driver/v2/bson"

	"github.com/Atelier-Epita/intranet/pkg/audit"
	"github.com/Atelier-Epita/intranet/pkg/mongox/mongotest"
	"github.com/Atelier-Epita/intranet/pkg/principal"
	"github.com/Atelier-Epita/intranet/services/sales/internal/store"
)

type doc struct {
	ID      string   `bson:"_id"`
	Version int64    `bson:"version"`
	SKUs    []string `bson:"sku_keys,omitempty"`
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
	rec := store.Record(ctx, "sales.test", "atl:sales:*:product/A")
	if rec.Service != store.Service || rec.ActorID != "u1" {
		t.Fatalf("record %+v", rec)
	}
	put := func(d doc) error {
		return s.Tx(ctx, func(ctx context.Context) (store.Effects, error) {
			eff := store.Effects{Events: []store.Event{{Type: "sales.product.created", Subject: d.ID, Site: "*", Data: d}}}
			eff.Add(store.Effects{Audit: []audit.Record{rec}})
			return eff, store.Put(ctx, s.Products, d.ID, d.Version, d)
		})
	}
	if err := put(doc{ID: "A", Version: 1, SKUs: []string{"X", "Y"}}); err != nil {
		t.Fatal(err)
	}
	if err := put(doc{ID: "B", Version: 1, SKUs: []string{"Y"}}); !errors.Is(err, store.ErrDuplicate) {
		t.Fatalf("duplicate SKU: %v", err)
	}
	if err := put(doc{ID: "B", Version: 1}); err != nil {
		t.Fatal("documents without SKU keys must not collide:", err)
	}
	if err := put(doc{ID: "C", Version: 1}); err != nil {
		t.Fatal(err)
	}
	if err := put(doc{ID: "A", Version: 3}); !errors.Is(err, store.ErrConflict) {
		t.Fatalf("stale version: %v", err)
	}
	if err := put(doc{ID: "B", Version: 2, SKUs: []string{"X"}}); !errors.Is(err, store.ErrDuplicate) {
		t.Fatalf("duplicate SKU on replace: %v", err)
	}
	if err := put(doc{ID: "A", Version: 2}); err != nil {
		t.Fatal(err)
	}
	got, found, err := store.Get[doc](ctx, s.Products, store.ByID("A"))
	if err != nil || !found || got.Version != 2 {
		t.Fatalf("get: %+v %v %v", got, found, err)
	}
	if _, found, _ := store.Get[doc](ctx, s.Products, store.ByID("Z")); found {
		t.Fatal("missing document found")
	}
	page, err := store.Page[doc](ctx, s.Products, bson.D{}, "A", 1)
	if err != nil || len(page) != 1 || page[0].ID != "B" {
		t.Fatalf("page: %+v %v", page, err)
	}
	if _, err := store.Find[doc](ctx, s.Products, bson.D{}); err != nil {
		t.Fatal(err)
	}
}

func TestUnavailableKeepsNil(t *testing.T) {
	if err := store.Unavailable(nil); err != nil {
		t.Fatalf("nil became %v", err)
	}
	if err := store.Unavailable(errors.New("boom")); err == nil {
		t.Fatal("a failure must stay an error")
	}
}

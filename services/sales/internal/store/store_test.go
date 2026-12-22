package store_test

import (
	"context"
	"errors"
	"testing"

	"github.com/Atelier-Epita/intranet/pkg/mongox/mongotest"
	"github.com/Atelier-Epita/intranet/services/sales/internal/store"
)

type doc struct {
	ID      string   `bson:"_id"`
	Version int64    `bson:"version"`
	SKUs    []string `bson:"sku_keys,omitempty"`
}

func TestPut(t *testing.T) {
	client, db := mongotest.Start(t)
	s := store.New(client, db)
	ctx := context.Background()
	for range 2 {
		if err := s.EnsureIndexes(ctx); err != nil {
			t.Fatal("indexes are not idempotent:", err)
		}
	}
	for _, c := range []struct {
		name string
		doc  doc
		want error
	}{
		{"insert", doc{ID: "A", Version: 1, SKUs: []string{"X", "Y"}}, nil},
		{"duplicate SKU", doc{ID: "B", Version: 1, SKUs: []string{"Y"}}, store.ErrDuplicate},
		{"no SKU", doc{ID: "B", Version: 1}, nil},
		{"documents without SKU do not collide", doc{ID: "C", Version: 1}, nil},
		{"stale version", doc{ID: "A", Version: 3}, store.ErrConflict},
		{"duplicate SKU on replace", doc{ID: "B", Version: 2, SKUs: []string{"X"}}, store.ErrDuplicate},
		{"replace", doc{ID: "A", Version: 2}, nil},
	} {
		if err := store.Put(ctx, s.Products, c.doc.ID, c.doc.Version, c.doc); !errors.Is(err, c.want) {
			t.Fatalf("%s: %v, want %v", c.name, err, c.want)
		}
	}
	page, err := store.Page[doc](ctx, s.Products, store.By("_id", store.In([]string{"A", "B"})), "A", 1)
	if err != nil || len(page) != 1 || page[0].ID != "B" {
		t.Fatalf("page: %+v %v", page, err)
	}
}

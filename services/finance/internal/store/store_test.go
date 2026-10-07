package store_test

import (
	"context"
	"errors"
	"testing"

	"go.mongodb.org/mongo-driver/v2/bson"

	"github.com/Atelier-Epita/intranet/services/finance/internal/party"
	"github.com/Atelier-Epita/intranet/services/finance/internal/store"
	"github.com/Atelier-Epita/intranet/services/finance/internal/testenv"
)

type doc struct {
	ID          string   `bson:"_id"`
	Version     int64    `bson:"version"`
	Title       string   `bson:"title"`
	SupplierID  string   `bson:"supplier_id,omitempty"`
	SearchTerms []string `bson:"search_terms,omitempty"`
}

func TestPutAndRead(t *testing.T) {
	e := testenv.New(t)
	ctx := context.Background()
	c := e.Store.Purchases
	if err := store.Put(ctx, c, "a", 1, doc{ID: "a", Version: 1, Title: "A"}); err != nil {
		t.Fatal(err)
	}
	if err := store.Put(ctx, c, "a", 1, doc{ID: "a", Version: 1}); !errors.Is(err, store.ErrConflict) {
		t.Fatalf("duplicate insert %v", err)
	}
	if err := store.Put(ctx, c, "a", 3, doc{ID: "a", Version: 3}); !errors.Is(err, store.ErrConflict) {
		t.Fatalf("stale replace %v", err)
	}
	if err := store.Put(ctx, c, "a", 2, doc{ID: "a", Version: 2, Title: "A2"}); err != nil {
		t.Fatal(err)
	}
	_ = store.Put(ctx, c, "b", 1, doc{ID: "b", Version: 1, Title: "B"})
	got, found, err := store.Get[doc](ctx, c, store.ByID("a"))
	if err != nil || !found || got.Title != "A2" {
		t.Fatalf("get %+v %v %v", got, found, err)
	}
	if _, found, _ := store.Get[doc](ctx, c, store.ByID("z")); found {
		t.Fatal("found missing")
	}
	page, err := store.Page[doc](ctx, c, bson.D{}, "a", 10)
	if err != nil || len(page) != 1 || page[0].ID != "b" {
		t.Fatalf("page %+v %v", page, err)
	}
	if err := e.Store.EnsureCounter(ctx, "k"); err != nil {
		t.Fatal(err)
	}
	for want := int64(1); want <= 2; want++ {
		if n, err := e.Store.NextSeq(ctx, "k"); err != nil || n != want {
			t.Fatalf("seq %d %v", n, err)
		}
	}
	boom := errors.New("boom")
	if err := e.Store.Tx(ctx, func(context.Context) (store.Effects, error) { return store.Effects{}, boom }); !errors.Is(err, boom) {
		t.Fatalf("tx error %v", err)
	}
	var eff store.Effects
	eff.Add(store.Effects{Events: []store.Event{{Type: "finance.test.done", Subject: "a", Site: "paris"}}})
	if err := e.Store.Tx(ctx, func(context.Context) (store.Effects, error) { return eff, nil }); err != nil {
		t.Fatal(err)
	}
}

func TestSearch(t *testing.T) {
	e := testenv.New(t)
	ctx := context.Background()
	sup, err := e.Suppliers.Create(testenv.As(testenv.Treasurer), party.Input{Kind: party.KindCompany, Name: "Scierie Martin"})
	if err != nil {
		t.Fatal(err)
	}
	c := e.Store.Purchases
	_ = store.Put(ctx, c, "a", 1, doc{ID: "a", Version: 1, Title: "Planches", SupplierID: sup.ID, SearchTerms: e.Store.Terms("Planches")})
	_ = store.Put(ctx, c, "b", 1, doc{ID: "b", Version: 1, Title: "Vis inox"})
	find := func(q string) int {
		t.Helper()
		f, err := e.Store.SearchFilter(ctx, q, e.Store.Suppliers, "supplier_id")
		if err != nil {
			t.Fatal(err)
		}
		out, err := store.Find[doc](ctx, c, f)
		if err != nil {
			t.Fatal(err)
		}
		return len(out)
	}
	if find("planch") != 1 || find("scierie") != 1 || find("vis") != 0 || find("?") != 0 {
		t.Fatal("search before backfill")
	}
	if n, err := e.Store.BackfillSearch(ctx); err != nil || n != 1 {
		t.Fatalf("backfill %d %v", n, err)
	}
	if find("vis inox") != 1 {
		t.Fatal("backfilled terms")
	}
	if f, err := e.Store.SearchFilter(ctx, "planches", nil, ""); err != nil || len(f) != 1 {
		t.Fatalf("without parties %v", f)
	}
}

package store_test

import (
	"context"
	"errors"
	"fmt"
	"net/http"
	"testing"

	"github.com/Atelier-Epita/intranet/pkg/mongox"
	"github.com/Atelier-Epita/intranet/pkg/problem"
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

func TestPut(t *testing.T) {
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
	if err := e.Store.EnsureCounter(ctx, "k"); err != nil {
		t.Fatal(err)
	}
	for want := int64(1); want <= 2; want++ {
		if n, err := e.Store.NextSeq(ctx, "k"); err != nil || n != want {
			t.Fatalf("seq %d %v", n, err)
		}
	}
}

// TestProblem: clients see conflicts and domain problems, and any other store error as an outage.
func TestProblem(t *testing.T) {
	missing := problem.NotFound("quote_not_found", "quote not found")
	for _, c := range []struct {
		err    error
		status int
		code   string
	}{
		{fmt.Errorf("tx: %w", store.ErrConflict), http.StatusConflict, "concurrent_modification"},
		{missing, http.StatusNotFound, "quote_not_found"},
		{errors.New("connection reset"), http.StatusServiceUnavailable, "unavailable"},
	} {
		if p := problem.From(store.Problem(c.err, "the quote")); p.Status != c.status || p.Code != c.code {
			t.Errorf("%v: %d %s", c.err, p.Status, p.Code)
		}
	}
	if store.Problem(nil, "") != nil {
		t.Error("nil error")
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
	_ = store.Put(ctx, c, "a", 1, doc{ID: "a", Version: 1, Title: "Planches", SupplierID: sup.ID, SearchTerms: e.Store.Index.Terms("Planches")})
	_ = store.Put(ctx, c, "b", 1, doc{ID: "b", Version: 1, Title: "Vis inox"})
	find := func(q string) int {
		t.Helper()
		f, err := e.Store.SearchFilter(ctx, q, e.Store.Suppliers, "supplier_id")
		if err != nil {
			t.Fatal(err)
		}
		out, err := mongox.Find[doc](ctx, c, f)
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
	if n, _ := e.Store.BackfillSearch(ctx); n != 0 || find("vis inox") != 1 {
		t.Fatal("backfilled terms")
	}
}

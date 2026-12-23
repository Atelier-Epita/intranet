package store_test

import (
	"context"
	"errors"
	"slices"
	"testing"

	"github.com/Atelier-Epita/intranet/pkg/mongox/mongotest"
	"github.com/Atelier-Epita/intranet/pkg/problem"
	"github.com/Atelier-Epita/intranet/services/borrowing/internal/store"
)

// A failure must neither stop a batch nor be hidden or counted.
func TestBatch(t *testing.T) {
	boom := errors.New("boom")
	var seen []int
	n, err := store.Batch([]int{1, 2, 3, 4}, func(v int) (bool, error) {
		seen = append(seen, v)
		if v == 2 {
			return true, boom
		}
		return v != 3, nil
	})
	if n != 2 || !errors.Is(err, boom) || !slices.Equal(seen, []int{1, 2, 3, 4}) {
		t.Fatalf("%d done, %v, seen %v", n, err, seen)
	}
}

// Every replica creates the indexes when it starts: existing ones must be accepted.
func TestIndexesAreCreatedOnce(t *testing.T) {
	st := store.New(mongotest.Start(t))
	for range 2 {
		if err := st.EnsureIndexes(t.Context()); err != nil {
			t.Fatal(err)
		}
	}
	for name, want := range map[string]int{"sheets": 10, "persons": 6, "events": 3} {
		specs, err := st.DB.Collection(name).Indexes().ListSpecifications(t.Context())
		if err != nil || len(specs) != want {
			t.Errorf("%s: %d indexes, want %d: %v", name, len(specs), want, err)
		}
	}
}

// A sensitive read is refused when it cannot be audited.
func TestAudit(t *testing.T) {
	st := store.New(mongotest.Start(t))
	rec := st.Record(t.Context(), "borrowing.sheet.export", "atl:borrowing:*:sheet/*")
	if err := st.Audit(t.Context(), rec); err != nil {
		t.Fatal(err)
	}
	_ = st.DB.Client().Disconnect(context.Background())
	if err := st.Audit(t.Context(), rec); problem.From(err).Status != 503 {
		t.Fatalf("got %v, want 503", err)
	}
}

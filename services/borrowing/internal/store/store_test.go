package store_test

import (
	"context"
	"errors"
	"slices"
	"testing"

	"go.mongodb.org/mongo-driver/v2/bson"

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
	for name, want := range map[string]int{"sheets": 13, "persons": 6, "events": 3} {
		specs, err := st.DB.Collection(name).Indexes().ListSpecifications(t.Context())
		if err != nil || len(specs) != want {
			t.Errorf("%s: %d indexes, want %d: %v", name, len(specs), want, err)
		}
	}
}

// Only the contact is removed, and only from the events of the person asked for.
func TestDropEventContacts(t *testing.T) {
	st := store.New(mongotest.Start(t))
	events := st.DB.Collection("events")
	pii := bson.M{"name": "Ada", "email": "ada@example.org", "phone": "0102030405"}
	if _, err := events.InsertMany(t.Context(), []any{
		bson.M{"_id": "1", "aggregate_type": "person", "aggregate_id": "a", "data": bson.M{"pii": pii}},
		bson.M{"_id": "2", "aggregate_type": "person", "aggregate_id": "b", "data": bson.M{"pii": pii}},
		bson.M{"_id": "3", "aggregate_type": "sheet", "aggregate_id": "a", "data": bson.M{"pii": pii}},
	}); err != nil {
		t.Fatal(err)
	}
	check := func(personID string, changed int64, withContact ...string) {
		t.Helper()
		if n, err := st.DropEventContacts(t.Context(), personID); err != nil || n != changed {
			t.Fatalf("person %q: %d events changed, want %d: %v", personID, n, changed, err)
		}
		cur, err := events.Find(t.Context(), bson.M{})
		if err != nil {
			t.Fatal(err)
		}
		var docs []struct {
			ID   string `bson:"_id"`
			Data struct {
				PII map[string]string `bson:"pii"`
			} `bson:"data"`
		}
		if err := cur.All(t.Context(), &docs); err != nil {
			t.Fatal(err)
		}
		for _, d := range docs {
			p, want := d.Data.PII, slices.Contains(withContact, d.ID)
			if p["name"] != "Ada" || (p["email"] != "") != want || (p["phone"] != "") != want {
				t.Errorf("person %q, event %s: %v, want contact: %t", personID, d.ID, p, want)
			}
		}
	}
	check("a", 1, "2", "3")
	check("", 1, "3")
	check("", 0, "3")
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

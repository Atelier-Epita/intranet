package store

import (
	"context"
	"testing"

	"github.com/Atelier-Epita/intranet/pkg/audit"
	"github.com/Atelier-Epita/intranet/pkg/ids"
	"github.com/Atelier-Epita/intranet/pkg/principal"
)

// TestOwn reads the actions of a user and of their keys, on a log that existed before the index on the
// owner of the keys.
func TestOwn(t *testing.T) {
	o := server(t)
	ctx := context.Background()
	full := ddl
	t.Cleanup(func() { ddl = full })
	ddl = full[:len(full)-1]
	old := connect(t, o)
	user, other := ids.New(), ids.New()
	add := func(s *Store, kind principal.Kind, actor, owner string) string {
		r := audit.Record{ID: ids.New(), Service: "members", Action: "a", Outcome: audit.Success, ActorKind: kind, ActorID: actor, OwnerID: owner}
		if owner != "" {
			r.OwnerKind = string(principal.OwnerUser)
		}
		if err := s.Insert(ctx, r); err != nil {
			t.Fatal(err)
		}
		return r.ID
	}
	want := []string{add(old, principal.KindUser, user, ""), add(old, principal.KindAPIKey, "k1", user)}
	add(old, principal.KindUser, other, "")
	add(old, principal.KindAPIKey, "k2", other)
	add(old, principal.KindService, "members", "")

	ddl = full
	s := connect(t, o)
	want = append(want, add(s, principal.KindAPIKey, "k1", user), add(s, principal.KindUser, user, ""))
	var got []string
	for before := ""; ; {
		recs, err := s.Own(ctx, user, before, 3)
		if err != nil {
			t.Fatal(err)
		}
		for _, r := range recs {
			got = append(got, r.ID)
		}
		if len(recs) < 3 {
			break
		}
		before = recs[len(recs)-1].ID
	}
	if len(got) != len(want) {
		t.Fatalf("%d records, want %d", len(got), len(want))
	}
	for i, id := range got {
		if id != want[len(want)-1-i] {
			t.Errorf("record %d: %s", i, id)
		}
	}
	// The older records still pass the cryptographic verification.
	if _, found, err := s.Get(ctx, want[0]); !found || err != nil {
		t.Errorf("verification: %v %v", found, err)
	}
}

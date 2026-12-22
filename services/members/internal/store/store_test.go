package store_test

import (
	"testing"

	"go.mongodb.org/mongo-driver/v2/bson"

	"github.com/Atelier-Epita/intranet/pkg/mongox"
	"github.com/Atelier-Epita/intranet/pkg/mongox/mongotest"
	"github.com/Atelier-Epita/intranet/services/members/internal/store"
)

// TestIndexes checks that indexes can be created again and that an email belongs to one member,
// while erased members (without email) coexist.
func TestIndexes(t *testing.T) {
	client, db := mongotest.Start(t)
	s := store.New(client, db)
	for range 2 {
		if err := s.EnsureIndexes(t.Context()); err != nil {
			t.Fatal(err)
		}
	}
	insert := func(id, email string) error {
		d := bson.D{{Key: "_id", Value: id}}
		if email != "" {
			d = append(d, bson.E{Key: "workspace_email", Value: email})
		}
		_, err := s.Members.InsertOne(t.Context(), d)
		return err
	}
	for id, email := range map[string]string{"erased1": "", "erased2": "", "m1": "a@test.example"} {
		if err := insert(id, email); err != nil {
			t.Fatalf("%s: %v", id, err)
		}
	}
	if err := insert("m2", "a@test.example"); !mongox.IsDuplicate(err) {
		t.Fatalf("duplicate email: %v", err)
	}
}

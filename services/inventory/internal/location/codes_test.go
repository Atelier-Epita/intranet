package location_test

import (
	"strings"
	"testing"

	"go.mongodb.org/mongo-driver/v2/bson"

	"github.com/Atelier-Epita/intranet/services/inventory/internal/location"
	"github.com/Atelier-Epita/intranet/services/inventory/internal/testenv"
)

// queued returns a code generator serving codes in order.
func queued(codes ...string) func() string {
	return func() string { c := codes[0]; codes = codes[1:]; return c }
}

func TestCodes(t *testing.T) {
	e := testenv.New(t)
	ctx := testenv.Ctx()
	room := create(t, e, "", "room", "Salle A")
	if len(room.ShortCode) != 10 || !strings.HasPrefix(room.ShortCode, "L-") {
		t.Fatalf("code %q", room.ShortCode)
	}
	// A taken code is drawn again; a duplicate name is not.
	e.Locations.Codes = queued(room.ShortCode, "L-7K3QZ0MD")
	shelf := create(t, e, room.ID, "shelf", "Étagère")
	if shelf.ShortCode != "L-7K3QZ0MD" {
		t.Fatalf("code %q", shelf.ShortCode)
	}
	e.Locations.Codes = queued("L-00000001")
	if _, err := e.Locations.Create(ctx, location.Input{SiteID: "paris", Type: "room", Name: "salle a"}); code(err) != "location_exists" {
		t.Fatalf("duplicate: %v", err)
	}
	e.Locations.Codes = queued(room.ShortCode, room.ShortCode, room.ShortCode)
	if _, err := e.Locations.Create(ctx, location.Input{SiteID: "paris", Type: "room", Name: "Salle B"}); err == nil {
		t.Fatal("taken code accepted")
	}

	for _, typed := range []string{"L-7K3QZ0MD", "l7k3qzomd"} {
		if l, err := e.Locations.ByCode(ctx, typed); err != nil || l.ID != shelf.ID {
			t.Fatalf("%s: %+v %v", typed, l, err)
		}
	}
	if _, err := e.Locations.ByCode(ctx, "L-ZZZZZZZZ"); code(err) != "location_not_found" {
		t.Fatalf("unknown code: %v", err)
	}
	name := "Étagère haute"
	if l, err := e.Locations.Update(ctx, shelf.ID, location.Patch{Name: &name}); err != nil || l.ShortCode != shelf.ShortCode {
		t.Fatalf("renaming changed the code: %+v %v", l, err)
	}
}

func TestAssignCodes(t *testing.T) {
	e := testenv.New(t)
	ctx := testenv.Ctx()
	kept := create(t, e, "", "room", "Salle A")
	old := create(t, e, "", "room", "Salle B")
	other := create(t, e, "", "room", "Salle C")
	if _, err := e.Store.Locations.UpdateMany(ctx, bson.D{{Key: "_id", Value: bson.D{{Key: "$ne", Value: kept.ID}}}},
		bson.D{{Key: "$unset", Value: bson.D{{Key: "short_code", Value: ""}}}}); err != nil {
		t.Fatal(err)
	}
	if n, err := e.Locations.AssignCodes(ctx); err != nil || n != 2 {
		t.Fatalf("assigned %d %v", n, err)
	}
	a, _ := e.Locations.Get(ctx, old.ID)
	b, _ := e.Locations.Get(ctx, other.ID)
	k, _ := e.Locations.Get(ctx, kept.ID)
	if !strings.HasPrefix(a.ShortCode, "L-") || a.ShortCode == b.ShortCode || k.ShortCode != kept.ShortCode {
		t.Fatalf("codes %q %q %q", a.ShortCode, b.ShortCode, k.ShortCode)
	}
	if n, err := e.Locations.AssignCodes(ctx); err != nil || n != 0 {
		t.Fatalf("assigned again %d %v", n, err)
	}
}

package location_test

import (
	"context"
	"encoding/json"
	"slices"
	"strings"
	"testing"

	"go.mongodb.org/mongo-driver/v2/bson"

	"github.com/Atelier-Epita/intranet/pkg/cloudevent"
	"github.com/Atelier-Epita/intranet/services/inventory/internal/item"
	"github.com/Atelier-Epita/intranet/services/inventory/internal/location"
	"github.com/Atelier-Epita/intranet/services/inventory/internal/testenv"
)

const topic = "inventory.location.v1"

func decode[T any](t *testing.T, ev cloudevent.Event) T {
	t.Helper()
	var v T
	if err := json.Unmarshal(ev.Data, &v); err != nil {
		t.Fatal(err)
	}
	return v
}

// since returns the events queued after the first n.
func since(t *testing.T, e *testenv.Env, n int) []cloudevent.Event {
	t.Helper()
	return e.Events(t, topic)[n:]
}

func TestEvents(t *testing.T) {
	e := testenv.New(t)
	ctx := testenv.Ctx()
	room := create(t, e, "", "room", "Salle A")
	cab := create(t, e, room.ID, "furniture", "Armoire 1")
	shelf := create(t, e, cab.ID, "shelf", "Étagère")
	evs := e.Events(t, topic)
	if len(evs) != 3 || evs[2].Type != location.EventCreated || evs[2].Subject != shelf.ID || evs[2].Site != "paris" {
		t.Fatalf("created %+v", evs)
	}
	if c := decode[location.CreatedData](t, evs[2]); c != (location.CreatedData{ID: shelf.ID, SiteID: "paris",
		ParentID: cab.ID, Type: "shelf", Name: "Étagère", Depth: 2}) {
		t.Fatalf("created data %+v", c)
	}

	// A description change publishes one event and never carries the description.
	if _, err := e.Locations.Update(ctx, cab.ID, location.Patch{Description: ptr("secret")}); err != nil {
		t.Fatal(err)
	}
	evs = since(t, e, 3)
	if len(evs) != 1 || evs[0].Subject != cab.ID || strings.Contains(string(evs[0].Data), "secret") {
		t.Fatalf("description update %+v", evs)
	}
	if u := decode[location.UpdatedData](t, evs[0]); !slices.Equal(u.Changed, []string{"description"}) {
		t.Fatalf("changed %v", u.Changed)
	}

	// A rename refreshes every descendant.
	if _, err := e.Locations.Update(ctx, room.ID, location.Patch{Name: ptr("Salle B"), Type: ptr("bin")}); err != nil {
		t.Fatal(err)
	}
	evs = since(t, e, 4)
	if len(evs) != 3 || evs[0].Subject != room.ID || evs[1].Subject != cab.ID || evs[2].Subject != shelf.ID {
		t.Fatalf("rename %+v", evs)
	}
	if u := decode[location.UpdatedData](t, evs[0]); !slices.Equal(u.Changed, []string{"name", "type"}) || u.Name != "Salle B" {
		t.Fatalf("rename data %+v", u)
	}
	if u := decode[location.UpdatedData](t, evs[2]); !slices.Equal(u.Changed, []string{location.ChangedAncestors}) ||
		u.Name != "Étagère" || u.SiteID != "paris" {
		t.Fatalf("descendant data %+v", u)
	}

	// A move publishes one event per node of the moved subtree.
	other := create(t, e, "", "room", "Salle C")
	if _, err := e.Locations.Move(ctx, cab.ID, other.ID); err != nil {
		t.Fatal(err)
	}
	evs = since(t, e, 8)
	if len(evs) != 2 || evs[0].Type != location.EventMoved || evs[0].Subject != cab.ID || evs[1].Subject != shelf.ID {
		t.Fatalf("move %+v", evs)
	}
	want := location.MovedData{ID: shelf.ID, SiteID: "paris", RootID: cab.ID, FromParentID: room.ID, ToParentID: other.ID, Depth: 2}
	if m := decode[location.MovedData](t, evs[1]); m != want {
		t.Fatalf("moved data %+v", m)
	}

	if err := e.Locations.Delete(ctx, shelf.ID); err != nil {
		t.Fatal(err)
	}
	evs = since(t, e, 10)
	if len(evs) != 1 || evs[0].Type != location.EventDeleted || evs[0].Subject != shelf.ID {
		t.Fatalf("delete %+v", evs)
	}
	if d := decode[location.DeletedData](t, evs[0]); d != (location.DeletedData{ID: shelf.ID, SiteID: "paris", ParentID: cab.ID}) {
		t.Fatalf("deleted data %+v", d)
	}
	// Failed writes publish nothing.
	if err := e.Locations.Delete(ctx, other.ID); code(err) != "location_not_empty" {
		t.Fatal(err)
	}
	if err := e.Locations.Delete(ctx, cab.ID); err != nil {
		t.Fatal(err)
	}
	if n := len(e.Events(t, topic)); n != 12 {
		t.Fatalf("%d events", n)
	}
}

// reject makes MongoDB refuse the writes of coll whose document does not match validator.
func reject(t *testing.T, e *testenv.Env, coll string, validator bson.D) {
	t.Helper()
	if err := e.Store.DB.RunCommand(context.Background(), bson.D{{Key: "collMod", Value: coll},
		{Key: "validator", Value: validator}}).Err(); err != nil {
		t.Fatal(err)
	}
}

func TestEventsRollback(t *testing.T) {
	e := testenv.New(t)
	ctx := testenv.Ctx()
	room := create(t, e, "", "room", "Salle A")
	cab := create(t, e, room.ID, "furniture", "Armoire")
	other := create(t, e, "", "room", "Salle B")
	in := item.Input{Fields: item.Fields{Kind: item.KindTool, Name: "Pince", SiteID: "paris", LocationID: cab.ID}}
	if _, err := e.Items.Create(ctx, in); err != nil {
		t.Fatal(err)
	}
	before := len(e.Events(t, topic))
	reject(t, e, "locations", bson.D{{Key: "name", Value: bson.D{{Key: "$ne", Value: "boom"}}}})
	if _, err := e.Locations.Update(ctx, cab.ID, location.Patch{Name: ptr("boom")}); err == nil {
		t.Fatal("rejected update accepted")
	}
	reject(t, e, "items", bson.D{{Key: "never", Value: bson.D{{Key: "$exists", Value: true}}}})
	if _, err := e.Locations.Move(ctx, cab.ID, other.ID); err == nil {
		t.Fatal("rejected move accepted")
	}
	if l, _ := e.Locations.Get(ctx, cab.ID); l.ParentID != room.ID || l.Name != "Armoire" {
		t.Fatalf("not rolled back %+v", l)
	}
	if n := len(e.Events(t, topic)); n != before {
		t.Fatalf("%d events after failed writes, want %d", n, before)
	}
}

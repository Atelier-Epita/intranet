package item_test

import (
	"slices"
	"testing"
	"time"

	"github.com/Atelier-Epita/intranet/services/inventory/internal/item"
	"github.com/Atelier-Epita/intranet/services/inventory/internal/testenv"
)

func TestUpdate(t *testing.T) {
	e := testenv.New(t)
	ctx := testenv.Ctx()
	it := mustCreate(t, e, tool("Scie"))
	p := item.Patch{Name: ptr("Scie sauteuse"), Brand: ptr("Makita"), Tags: &[]string{"Bois"}, ProjectID: ptr("p1"),
		Purchase: &item.Purchase{Supplier: "x"}, CustomFields: &map[string]string{"k": "v"}, Version: ptr(int64(1)),
		Description: ptr("d"), Category: ptr("coupe"), Model: ptr("m"), Serial: ptr("s"),
		RequiredTrainingTypeIDs: &[]string{"t1"}, Photos: &[]string{"01JAAAAAAAAAAAAAAAAAAAAAAA"}}
	got, err := e.Items.Update(ctx, it.ID, p)
	if err != nil || got.Version != 2 || got.Name != "Scie sauteuse" || got.ProjectID != "p1" || got.Tags[0] != "bois" {
		t.Fatalf("update: %+v %v", got, err)
	}
	if !slices.Contains(got.SearchTerms, "makita") {
		t.Fatalf("terms %v", got.SearchTerms)
	}
	if same, err := e.Items.Update(ctx, it.ID, item.Patch{Name: ptr("Scie sauteuse")}); err != nil || same.Version != 2 {
		t.Fatalf("no-op update: %v %d", err, same.Version)
	}
	if _, err := e.Items.Update(ctx, it.ID, item.Patch{Name: ptr("x"), Version: ptr(int64(1))}); code(t, err) != "version_mismatch" {
		t.Fatal(err)
	}
	if _, err := e.Items.Update(ctx, it.ID, item.Patch{UnitCost: ptr(1.0)}); code(t, err) != "validation_failed" && err == nil {
		t.Fatal("unit cost accepted on a tool")
	}
	if _, err := e.Items.Update(ctx, it.ID, item.Patch{Name: ptr("")}); err == nil {
		t.Fatal("empty name accepted")
	}
	if _, err := e.Items.Update(ctx, "missing", item.Patch{}); code(t, err) != "item_not_found" {
		t.Fatal(err)
	}
	c := mustCreate(t, e, consumable("Colle", 2))
	c, err = e.Items.Update(ctx, c.ID, item.Patch{LowStockThreshold: ptr(5.0), UnitCost: ptr(2.0)})
	if err != nil || !c.LowStock || *c.UnitCost != 2 {
		t.Fatalf("threshold: %+v %v", c, err)
	}
	c, err = e.Items.Update(ctx, c.ID, item.Patch{ClearLowStockThreshold: true})
	if err != nil || c.LowStock || c.LowStockThreshold != nil {
		t.Fatalf("clear threshold: %+v %v", c, err)
	}
}

func TestStatusAndMove(t *testing.T) {
	e := testenv.New(t)
	ctx := testenv.Ctx()
	it := mustCreate(t, e, tool("Ponceuse"))
	if _, err := e.Items.ChangeStatus(ctx, it.ID, item.StatusBorrowed, ""); err == nil {
		t.Fatal("manual borrow accepted")
	}
	if _, err := e.Items.ChangeStatus(ctx, it.ID, item.StatusBroken, string(make([]rune, 501))); err == nil {
		t.Fatal("long reason accepted")
	}
	got, err := e.Items.ChangeStatus(ctx, it.ID, item.StatusMaintenance, "courroie")
	if err != nil || got.Status != item.StatusMaintenance {
		t.Fatalf("status: %v", err)
	}
	if again, err := e.Items.ChangeStatus(ctx, it.ID, item.StatusMaintenance, ""); err != nil || again.Version != got.Version {
		t.Fatalf("same status: %v", err)
	}
	a, b := mustLocation(t, e, "", "A"), mustLocation(t, e, "", "B")
	moved, err := e.Items.Move(ctx, it.ID, "", a.ID)
	if err != nil || moved.LocationID != a.ID || moved.LocationPath != a.Path {
		t.Fatalf("move: %v", err)
	}
	if same, err := e.Items.Move(ctx, it.ID, "paris", a.ID); err != nil || same.Version != moved.Version {
		t.Fatalf("same move: %v", err)
	}
	if _, err := e.Items.Move(ctx, it.ID, "Bad Site", ""); err == nil {
		t.Fatal("bad site accepted")
	}
	if _, err := e.Items.Move(ctx, it.ID, "strasbourg", b.ID); err == nil {
		t.Fatal("location of another site accepted")
	}
	moved, err = e.Items.Move(ctx, it.ID, "strasbourg", "")
	if err != nil || moved.SiteID != "strasbourg" || moved.LocationPath != "" {
		t.Fatalf("site move: %v", err)
	}
	if _, err := e.Items.Move(ctx, "missing", "", ""); code(t, err) != "item_not_found" {
		t.Fatal(err)
	}
	want := []string{item.EventCreated, item.EventStatusChanged, item.EventMoved, item.EventMoved}
	if got := e.EventTypes(t, "inventory.item.v1"); !slices.Equal(got, want) {
		t.Fatalf("events %v", got)
	}
}

func TestDeleteRestorePurge(t *testing.T) {
	e := testenv.New(t)
	ctx := testenv.Ctx()
	room := mustLocation(t, e, "", "Atelier")
	in := tool("Fraiseuse")
	in.LocationID = room.ID
	it := mustCreate(t, e, in)
	del, err := e.Items.Delete(ctx, it.ID)
	if err != nil || del.DeletedAt == nil || !del.PurgeAt.Equal(e.Clock.Now().Add(24*time.Hour)) {
		t.Fatalf("delete: %v", err)
	}
	if _, err := e.Items.Delete(ctx, it.ID); code(t, err) != "item_deleted" {
		t.Fatal(err)
	}
	if _, err := e.Items.Update(ctx, it.ID, item.Patch{Name: ptr("x")}); code(t, err) != "item_deleted" {
		t.Fatal(err)
	}
	if err := e.Locations.Delete(ctx, room.ID); err != nil {
		t.Fatalf("location holding only deleted items: %v", err)
	}
	res, err := e.Items.Restore(ctx, it.ID)
	if err != nil || res.DeletedAt != nil || res.LocationID != "" {
		t.Fatalf("restore: %+v %v", res, err)
	}
	if _, err := e.Items.Restore(ctx, it.ID); code(t, err) != "item_not_deleted" {
		t.Fatal(err)
	}
	if _, err := e.Items.Delete(ctx, it.ID); err != nil {
		t.Fatal(err)
	}
	other := mustCreate(t, e, tool("Tour"))
	if n, err := e.Items.PurgeDue(ctx); err != nil || n != 0 {
		t.Fatalf("early purge: %d %v", n, err)
	}
	e.Clock.Add(25 * time.Hour)
	if n, err := e.Items.PurgeDue(ctx); err != nil || n != 1 {
		t.Fatalf("purge: %d %v", n, err)
	}
	if _, err := e.Items.Load(ctx, it.ID); code(t, err) != "item_not_found" {
		t.Fatal(err)
	}
	if err := e.Items.Purge(ctx, other.ID, true); err != nil {
		t.Fatal(err)
	}
	if err := e.Items.Purge(ctx, other.ID, true); code(t, err) != "item_not_found" {
		t.Fatal(err)
	}
	evs := e.EventTypes(t, "inventory.item.v1")
	if evs[len(evs)-1] != item.EventPurged {
		t.Fatalf("events %v", evs)
	}
}

func TestCustody(t *testing.T) {
	e := testenv.New(t)
	ctx := testenv.Ctx()
	it := mustCreate(t, e, tool("Visseuse"))
	for range 2 {
		if err := e.Items.CheckOut(ctx, it.ID, "s1"); err != nil {
			t.Fatal(err)
		}
	}
	got, _ := e.Items.Load(ctx, it.ID)
	if got.Status != item.StatusBorrowed || got.Custody.SheetID != "s1" || got.UseCount != 1 || got.Version != 2 {
		t.Fatalf("checkout: %+v", got)
	}
	if err := e.Items.Return(ctx, it.ID, "other"); err != nil {
		t.Fatal(err)
	}
	if got, _ = e.Items.Load(ctx, it.ID); got.Status != item.StatusBorrowed {
		t.Fatal("returned by another sheet")
	}
	for range 2 {
		if err := e.Items.Return(ctx, it.ID, "s1"); err != nil {
			t.Fatal(err)
		}
	}
	if got, _ = e.Items.Load(ctx, it.ID); got.Status != item.StatusAvailable || got.Custody != nil || got.Version != 3 {
		t.Fatalf("return: %+v", got)
	}
	if err := e.Items.CheckOut(ctx, "missing", "s1"); err != nil {
		t.Fatalf("unknown item: %v", err)
	}
}

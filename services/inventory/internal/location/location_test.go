package location_test

import (
	"fmt"
	"strings"
	"testing"

	"github.com/Atelier-Epita/intranet/pkg/authzclient"
	"github.com/Atelier-Epita/intranet/pkg/problem"
	"github.com/Atelier-Epita/intranet/services/inventory/internal/item"
	"github.com/Atelier-Epita/intranet/services/inventory/internal/location"
	"github.com/Atelier-Epita/intranet/services/inventory/internal/testenv"
)

func code(err error) string {
	if err == nil {
		return ""
	}
	return problem.From(err).Code
}

func create(t *testing.T, e *testenv.Env, parent, typ, name string) location.Location {
	t.Helper()
	l, err := e.Locations.Create(testenv.Ctx(), location.Input{SiteID: "paris", ParentID: parent, Type: typ, Name: name})
	if err != nil {
		t.Fatalf("create %s: %v", name, err)
	}
	return l
}

func TestValidate(t *testing.T) {
	bad := []location.Input{{}, {SiteID: "paris", Type: "salle", Name: "a/b"}, {SiteID: "paris", Type: "Salle", Name: "a"},
		{SiteID: "paris", Type: "salle", Name: "a", Description: strings.Repeat("x", 1001)}}
	for i, in := range bad {
		if in.Validate() == nil {
			t.Errorf("input %d accepted", i)
		}
	}
	for i, p := range []location.Patch{{Name: new(string)}, {Type: new(string)}, {Description: new(string)}} {
		if err := p.Validate(); (err == nil) != (i == 2) {
			t.Errorf("patch %d: %v", i, err)
		}
	}
	if ids := location.IDsOf("/a/b/"); len(ids) != 2 || ids[1] != "b" {
		t.Fatal(ids)
	}
}

func TestTree(t *testing.T) {
	e := testenv.New(t)
	ctx := testenv.Ctx()
	room := create(t, e, "", "salle", "Salle A")
	cab := create(t, e, room.ID, "meuble", "Armoire 1")
	shelf := create(t, e, cab.ID, "etagere", "Étagère haute")
	if shelf.Path != room.Path+cab.ID+"/"+shelf.ID+"/" || shelf.Depth != 2 {
		t.Fatalf("path %s depth %d", shelf.Path, shelf.Depth)
	}
	if _, err := e.Locations.Create(ctx, location.Input{SiteID: "paris", Type: "salle", Name: "salle a"}); code(err) != "location_exists" {
		t.Fatalf("duplicate: %v", err)
	}
	if _, err := e.Locations.Create(ctx, location.Input{SiteID: "paris", Type: "piece", Name: "x"}); err == nil {
		t.Fatal("unknown type accepted")
	}
	if _, err := e.Locations.Create(ctx, location.Input{SiteID: "strasbourg", ParentID: room.ID, Type: "salle", Name: "x"}); err == nil {
		t.Fatal("parent of another site accepted")
	}
	v, err := e.Locations.View(ctx, shelf)
	if err != nil || len(v.Ancestors) != 2 || v.Ancestors[0].Name != "Salle A" {
		t.Fatalf("view %+v %v", v, err)
	}
	if n, _ := e.Locations.Names(ctx, shelf); n != "Salle A/Armoire 1/Étagère haute" {
		t.Fatal(n)
	}
	for _, ref := range []string{shelf.ID, "salle a / ARMOIRE 1/etagere haute"} {
		if got, err := e.Locations.Resolve(ctx, "paris", ref); err != nil || got.ID != shelf.ID {
			t.Errorf("resolve %q: %v", ref, err)
		}
	}
	for _, ref := range []string{"Salle A/Nope", "Salle A//x"} {
		if _, err := e.Locations.Resolve(ctx, "paris", ref); err == nil {
			t.Errorf("resolve %q succeeded", ref)
		}
	}
	upd, err := e.Locations.Update(ctx, cab.ID, location.Patch{Name: ptr("Armoire bleue"), Type: ptr("bac"), Description: ptr("d")})
	if err != nil || upd.Name != "Armoire bleue" || upd.Type != "bac" {
		t.Fatalf("update %v", err)
	}
	if _, err := e.Locations.Update(ctx, cab.ID, location.Patch{Type: ptr("nope")}); err == nil {
		t.Fatal("unknown type accepted")
	}
	if _, err := e.Locations.Update(ctx, "missing", location.Patch{}); code(err) != "location_not_found" {
		t.Fatal(err)
	}

	// Move the cabinet (and its shelf, and the items they hold) under another room.
	in := item.Input{Fields: item.Fields{Kind: item.KindTool, Name: "Pince", SiteID: "paris", LocationID: shelf.ID}}
	it, err := e.Items.Create(ctx, in)
	if err != nil {
		t.Fatal(err)
	}
	other := create(t, e, "", "salle", "Salle B")
	moved, err := e.Locations.Move(ctx, cab.ID, other.ID)
	if err != nil || moved.Path != other.Path+cab.ID+"/" || moved.Depth != 1 {
		t.Fatalf("move %+v %v", moved, err)
	}
	s, _ := e.Locations.Get(ctx, shelf.ID)
	got, _ := e.Items.Load(ctx, it.ID)
	if s.Path != moved.Path+shelf.ID+"/" || got.LocationPath != s.Path {
		t.Fatalf("subtree paths %s %s", s.Path, got.LocationPath)
	}
	if _, err := e.Locations.Move(ctx, cab.ID, shelf.ID); err == nil {
		t.Fatal("cycle accepted")
	}
	if _, err := e.Locations.Move(ctx, cab.ID, "missing"); err == nil {
		t.Fatal("missing parent accepted")
	}
	if same, err := e.Locations.Move(ctx, cab.ID, other.ID); err != nil || same.ParentID != other.ID {
		t.Fatal(err)
	}
	if root, err := e.Locations.Move(ctx, cab.ID, ""); err != nil || root.Depth != 0 {
		t.Fatalf("to root: %v", err)
	}

	if err := e.Locations.Delete(ctx, cab.ID); code(err) != "location_not_empty" {
		t.Fatalf("delete with children: %v", err)
	}
	if err := e.Locations.Delete(ctx, shelf.ID); code(err) != "location_not_empty" {
		t.Fatalf("delete with items: %v", err)
	}
	if _, err := e.Items.Move(ctx, it.ID, "", ""); err != nil {
		t.Fatal(err)
	}
	if err := e.Locations.Delete(ctx, shelf.ID); err != nil {
		t.Fatal(err)
	}
	if err := e.Locations.Delete(ctx, shelf.ID); code(err) != "location_not_found" {
		t.Fatal(err)
	}
}

func TestDepth(t *testing.T) {
	e := testenv.New(t)
	parent := ""
	var chain []location.Location
	for i := range location.MaxDepth {
		l := create(t, e, parent, "bac", fmt.Sprint("n", i))
		chain, parent = append(chain, l), l.ID
	}
	if _, err := e.Locations.Create(testenv.Ctx(), location.Input{SiteID: "paris", ParentID: parent, Type: "bac", Name: "x"}); err == nil {
		t.Fatal("too deep accepted")
	}
	other := create(t, e, create(t, e, "", "salle", "other").ID, "bac", "deeper")
	if _, err := e.Locations.Move(testenv.Ctx(), chain[1].ID, other.ID); err == nil {
		t.Fatal("deep move accepted")
	}
}

func TestListAndEach(t *testing.T) {
	e := testenv.New(t)
	ctx := testenv.Ctx()
	a := create(t, e, "", "salle", "Atelier bois")
	b := create(t, e, a.ID, "meuble", "Établi")
	c, err := e.Locations.Create(ctx, location.Input{SiteID: "strasbourg", Type: "salle", Name: "Fablab"})
	if err != nil {
		t.Fatal(err)
	}
	all := authzclient.Scope{All: true}
	cases := []struct {
		f    location.Filter
		want int
	}{
		{location.Filter{Scope: all}, 3}, {location.Filter{Site: "paris", Scope: all}, 2},
		{location.Filter{Parent: "root", Scope: all}, 2}, {location.Filter{Parent: a.ID, Scope: all}, 1},
		{location.Filter{Under: a.ID, Scope: all}, 1}, {location.Filter{Query: "etab", Scope: all}, 1},
		{location.Filter{Scope: authzclient.Scope{Sites: []string{"strasbourg"}}}, 1},
		{location.Filter{Scope: authzclient.Scope{IDs: []string{b.ID, c.ID}}}, 2},
	}
	for i, tc := range cases {
		ls, err := e.Locations.List(ctx, tc.f, "", 10)
		if err != nil || len(ls) != tc.want {
			t.Errorf("case %d: %d %v", i, len(ls), err)
		}
	}
	if _, err := e.Locations.List(ctx, location.Filter{Under: "missing", Scope: all}, "", 10); err == nil {
		t.Fatal("missing under accepted")
	}
	var order []string
	if err := e.Locations.Each(ctx, location.Filter{Site: "paris", Scope: all}, func(l location.Location) error {
		order = append(order, l.Name)
		return nil
	}); err != nil || strings.Join(order, ",") != "Atelier bois,Établi" {
		t.Fatalf("each %v %v", order, err)
	}
	if err := e.Locations.Each(ctx, location.Filter{Under: "missing"}, nil); err == nil {
		t.Fatal("missing under accepted")
	}
}

func TestTypes(t *testing.T) {
	e := testenv.New(t)
	ctx := testenv.Ctx()
	ts, err := e.Locations.Types(ctx, "paris")
	if err != nil || len(ts) != 4 || ts[0].Key != "salle" || ts[2].Name != "Étagère" {
		t.Fatalf("defaults %+v %v", ts, err)
	}
	if err := e.Locations.Seed(ctx, []string{"paris"}); err != nil {
		t.Fatal(err)
	}
	typ, err := e.Locations.CreateType(ctx, "paris", location.TypeInput{Key: "tiroir", Name: "Tiroir", Order: 50})
	if err != nil {
		t.Fatal(err)
	}
	if _, err := e.Locations.CreateType(ctx, "paris", location.TypeInput{Key: "tiroir", Name: "x"}); code(err) != "location_type_exists" {
		t.Fatal(err)
	}
	if _, err := e.Locations.CreateType(ctx, "Bad!", location.TypeInput{Key: "k", Name: "x"}); err == nil {
		t.Fatal("bad site accepted")
	}
	if _, err := e.Locations.CreateType(ctx, "paris", location.TypeInput{Key: "K", Name: ""}); err == nil {
		t.Fatal("bad type accepted")
	}
	if site, err := e.Locations.TypeSite(ctx, typ.ID); err != nil || site != "paris" {
		t.Fatal(site, err)
	}
	upd, err := e.Locations.UpdateType(ctx, typ.ID, location.TypeInput{Key: "ignored", Name: "Tiroirs", Order: 5})
	if err != nil || upd.Key != "tiroir" || upd.Order != 5 {
		t.Fatalf("update %+v %v", upd, err)
	}
	if _, err := e.Locations.UpdateType(ctx, typ.ID, location.TypeInput{Order: -1}); err == nil {
		t.Fatal("bad update accepted")
	}
	create(t, e, "", "tiroir", "T1")
	if err := e.Locations.DeleteType(ctx, typ.ID); code(err) != "location_type_in_use" {
		t.Fatal(err)
	}
	other, _ := e.Locations.CreateType(ctx, "paris", location.TypeInput{Key: "boite", Name: "Boîte"})
	if err := e.Locations.DeleteType(ctx, other.ID); err != nil {
		t.Fatal(err)
	}
	if err := e.Locations.DeleteType(ctx, other.ID); code(err) != "location_type_not_found" {
		t.Fatal(err)
	}
	if _, err := e.Locations.UpdateType(ctx, "missing", location.TypeInput{}); err == nil {
		t.Fatal("missing type updated")
	}
}

func ptr[T any](v T) *T { return &v }

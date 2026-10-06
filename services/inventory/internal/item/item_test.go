package item_test

import (
	"context"
	"slices"
	"strings"
	"testing"

	"github.com/Atelier-Epita/intranet/pkg/problem"
	"github.com/Atelier-Epita/intranet/services/inventory/internal/item"
	"github.com/Atelier-Epita/intranet/services/inventory/internal/location"
	"github.com/Atelier-Epita/intranet/services/inventory/internal/testenv"
)

func ptr[T any](v T) *T { return &v }

func code(t *testing.T, err error) string {
	t.Helper()
	if err == nil {
		return ""
	}
	return problem.From(err).Code
}

func tool(name string) item.Input {
	return item.Input{Fields: item.Fields{Kind: item.KindTool, Name: name, SiteID: "paris"}}
}

func consumable(name string, qty float64) item.Input {
	return item.Input{Fields: item.Fields{Kind: item.KindConsumable, Name: name, SiteID: "paris", Unit: "m",
		UnitCost: ptr(0.5)}, Quantity: &qty}
}

func mustCreate(t *testing.T, e *testenv.Env, in item.Input) item.Item {
	t.Helper()
	it, err := e.Items.Create(testenv.Ctx(), in)
	if err != nil {
		t.Fatalf("create %s: %v", in.Name, err)
	}
	return it
}

func mustLocation(t *testing.T, e *testenv.Env, parent, name string) location.Location {
	t.Helper()
	l, err := e.Locations.Create(testenv.Ctx(), location.Input{SiteID: "paris", ParentID: parent, Type: "salle", Name: name})
	if err != nil {
		t.Fatal(err)
	}
	return l
}

func TestCodes(t *testing.T) {
	c := item.NewCode()
	if len(c) != 10 || !strings.HasPrefix(c, "A-") || c == item.NewCode() {
		t.Fatalf("code %q", c)
	}
	for in, want := range map[string]string{"a-7k3qz0md": "A-7K3QZ0MD", "A7K3QZOMD": "A-7K3QZ0MD", "\ta-ilo\n": "A-110"} {
		if got := item.NormalizeCode(in); got != want {
			t.Errorf("NormalizeCode(%q) = %q, want %q", in, got, want)
		}
	}
}

func TestValidate(t *testing.T) {
	bad := []item.Input{
		{},
		{Fields: item.Fields{Kind: "x", Name: "n", SiteID: "paris"}},
		{Fields: item.Fields{Kind: item.KindTool, Name: "n", SiteID: "Paris!"}},
		{Fields: item.Fields{Kind: item.KindTool, Name: "n", SiteID: "paris", Unit: "m"}},
		{Fields: item.Fields{Kind: item.KindConsumable, Name: "n", SiteID: "paris", Unit: "furlong"}},
		{Fields: item.Fields{Kind: item.KindTool, Name: "n", SiteID: "paris", Photos: []string{"nope"}}},
		{Fields: item.Fields{Kind: item.KindTool, Name: "n", SiteID: "paris", Tags: []string{" "}}},
		{Fields: item.Fields{Kind: item.KindTool, Name: "n", SiteID: "paris", CustomFields: map[string]string{"": "v"}}},
		{Fields: item.Fields{Kind: item.KindTool, Name: "n", SiteID: "paris", Purchase: &item.Purchase{Date: "06/10/2026"}}},
		{Fields: item.Fields{Kind: item.KindTool, Name: "n", SiteID: "paris", RequiredTrainingTypeIDs: []string{"a b"}}},
		{Fields: item.Fields{Kind: item.KindTool, Name: "n", SiteID: "paris"}, Status: "casse"},
		{Fields: item.Fields{Kind: item.KindConsumable, Name: "n", SiteID: "paris", Unit: "m"}, Quantity: ptr(-1.0)},
	}
	for i, in := range bad {
		if err := in.Validate(); problem.From(err).Status != 422 {
			t.Errorf("input %d: got %v, want validation error", i, err)
		}
	}
	ok := item.Input{Fields: item.Fields{Kind: item.KindTool, Name: "Perceuse", SiteID: "paris",
		Purchase:     &item.Purchase{Price: ptr(120.0), Date: "2026-01-02", Supplier: "Leroy"},
		CustomFields: map[string]string{"couleur": "bleu"}, RequiredTrainingTypeIDs: []string{"perceuse"}}}
	if err := ok.Validate(); err != nil {
		t.Fatal(err)
	}
	patches := []item.Patch{{Name: ptr("")}, {Brand: ptr(strings.Repeat("x", 101))}, {ProjectID: ptr("a b")},
		{Photos: &[]string{"x"}}, {Tags: &[]string{""}}, {CustomFields: &map[string]string{"": ""}},
		{RequiredTrainingTypeIDs: &[]string{"a b"}}, {UnitCost: ptr(-1.0)}}
	for i, p := range patches {
		if err := p.Validate(); err == nil {
			t.Errorf("patch %d accepted", i)
		}
	}
}

func TestCreate(t *testing.T) {
	e := testenv.New(t)
	ctx := testenv.Ctx()
	room := mustLocation(t, e, "", "Salle A")
	in := tool("  Perceuse à percussion ")
	in.LocationID, in.Tags, in.Brand = room.ID, []string{"Électro portatif", "électro-portatif", "bois"}, "Bosch"
	it := mustCreate(t, e, in)
	if it.Name != "Perceuse à percussion" || it.Status != item.StatusAvailable || it.Version != 1 ||
		it.LocationPath != room.Path || !slices.Equal(it.Tags, []string{"electro-portatif", "bois"}) {
		t.Fatalf("item %+v", it)
	}
	if !slices.Contains(it.SearchTerms, "perceuse") || !slices.Contains(it.SearchTerms, "bosch") {
		t.Fatalf("terms %v", it.SearchTerms)
	}
	if got := e.Items.QRURL(it.ShortCode); got != "https://atelier.test/q/"+it.ShortCode {
		t.Fatal(got)
	}
	c := mustCreate(t, e, consumable("Fil PLA", 3))
	if *c.Quantity != 3 || c.LowStock {
		t.Fatalf("consumable %+v", c)
	}
	low := consumable("Vis", 0)
	low.Quantity, low.LowStockThreshold = nil, ptr(5.0)
	if v := mustCreate(t, e, low); *v.Quantity != 0 || !v.LowStock {
		t.Fatalf("low %+v", v)
	}
	bad := tool("x")
	bad.LocationID = "missing"
	if _, err := e.Items.Create(ctx, bad); problem.From(err).Fields["location_id"] != "not_found" {
		t.Fatalf("missing location: %v", err)
	}
	bad.SiteID, bad.LocationID = "strasbourg", room.ID
	if _, err := e.Items.Create(ctx, bad); problem.From(err).Fields["location_id"] != "not_found" {
		t.Fatalf("other site location: %v", err)
	}
	if _, err := e.Items.Create(ctx, item.Input{}); err == nil {
		t.Fatal("invalid input accepted")
	}
	if got := e.EventTypes(t, "inventory.item.v1"); len(got) != 3 || got[0] != item.EventCreated {
		t.Fatalf("events %v", got)
	}
	if acts := e.Actions(t); !slices.Contains(acts, "inventory.item.create") {
		t.Fatalf("audit %v", acts)
	}
}

func TestCodeCollision(t *testing.T) {
	e := testenv.New(t)
	codes := []string{"A-AAAAAAAA", "A-AAAAAAAA", "A-BBBBBBBB"}
	e.Items.Codes = func() string { c := codes[0]; codes = codes[1:]; return c }
	a, b := mustCreate(t, e, tool("a")), mustCreate(t, e, tool("b"))
	if a.ShortCode != "A-AAAAAAAA" || b.ShortCode != "A-BBBBBBBB" {
		t.Fatalf("codes %s %s", a.ShortCode, b.ShortCode)
	}
	got, err := e.Items.ByCode(context.Background(), "a-bbbbbbbb")
	if err != nil || got.ID != b.ID {
		t.Fatalf("by code: %v", err)
	}
	if _, err := e.Items.ByCode(context.Background(), "A-ZZZZZZZZ"); code(t, err) != "item_not_found" {
		t.Fatal(err)
	}
}

package production_test

import (
	"slices"
	"testing"

	"github.com/Atelier-Epita/intranet/pkg/ids"
	"github.com/Atelier-Epita/intranet/services/sales/internal/order"
	"github.com/Atelier-Epita/intranet/services/sales/internal/production"
)

// amend changes the hoodie quantity of an order (the first line, then the embroidery).
func (s *shop) amend(t *testing.T, o order.Order, qty int64) order.Order {
	t.Helper()
	in := s.input(qty, 0)
	in.Lines[0].ID, in.Lines[1].ID, in.Reason = o.Lines[0].ID, o.Lines[1].ID, "changement de quantité"
	got, err := s.Orders.Update(ctx, o, in)
	if err != nil {
		t.Fatalf("amend: %v", err)
	}
	return got
}

func TestAttachDesignsByScope(t *testing.T) {
	s := newShop(t)
	o := s.produced(t, 4, 2)
	units := s.units(t, o)
	hoodies, bags := units[:4], units[4:]
	logo, back, name := ids.New(), ids.New(), ids.New()

	ds, err := s.Production.Attach(ctx, o.ID, production.DesignInput{AssetID: logo, Scope: production.ScopeOrder})
	if err != nil || len(ds) != 1 || ds[0].Scope != production.ScopeOrder || ds[0].ProjectID != o.ProjectID {
		t.Fatalf("order scope %+v %v", ds, err)
	}
	for _, u := range units {
		if got := s.item(t, u.ID).AssetIDs; !slices.Equal(got, []string{logo}) {
			t.Fatalf("%s assets %v", u.Code, got)
		}
	}
	if _, err := s.Production.Attach(ctx, o.ID, production.DesignInput{AssetID: back, Scope: production.ScopeLine, LineID: hoodies[0].LineID}); err != nil {
		t.Fatal(err)
	}
	if _, err := s.Production.Attach(ctx, o.ID, production.DesignInput{AssetID: name, Scope: production.ScopeItems, ItemIDs: []string{hoodies[1].ID, bags[0].ID}}); err != nil {
		t.Fatal(err)
	}
	if got := s.item(t, hoodies[1].ID).AssetIDs; len(got) != 3 {
		t.Fatalf("hoodie 2 %v", got)
	}
	if got := s.item(t, bags[1].ID).AssetIDs; !slices.Equal(got, []string{logo}) {
		t.Fatalf("bag 2 %v", got)
	}
	all, err := s.Production.Designs(ctx, o.ID)
	if err != nil || len(all) != 3 {
		t.Fatalf("designs %d %v", len(all), err)
	}
	if len(s.Published(t, "sales.design.v1", "sales.design.attached")) != 3 || len(s.Audits(t, "sales.design.attach")) != 3 {
		t.Fatal("events or audit")
	}
	hist, err := s.Production.History(ctx, s.item(t, hoodies[1].ID))
	if err != nil || len(hist) < 4 {
		t.Fatalf("history %+v %v", hist, err)
	}
}

func TestAttachDesignsErrors(t *testing.T) {
	s := newShop(t)
	asset := ids.New()
	o := s.confirmed(t, s.input(1, 0))
	_, err := s.Production.Attach(ctx, o.ID, production.DesignInput{AssetID: asset, Scope: production.ScopeOrder})
	code(t, err, "no_project")

	o = s.produced(t, 2, 0)
	for _, c := range []struct {
		in    production.DesignInput
		key   string
		value string
	}{
		{production.DesignInput{Scope: production.ScopeOrder}, "asset_id", "required"},
		{production.DesignInput{AssetID: asset, Scope: production.ScopeLine}, "line_id", "required"},
		{production.DesignInput{AssetID: asset, Scope: production.ScopeItems}, "item_ids", "required"},
		{production.DesignInput{AssetID: asset, Scope: production.ScopeItems, ItemIDs: []string{ids.New()}}, "scope", "no_target"},
		{production.DesignInput{AssetID: asset, Scope: production.ScopeLine, LineID: ids.New()}, "scope", "no_target"},
		{production.DesignInput{Mapping: []production.MapEntry{{Code: "P-ZZZZZZZZ", AssetID: asset}}}, "mapping[0].code", "unknown"},
	} {
		_, err := s.Production.Attach(ctx, o.ID, c.in)
		field(t, err, c.key, c.value)
	}
}

func TestAttachDesignsFromAMapping(t *testing.T) {
	s := newShop(t)
	o := s.produced(t, 3, 0)
	hoodies := s.units(t, o)
	a, b := ids.New(), ids.New()
	ds, err := s.Production.Attach(ctx, o.ID, production.DesignInput{Mapping: []production.MapEntry{
		{Code: hoodies[0].Code, AssetID: a}, {Code: " " + hoodies[1].Code[:2] + hoodies[1].Code[2:], AssetID: b}, {Code: hoodies[2].Code, AssetID: a},
	}})
	if err != nil || len(ds) != 2 || ds[0].AssetID != a || len(ds[0].ItemIDs) != 2 || ds[1].AssetID != b {
		t.Fatalf("mapping %+v %v", ds, err)
	}
	if got := s.item(t, hoodies[1].ID).AssetIDs; !slices.Equal(got, []string{b}) {
		t.Fatalf("assets %v", got)
	}
}

func TestPromoteAndRestrictADesign(t *testing.T) {
	s := newShop(t)
	o := s.produced(t, 3, 0)
	hoodies := s.units(t, o)
	asset := ids.New()
	ds, err := s.Production.Attach(ctx, o.ID, production.DesignInput{AssetID: asset, Scope: production.ScopeItems, ItemIDs: []string{hoodies[0].ID}})
	if err != nil {
		t.Fatal(err)
	}
	// Promoted to global: every unit has it.
	d, err := s.Production.Rescope(ctx, ds[0], production.DesignPatch{Scope: production.ScopeOrder})
	if err != nil || d.Scope != production.ScopeOrder || d.ItemIDs != nil || d.Version != 2 {
		t.Fatalf("promote %+v %v", d, err)
	}
	for _, h := range hoodies {
		if got := s.item(t, h.ID).AssetIDs; !slices.Equal(got, []string{asset}) {
			t.Fatalf("after promotion %v", got)
		}
	}
	// Restricted again: only the selection keeps it.
	if _, err := s.Production.Rescope(ctx, d, production.DesignPatch{Scope: production.ScopeItems, ItemIDs: []string{hoodies[2].ID}}); err != nil {
		t.Fatal(err)
	}
	for i, h := range hoodies {
		if got := s.item(t, h.ID).AssetIDs; (i == 2) != (len(got) == 1) {
			t.Fatalf("after restriction %d: %v", i, got)
		}
	}
	_, err = s.Production.Rescope(ctx, d, production.DesignPatch{Scope: production.ScopeLine})
	field(t, err, "line_id", "required")
}

func TestRemoveADesignKeepsAssetsCoveredElsewhere(t *testing.T) {
	s := newShop(t)
	o := s.produced(t, 2, 0)
	hoodies := s.units(t, o)
	asset := ids.New()
	global, err := s.Production.Attach(ctx, o.ID, production.DesignInput{AssetID: asset, Scope: production.ScopeOrder})
	if err != nil {
		t.Fatal(err)
	}
	one, err := s.Production.Attach(ctx, o.ID, production.DesignInput{AssetID: asset, Scope: production.ScopeItems, ItemIDs: []string{hoodies[0].ID}})
	if err != nil {
		t.Fatal(err)
	}
	if err := s.Production.RemoveDesign(ctx, one[0]); err != nil {
		t.Fatal(err)
	}
	if got := s.item(t, hoodies[0].ID).AssetIDs; !slices.Equal(got, []string{asset}) {
		t.Fatalf("still covered: %v", got)
	}
	if err := s.Production.RemoveDesign(ctx, global[0]); err != nil {
		t.Fatal(err)
	}
	if got := s.item(t, hoodies[0].ID).AssetIDs; len(got) != 0 {
		t.Fatalf("removed: %v", got)
	}
	if _, err := s.Production.Design(ctx, global[0].ID); err == nil {
		t.Fatal("removed design still readable")
	}
	_, err = s.Production.Design(ctx, "bad")
	code(t, err, "design_not_found")
	if ds, err := s.Production.Designs(ctx, o.ID); err != nil || len(ds) != 0 {
		t.Fatalf("designs %v %v", ds, err)
	}
}

func TestNewItemsInheritTheGlobalDesigns(t *testing.T) {
	s := newShop(t)
	o := s.produced(t, 2, 0)
	hoodies := s.units(t, o)
	global, line, one := ids.New(), ids.New(), ids.New()
	for _, in := range []production.DesignInput{
		{AssetID: global, Scope: production.ScopeOrder},
		{AssetID: line, Scope: production.ScopeLine, LineID: hoodies[0].LineID},
		{AssetID: one, Scope: production.ScopeItems, ItemIDs: []string{hoodies[0].ID}},
	} {
		if _, err := s.Production.Attach(ctx, o.ID, in); err != nil {
			t.Fatal(err)
		}
	}
	// The line goes from 2 to 3 hoodies: the new one gets the order and line designs only.
	o = s.amend(t, o, 3)
	if _, err := s.Production.Sync(ctx, o); err != nil {
		t.Fatal(err)
	}
	var fresh production.Item
	for _, u := range s.units(t, o) {
		if !slices.Contains([]string{hoodies[0].ID, hoodies[1].ID}, u.ID) {
			fresh = u.Item
		}
	}
	if fresh.ID == "" || !slices.Equal(slices.Sorted(slices.Values(fresh.AssetIDs)), slices.Sorted(slices.Values([]string{global, line}))) {
		t.Fatalf("fresh item %+v", fresh)
	}
}

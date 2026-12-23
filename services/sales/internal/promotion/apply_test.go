package promotion

import (
	"testing"

	"github.com/Atelier-Epita/intranet/services/sales/internal/pricing"
)

var bases = []pricing.Base{
	{LineID: "l1", NetCents: 10000, VATRateBP: 2000, ProductID: "p1", CategoryIDs: []string{"c1"}},
	{LineID: "l2", NetCents: 6000, VATRateBP: 2000, ProductID: "p2", CategoryIDs: []string{"c1"}},
	{LineID: "l3", NetCents: 4000, VATRateBP: 550, ProductID: "p3", CategoryIDs: []string{"c2"}},
	{LineID: "l4", NetCents: 0, VATRateBP: 2000, ProductID: "p4"},
}

func snap(p Promotion, lines ...string) Applied { return Snapshot(p, lines) }

func TestApplyPercentOnOrder(t *testing.T) {
	a := []Applied{snap(Promotion{ID: "x", Kind: KindPercent, Value: 1000, Scope: ScopeOrder, Stacking: Exclusive})}
	d := Apply(bases, a)
	if d["l1"] != 1000 || d["l2"] != 600 || d["l3"] != 400 || d["l4"] != 0 || a[0].Cents != 2000 || len(a[0].Allocations) != 3 {
		t.Fatalf("discounts %v applied %+v", d, a[0])
	}
	if a[0].Allocated("l2") != 600 || a[0].Allocated("zz") != 0 {
		t.Error("Allocated")
	}
}

func TestApplyFixedIsSplitAndCapped(t *testing.T) {
	a := []Applied{snap(Promotion{ID: "x", Kind: KindFixed, Value: 1000, Scope: ScopeProduct, ProductIDs: []string{"p1", "p2"}})}
	d := Apply(bases, a)
	if d["l1"] != 625 || d["l2"] != 375 || a[0].Cents != 1000 {
		t.Fatalf("discounts %v", d)
	}
	big := []Applied{snap(Promotion{ID: "y", Kind: KindFixed, Value: 99999, Scope: ScopeCategory, CategoryIDs: []string{"c2"}})}
	if d := Apply(bases, big); d["l3"] != 4000 || big[0].Cents != 4000 {
		t.Fatalf("not capped: %v", d)
	}
}

func TestApplyLineScopeAndCumulative(t *testing.T) {
	a := []Applied{
		snap(Promotion{ID: "a", Kind: KindPercent, Value: 5000, Scope: ScopeLine, Stacking: Cumulative}, "l1"),
		snap(Promotion{ID: "b", Kind: KindPercent, Value: 1000, Scope: ScopeOrder, Stacking: Cumulative}),
	}
	d := Apply(bases, a)
	if a[0].Cents != 5000 || a[1].Cents != 500+600+400 || d["l1"] != 5500 {
		t.Fatalf("cumulative %v %+v", d, a)
	}
	if a[1].Allocated("l1") != 500 {
		t.Errorf("second promotion applies on what the first left: %+v", a[1].Allocations)
	}
	// Re-applying recomputes from scratch.
	if d2 := Apply(bases, a); d2["l1"] != 5500 || a[0].Cents != 5000 {
		t.Fatalf("recompute %v", d2)
	}
}

func TestCheck(t *testing.T) {
	ex := Applied{PromotionID: "e", Stacking: Exclusive}
	cu := Applied{PromotionID: "c", Stacking: Cumulative, MinOrderCents: 50000}
	line := Applied{PromotionID: "l", Scope: ScopeLine, Stacking: Cumulative}
	f := map[string]string{}
	Check([]Applied{ex}, 0, f)
	if len(f) != 0 {
		t.Fatalf("single exclusive: %v", f)
	}
	Check([]Applied{ex, cu}, 1000, f)
	if f["promotions[0]"] != "exclusive" || f["promotions[1]"] != "min_order" {
		t.Fatalf("combination: %v", f)
	}
	f = map[string]string{}
	Check([]Applied{cu, cu, line}, 90000, f)
	if f["promotions[1]"] != "duplicate" || f["promotions[2].line_ids"] != "required" {
		t.Fatalf("duplicates: %v", f)
	}
}

func TestUsable(t *testing.T) {
	p := Promotion{Active: true, StartsOn: "2026-06-01", EndsOn: "2026-06-30"}
	for today, want := range map[string]string{"2026-05-31": "not_started", "2026-06-01": "", "2026-06-30": "", "2026-07-01": "expired"} {
		if got := p.Usable(today); got != want {
			t.Errorf("Usable(%s) = %q, want %q", today, got, want)
		}
	}
	if (Promotion{}).Usable("2026-06-01") != "inactive" {
		t.Error("inactive")
	}
}

func TestApplyOnlyCoversTheScope(t *testing.T) {
	for name, c := range map[string]struct {
		p    Promotion
		want int64
	}{
		"product":            {Promotion{Scope: ScopeProduct, ProductIDs: []string{"p1"}}, 1000},
		"category":           {Promotion{Scope: ScopeCategory, CategoryIDs: []string{"c1"}}, 1600},
		"product without ID": {Promotion{Scope: ScopeProduct}, 0},
		"line without lines": {Promotion{Scope: ScopeLine}, 0},
	} {
		c.p.Kind, c.p.Value = KindPercent, 1000
		a := []Applied{snap(c.p)}
		if Apply(bases, a); a[0].Cents != c.want {
			t.Errorf("%s: %d, want %d", name, a[0].Cents, c.want)
		}
	}
}

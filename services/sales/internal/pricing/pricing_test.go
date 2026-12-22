package pricing

import (
	"slices"
	"testing"
)

func TestLineNetRounding(t *testing.T) {
	for _, c := range []struct {
		qty, price int64
		disc       int
		want       int64
	}{
		{2, 1500, 0, 3000},
		{3, 1890, 1000, 5103},
		{1, 333, 5000, 167},
		{1, 1, 5000, 1},
		{0, 100, 0, 0},
		{1_000_000, 10_000_000_000, 0, 10_000_000_000_000_000},
	} {
		if got := LineNet(c.qty, c.price, c.disc); got != c.want {
			t.Errorf("LineNet(%d,%d,%d) = %d, want %d", c.qty, c.price, c.disc, got, c.want)
		}
	}
}

func TestPercentProrateVAT(t *testing.T) {
	if Percent(1999, 1000) != 200 || Percent(-1999, 1000) != -200 || Percent(5, 5000) != 3 {
		t.Error("Percent")
	}
	if Prorate(1000, 1, 3) != 333 || Prorate(1000, 2, 3) != 667 || Prorate(1000, 1, 0) != 0 {
		t.Error("Prorate")
	}
	if Percent(1000, 2000) != 200 || Percent(33, 2000) != 7 || Percent(1000, 0) != 0 {
		t.Error("VAT")
	}
}

func TestAllocate(t *testing.T) {
	sum := func(v []int64) (n int64) {
		for _, x := range v {
			n += x
		}
		return n
	}
	for _, c := range []struct {
		amount  int64
		weights []int64
		want    []int64
	}{
		{100, []int64{1000, 1000, 1000}, []int64{34, 33, 33}},
		{10, []int64{4, 4, 4}, []int64{4, 3, 3}},
		{10, []int64{1, 1, 1}, []int64{1, 1, 1}},
		{5000, []int64{3000, 1000}, []int64{3000, 1000}},
		{0, []int64{10, 20}, []int64{0, 0}},
		{50, []int64{0, 0}, []int64{0, 0}},
		{7, []int64{5, 0, 5}, []int64{4, 0, 3}},
	} {
		got := Allocate(c.amount, c.weights)
		if !slices.Equal(got, c.want) {
			t.Errorf("Allocate(%d,%v) = %v, want %v", c.amount, c.weights, got, c.want)
		}
		if total := sum(c.weights); total > 0 && c.amount > 0 && sum(got) != min(c.amount, total) {
			t.Errorf("Allocate(%d,%v) sums to %d", c.amount, c.weights, sum(got))
		}
		for i, g := range got {
			if g > c.weights[i] {
				t.Errorf("share %d exceeds its weight: %v", i, got)
			}
		}
	}
}

func TestCompute(t *testing.T) {
	bases := []Base{
		{LineID: "a", NetCents: 10000, VATRateBP: 2000},
		{LineID: "b", NetCents: 5000, VATRateBP: 550},
		{LineID: "c", NetCents: 3000, VATRateBP: 2000},
		{LineID: "d", NetCents: 0, VATRateBP: 0},
	}
	tot := Compute(bases, map[string]int64{"a": 1000, "c": 300})
	if tot.GoodsCents != 18000 || tot.DiscountCents != 1300 || tot.NetCents != 16700 {
		t.Fatalf("totals %+v", tot)
	}
	want := []RateTotal{{2000, 11700, 2340}, {550, 5000, 275}, {0, 0, 0}}
	if !slices.Equal(tot.Breakdown, want) || tot.VATCents != 2615 || tot.GrossCents != 19315 {
		t.Fatalf("breakdown %+v", tot)
	}
	if empty := Compute(nil, nil); empty.GrossCents != 0 || empty.Breakdown == nil {
		t.Fatalf("empty %+v", empty)
	}
}

package money

import (
	"math/big"
	"reflect"
	"testing"
)

func TestRoundDiv(t *testing.T) {
	cases := []struct {
		num, den, want int64
	}{
		{10, 4, 3}, {9, 4, 2}, {-10, 4, -3}, {-9, 4, -2}, {5, 10, 1}, {4, 10, 0}, {-5, 10, -1},
		{-4, 10, 0}, {0, 7, 0}, {14, 7, 2}, {1, 3, 0}, {2, 3, 1}, {-2, 3, -1},
	}
	for _, c := range cases {
		if got := RoundDiv(big.NewInt(c.num), big.NewInt(c.den)); got != c.want {
			t.Errorf("RoundDiv(%d, %d) = %d, want %d", c.num, c.den, got, c.want)
		}
	}
}

func TestLineNet(t *testing.T) {
	cases := []struct {
		name string
		l    Line
		want int64
	}{
		{"unit", Line{Quantity: 1000, UnitPriceCents: 1999}, 1999},
		{"fraction half up", Line{Quantity: 1500, UnitPriceCents: 333}, 500}, // 499.5 → 500
		{"fraction down", Line{Quantity: 1333, UnitPriceCents: 100}, 133},    // 133.3
		{"milli", Line{Quantity: 1, UnitPriceCents: 499}, 0},                 // 0.499
		{"milli half", Line{Quantity: 1, UnitPriceCents: 500}, 1},            // 0.5
		{"discount", Line{Quantity: 3000, UnitPriceCents: 1000, DiscountBP: 1000}, 2700},
		{"discount rounding", Line{Quantity: 1000, UnitPriceCents: 1005, DiscountBP: 5000}, 503}, // 502.5
		{"full discount", Line{Quantity: 2000, UnitPriceCents: 999, DiscountBP: FullBP}, 0},
		{"huge", Line{Quantity: MaxQuantity, UnitPriceCents: MaxUnitPrice}, MaxUnitPrice * 1_000_000},
	}
	for _, c := range cases {
		if got := LineNet(c.l); got != c.want {
			t.Errorf("%s: LineNet = %d, want %d", c.name, got, c.want)
		}
	}
}

func TestVAT(t *testing.T) {
	cases := []struct {
		base int64
		rate int
		want int64
	}{
		{1000, 2000, 200}, {1003, 2000, 201}, {1002, 2000, 200}, {1001, 550, 55}, {1010, 550, 56},
		{999, 210, 21}, {10, 550, 1}, {9, 550, 0}, {12345, 1000, 1235}, {-1003, 2000, -201}, {500, 0, 0},
	}
	for _, c := range cases {
		if got := VAT(c.base, c.rate); got != c.want {
			t.Errorf("VAT(%d, %d) = %d, want %d", c.base, c.rate, got, c.want)
		}
	}
}

func TestCompute(t *testing.T) {
	cases := []struct {
		name      string
		lines     []Line
		lineVAT   []int64
		breakdown []RateTotal
		net, vat  int64
	}{
		{
			name:      "empty",
			breakdown: []RateTotal{},
		},
		{
			// Three lines of 0.33 € at 20 %: per line VAT 0.07 each (0.21) but 0.99 × 20 % = 0.20.
			name:      "rate breakdown differs from line sum",
			lines:     []Line{{Quantity: 1000, UnitPriceCents: 33, VATRateBP: 2000}, {Quantity: 1000, UnitPriceCents: 33, VATRateBP: 2000}, {Quantity: 1000, UnitPriceCents: 33, VATRateBP: 2000}},
			lineVAT:   []int64{7, 7, 7},
			breakdown: []RateTotal{{RateBP: 2000, BaseCents: 99, VATCents: 20}},
			net:       99, vat: 20,
		},
		{
			name: "mixed rates ordered by decreasing rate",
			lines: []Line{
				{Quantity: 2500, UnitPriceCents: 1290, VATRateBP: 550},
				{Quantity: 1000, UnitPriceCents: 10000, VATRateBP: 2000, DiscountBP: 1500},
				{Quantity: 3000, UnitPriceCents: 199, VATRateBP: 0},
				{Quantity: 1000, UnitPriceCents: 4590, VATRateBP: 1000},
			},
			lineVAT:   []int64{177, 1700, 0, 459},
			breakdown: []RateTotal{{2000, 8500, 1700}, {1000, 4590, 459}, {550, 3225, 177}, {0, 597, 0}},
			net:       16912, vat: 2336,
		},
	}
	for _, c := range cases {
		t.Run(c.name, func(t *testing.T) {
			tot := Compute(c.lines)
			for i, l := range c.lines {
				if l.VATCents != c.lineVAT[i] {
					t.Errorf("line %d VAT %d, want %d", i, l.VATCents, c.lineVAT[i])
				}
			}
			if !reflect.DeepEqual(tot.Breakdown, c.breakdown) {
				t.Errorf("breakdown %+v, want %+v", tot.Breakdown, c.breakdown)
			}
			if tot.NetCents != c.net || tot.VATCents != c.vat || tot.GrossCents != c.net+c.vat {
				t.Errorf("totals %+v", tot)
			}
		})
	}
}

func TestValidate(t *testing.T) {
	ok := Line{Description: " Découpe ", Quantity: 1000, UnitPriceCents: 100, VATRateBP: 2000}
	lines := []Line{ok}
	if f := Validate(lines, true); len(f) != 0 || lines[0].Description != "Découpe" {
		t.Fatalf("valid line: %v", f)
	}
	if f := Validate(nil, true); f["lines"] != "count" {
		t.Fatalf("required: %v", f)
	}
	if f := Validate(nil, false); len(f) != 0 {
		t.Fatalf("optional: %v", f)
	}
	bad := []Line{{Description: "", Quantity: 0, Unit: "abcdefghijklmnopq", UnitPriceCents: -1, VATRateBP: 1900, DiscountBP: 10001}}
	f := Validate(bad, true)
	for _, k := range []string{"description", "quantity", "unit", "unit_price_cents", "vat_rate_bp", "discount_bp"} {
		if f["lines[0]."+k] == "" {
			t.Errorf("missing error on %s: %v", k, f)
		}
	}
	if Validate(make([]Line, MaxLines+1), false)["lines"] != "count" {
		t.Error("max lines")
	}
	if !HasZeroRate([]Line{ok, {VATRateBP: 0}}) || HasZeroRate([]Line{ok}) {
		t.Error("HasZeroRate")
	}
}

func TestFormat(t *testing.T) {
	cases := map[string]string{
		Decimal(123456):  "1234.56",
		Decimal(-5):      "-0.05",
		Comma(100):       "1,00",
		Comma(0):         "0,00",
		EUR(123456789):   "1 234 567,89 €",
		EUR(-1050):       "-10,50 €",
		Rate(550):        "5,5 %",
		Rate(2000):       "20 %",
		Rate(210):        "2,1 %",
		Rate(1):          "0,01 %",
		RateDecimal(550): "5.50",
		Quantity(2500):   "2.5",
		Quantity(1000):   "1",
		Quantity(1):      "0.001",
		Quantity(-1250):  "-1.25",
	}
	for got, want := range cases {
		if got != want {
			t.Errorf("got %q, want %q", got, want)
		}
	}
}

func TestAdjustmentLines(t *testing.T) {
	item := Line{Description: "Polo", Quantity: 2000, UnitPriceCents: 1500, VATRateBP: 2000}
	adj := Line{Kind: KindAdjustment, Description: "Remise", Quantity: -1000, UnitPriceCents: 500, VATRateBP: 2000}
	lines := []Line{item, adj}
	if f := Validate(lines, true); len(f) != 0 {
		t.Fatalf("valid adjustment: %v", f)
	}
	if tot := Compute(lines); tot.NetCents != 2500 || tot.VATCents != 500 || lines[1].NetCents != -500 {
		t.Fatalf("totals %+v %+v", tot, lines[1])
	}
	for _, bad := range []Line{
		{Kind: KindAdjustment, Description: "x", Quantity: 1000, UnitPriceCents: 1, VATRateBP: 2000},
		{Kind: KindAdjustment, Description: "x", Quantity: -1000, UnitPriceCents: 1, VATRateBP: 2000, DiscountBP: 10},
		{Kind: KindAdjustment, Description: "x", Quantity: -MaxQuantity - 1, UnitPriceCents: 1, VATRateBP: 2000},
	} {
		if Validate([]Line{item, bad}, true)["lines[1].quantity"] != "range" {
			t.Errorf("accepted %+v", bad)
		}
	}
	if Validate([]Line{{Kind: "gift", Description: "x", Quantity: 1000, VATRateBP: 2000}}, true)["lines[0].kind"] != "oneof" {
		t.Error("unknown kind")
	}
	big := Line{Kind: KindAdjustment, Description: "Remise", Quantity: -1000, UnitPriceCents: 4000, VATRateBP: 2000}
	if Validate([]Line{item, big}, true)["lines"] != "negative_total" {
		t.Error("negative base accepted")
	}
	if got := NegativeRates([]Line{item, big, {Quantity: 1000, UnitPriceCents: 10, VATRateBP: 550}}); len(got) != 1 || got[0] != 2000 {
		t.Errorf("NegativeRates %v", got)
	}
}

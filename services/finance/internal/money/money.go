// Package money computes document lines and totals: integer cents (EUR), quantities in
// milli-units, VAT rates and discounts in basis points.
//
// Rounding rules (EN 16931, French practice): each line net amount is rounded to the cent
// (half away from zero); the VAT of each rate is computed once on the sum of the line nets of
// that rate and rounded to the cent; the document VAT is the sum of the per-rate VAT. The VAT
// shown per line is informative and may differ from the breakdown by a few cents.
package money

import (
	"math/big"
	"slices"
	"strconv"
	"strings"
)

// Limits.
const (
	MaxLines       = 500
	MaxQuantity    = 1_000_000_000  // milli-units (one million units)
	MaxUnitPrice   = 10_000_000_000 // cents (100 million euros)
	MaxDescription = 1000
	MaxUnit        = 16
	FullBP         = 10_000 // 100 % in basis points
	milli          = 1000
)

// Rates lists the accepted VAT rates (basis points): 20 %, 10 %, 5.5 %, 2.1 %, 0 %.
var Rates = []int{2000, 1000, 550, 210, 0}

// ValidRate reports whether bp is an accepted VAT rate.
func ValidRate(bp int) bool { return slices.Contains(Rates, bp) }

// KindAdjustment marks a line deducting an amount (discount, deposit already invoiced): its
// quantity is negative and its unit price positive, so its net amount is negative.
const KindAdjustment = "adjustment"

// Line is a document line. NetCents and VATCents are computed. Lines form a tree through ParentID
// (options and bundle components, see tree.go); the amounts do not depend on it.
type Line struct {
	ID       string `bson:"id,omitempty" json:"id,omitempty"`
	ParentID string `bson:"parent_id,omitempty" json:"parent_id,omitempty"`
	// ProductID and OrderLineID are the sales article and order line the line comes from.
	ProductID      string `bson:"product_id,omitempty" json:"product_id,omitempty"`
	OrderLineID    string `bson:"order_line_id,omitempty" json:"order_line_id,omitempty"`
	Kind           string `bson:"kind,omitempty" json:"kind,omitempty"`
	Description    string `bson:"description" json:"description"`
	Quantity       int64  `bson:"quantity" json:"quantity"`
	Unit           string `bson:"unit,omitempty" json:"unit,omitempty"`
	UnitPriceCents int64  `bson:"unit_price_cents" json:"unit_price_cents"`
	VATRateBP      int    `bson:"vat_rate_bp" json:"vat_rate_bp"`
	DiscountBP     int    `bson:"discount_bp" json:"discount_bp"`
	NetCents       int64  `bson:"net_cents" json:"net_cents"`
	VATCents       int64  `bson:"vat_cents" json:"vat_cents"`
	// Personalization is what was filled for this line.
	Personalization []Personalization `bson:"personalization,omitempty" json:"personalization,omitempty"`
}

// RateTotal is the VAT breakdown of one rate.
type RateTotal struct {
	RateBP    int   `bson:"rate_bp" json:"rate_bp"`
	BaseCents int64 `bson:"base_cents" json:"base_cents"`
	VATCents  int64 `bson:"vat_cents" json:"vat_cents"`
}

// Totals are the document totals.
type Totals struct {
	NetCents   int64       `bson:"net_cents" json:"net_cents"`
	VATCents   int64       `bson:"vat_cents" json:"vat_cents"`
	GrossCents int64       `bson:"gross_cents" json:"gross_cents"`
	Breakdown  []RateTotal `bson:"breakdown" json:"breakdown"`
}

// RoundDiv returns num/den rounded half away from zero (den > 0).
func RoundDiv(num, den *big.Int) int64 {
	q, r := new(big.Int), new(big.Int)
	q.QuoRem(num, den, r)
	twice := new(big.Int).Abs(r)
	twice.Lsh(twice, 1)
	if twice.Cmp(den) >= 0 {
		if num.Sign() < 0 {
			q.Sub(q, big.NewInt(1))
		} else {
			q.Add(q, big.NewInt(1))
		}
	}
	return q.Int64()
}

// LineNet returns quantity × unit price × (1 − discount), rounded to the cent.
func LineNet(l Line) int64 {
	num := big.NewInt(l.Quantity)
	num.Mul(num, big.NewInt(l.UnitPriceCents))
	num.Mul(num, big.NewInt(int64(FullBP-l.DiscountBP)))
	return RoundDiv(num, big.NewInt(milli*FullBP))
}

// VAT returns base × rate, rounded to the cent.
func VAT(base int64, rateBP int) int64 {
	num := new(big.Int).Mul(big.NewInt(base), big.NewInt(int64(rateBP)))
	return RoundDiv(num, big.NewInt(FullBP))
}

// Compute fills the computed amounts of lines (in place) and returns the totals.
// The breakdown is ordered by decreasing rate.
func Compute(lines []Line) Totals {
	bases := map[int]int64{}
	var t Totals
	for i := range lines {
		l := &lines[i]
		l.NetCents = LineNet(*l)
		l.VATCents = VAT(l.NetCents, l.VATRateBP)
		bases[l.VATRateBP] += l.NetCents
		t.NetCents += l.NetCents
	}
	t.Breakdown = []RateTotal{}
	for _, r := range Rates {
		base, ok := bases[r]
		if !ok {
			continue
		}
		rt := RateTotal{RateBP: r, BaseCents: base, VATCents: VAT(base, r)}
		t.Breakdown = append(t.Breakdown, rt)
		t.VATCents += rt.VATCents
	}
	t.GrossCents = t.NetCents + t.VATCents
	return t
}

// Validate checks lines and returns the field errors (keys like "lines[2].quantity").
func Validate(lines []Line, required bool) map[string]string {
	f := map[string]string{}
	if len(lines) > MaxLines || (required && len(lines) == 0) {
		f["lines"] = "count"
	}
	for i := range lines {
		l := &lines[i]
		key := "lines[" + strconv.Itoa(i) + "]."
		l.Description = strings.TrimSpace(l.Description)
		l.Unit = strings.TrimSpace(l.Unit)
		if l.Description == "" || len([]rune(l.Description)) > MaxDescription {
			f[key+"description"] = "required"
		}
		switch {
		case l.Kind != "" && l.Kind != KindAdjustment:
			f[key+"kind"] = "oneof"
		case l.Kind == KindAdjustment && (l.Quantity >= 0 || l.Quantity < -MaxQuantity || l.DiscountBP != 0):
			f[key+"quantity"] = "range"
		case l.Kind == "" && (l.Quantity <= 0 || l.Quantity > MaxQuantity):
			f[key+"quantity"] = "range"
		}
		if len([]rune(l.Unit)) > MaxUnit {
			f[key+"unit"] = "max"
		}
		if l.UnitPriceCents < 0 || l.UnitPriceCents > MaxUnitPrice {
			f[key+"unit_price_cents"] = "range"
		}
		if !ValidRate(l.VATRateBP) {
			f[key+"vat_rate_bp"] = "oneof"
		}
		if l.DiscountBP < 0 || l.DiscountBP > FullBP {
			f[key+"discount_bp"] = "range"
		}
	}
	validateTree(lines, f)
	if len(f) == 0 && len(NegativeRates(lines)) > 0 {
		f["lines"] = "negative_total"
	}
	return f
}

// NegativeRates returns the VAT rates whose net base is negative (adjustments above the lines).
func NegativeRates(lines []Line) []int {
	bases := map[int]int64{}
	for _, l := range lines {
		bases[l.VATRateBP] += LineNet(l)
	}
	var out []int
	for _, r := range Rates {
		if bases[r] < 0 {
			out = append(out, r)
		}
	}
	return out
}

// HasZeroRate reports whether a line uses the 0 % rate (an exemption reason is then required).
func HasZeroRate(lines []Line) bool {
	return slices.ContainsFunc(lines, func(l Line) bool { return l.VATRateBP == 0 })
}

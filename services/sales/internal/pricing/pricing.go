// Package pricing computes order amounts: line nets, promotion discounts allocated per line and
// totals with a per-rate VAT breakdown, rounded exactly like finance so the generated documents
// show the same totals. Amounts are in cents, quantities in units, rates in basis points.
package pricing

import (
	"math/big"
	"slices"
)

// FullBP is 100 % in basis points.
const FullBP = 10_000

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
func LineNet(quantity, unitPriceCents int64, discountBP int) int64 {
	num := big.NewInt(quantity)
	num.Mul(num, big.NewInt(unitPriceCents))
	num.Mul(num, big.NewInt(int64(FullBP-discountBP)))
	return RoundDiv(num, big.NewInt(FullBP))
}

// Percent returns amount × bp, rounded to the cent.
func Percent(amount int64, bp int64) int64 {
	return RoundDiv(new(big.Int).Mul(big.NewInt(amount), big.NewInt(bp)), big.NewInt(FullBP))
}

// Prorate returns amount × part / whole, rounded to the cent (0 when whole is 0).
func Prorate(amount, part, whole int64) int64 {
	if whole == 0 {
		return 0
	}
	return RoundDiv(new(big.Int).Mul(big.NewInt(amount), big.NewInt(part)), big.NewInt(whole))
}

// Allocate splits amount over weights proportionally with the largest remainder method: the
// shares sum to amount and none exceeds its weight (amount must not exceed the weights sum).
func Allocate(amount int64, weights []int64) []int64 {
	out := make([]int64, len(weights))
	var total int64
	for _, w := range weights {
		total += w
	}
	if total <= 0 || amount <= 0 {
		return out
	}
	amount = min(amount, total)
	type rest struct {
		i int
		r *big.Int
	}
	rests := make([]rest, 0, len(weights))
	var given int64
	for i, w := range weights {
		num := new(big.Int).Mul(big.NewInt(amount), big.NewInt(w))
		q, r := new(big.Int).QuoRem(num, big.NewInt(total), new(big.Int))
		out[i] = q.Int64()
		given += out[i]
		rests = append(rests, rest{i, r})
	}
	slices.SortStableFunc(rests, func(a, b rest) int { return b.r.Cmp(a.r) })
	for k := 0; given < amount; k++ {
		i := rests[k%len(rests)].i
		if out[i] < weights[i] {
			out[i]++
			given++
		}
	}
	return out
}

// RateTotal is the VAT of one rate, computed once on the sum of the bases of that rate.
type RateTotal struct {
	RateBP    int   `bson:"rate_bp" json:"rate_bp"`
	BaseCents int64 `bson:"base_cents" json:"base_cents"`
	VATCents  int64 `bson:"vat_cents" json:"vat_cents"`
}

// Totals are the amounts of an order: goods before promotions, promotion discounts, then the
// taxable net, VAT and gross amounts.
type Totals struct {
	GoodsCents    int64       `bson:"goods_cents" json:"goods_cents"`
	DiscountCents int64       `bson:"discount_cents" json:"discount_cents"`
	NetCents      int64       `bson:"net_cents" json:"net_cents"`
	VATCents      int64       `bson:"vat_cents" json:"vat_cents"`
	GrossCents    int64       `bson:"gross_cents" json:"gross_cents"`
	Breakdown     []RateTotal `bson:"breakdown" json:"breakdown"`
}

// Rates lists the VAT rates, highest first (same as finance).
var Rates = []int{2000, 1000, 550, 210, 0}

// VAT returns base × rate, rounded to the cent.
func VAT(base int64, rateBP int) int64 { return Percent(base, int64(rateBP)) }

// Base is the net amount of one order line.
type Base struct {
	LineID     string
	NetCents   int64
	VATRateBP  int
	ProductID  string
	CategoryID string
}

// Compute returns the totals of bases minus the per-line discounts.
func Compute(bases []Base, discounts map[string]int64) Totals {
	perRate := map[int]int64{}
	seen := map[int]bool{}
	var t Totals
	for _, b := range bases {
		d := discounts[b.LineID]
		t.GoodsCents += b.NetCents
		t.DiscountCents += d
		perRate[b.VATRateBP] += b.NetCents - d
		seen[b.VATRateBP] = true
	}
	t.Breakdown = []RateTotal{}
	for _, r := range Rates {
		if !seen[r] {
			continue
		}
		rt := RateTotal{RateBP: r, BaseCents: perRate[r], VATCents: VAT(perRate[r], r)}
		t.Breakdown = append(t.Breakdown, rt)
		t.NetCents += rt.BaseCents
		t.VATCents += rt.VATCents
	}
	t.GrossCents = t.NetCents + t.VATCents
	return t
}

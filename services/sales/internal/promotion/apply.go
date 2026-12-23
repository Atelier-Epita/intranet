package promotion

import (
	"regexp"
	"slices"
	"strconv"

	"github.com/Atelier-Epita/intranet/services/sales/internal/pricing"
)

var codeRe = regexp.MustCompile(`^[A-Z0-9][A-Z0-9_-]{1,39}$`)

// Allocation is the share of a promotion discount on one order line.
type Allocation struct {
	LineID string `bson:"line_id" json:"line_id"`
	Cents  int64  `bson:"cents" json:"cents"`
}

// Applied is the snapshot of a promotion applied to an order, with its computed discount. The
// snapshot keeps the order stable when the promotion is later edited or deleted.
type Applied struct {
	PromotionID   string       `bson:"promotion_id" json:"promotion_id"`
	Name          string       `bson:"name" json:"name"`
	Code          string       `bson:"code,omitempty" json:"code,omitempty"`
	Kind          string       `bson:"kind" json:"kind"`
	Value         int64        `bson:"value" json:"value"`
	Scope         string       `bson:"scope" json:"scope"`
	Stacking      string       `bson:"stacking" json:"stacking"`
	MinOrderCents int64        `bson:"min_order_cents" json:"min_order_cents"`
	ProductIDs    []string     `bson:"product_ids,omitempty" json:"product_ids,omitempty"`
	CategoryIDs   []string     `bson:"category_ids,omitempty" json:"category_ids,omitempty"`
	LineIDs       []string     `bson:"line_ids,omitempty" json:"line_ids,omitempty"`
	Cents         int64        `bson:"cents" json:"cents"`
	Allocations   []Allocation `bson:"allocations" json:"allocations"`
}

// Snapshot returns the applied form of p on the chosen lines (line scope only).
func Snapshot(p Promotion, lineIDs []string) Applied {
	a := Applied{PromotionID: p.ID, Name: p.Name, Code: p.Code, Kind: p.Kind, Value: p.Value, Scope: p.Scope,
		Stacking: p.Stacking, MinOrderCents: p.MinOrderCents, ProductIDs: p.ProductIDs, CategoryIDs: p.CategoryIDs}
	if p.Scope == ScopeLine {
		a.LineIDs = lineIDs
	}
	return a
}

func (a Applied) covers(b pricing.Base) bool {
	switch a.Scope {
	case ScopeOrder:
		return true
	case ScopeLine:
		return slices.Contains(a.LineIDs, b.LineID)
	case ScopeProduct:
		return b.ProductID != "" && slices.Contains(a.ProductIDs, b.ProductID)
	case ScopeCategory:
		return slices.ContainsFunc(b.CategoryIDs, func(id string) bool { return slices.Contains(a.CategoryIDs, id) })
	}
	return false
}

// Check validates the combination of applied promotions on an order whose goods amount (before
// promotions) is goodsCents; errors go to f under "promotions[i]".
func Check(applied []Applied, goodsCents int64, f map[string]string) {
	seen := map[string]bool{}
	for i, a := range applied {
		key := "promotions[" + strconv.Itoa(i) + "]"
		switch {
		case seen[a.PromotionID]:
			f[key] = "duplicate"
		case a.Stacking == Exclusive && len(applied) > 1:
			f[key] = "exclusive"
		case goodsCents < a.MinOrderCents:
			f[key] = "min_order"
		case a.Scope == ScopeLine && len(a.LineIDs) == 0:
			f[key+".line_ids"] = "required"
		}
		seen[a.PromotionID] = true
	}
}

// Apply computes, in order, the discount of each promotion on what the previous ones left of
// each covered line, fills their amounts and allocations, and returns the discount per line.
// A percentage is rounded per line; a fixed amount is capped at the covered remainder and split
// in proportion to it.
func Apply(bases []pricing.Base, applied []Applied) map[string]int64 {
	discounts := map[string]int64{}
	for i := range applied {
		a := &applied[i]
		var covered []pricing.Base
		var weights []int64
		for _, b := range bases {
			if left := b.NetCents - discounts[b.LineID]; left > 0 && a.covers(b) {
				covered = append(covered, b)
				weights = append(weights, left)
			}
		}
		shares := make([]int64, len(covered))
		if a.Kind == KindPercent {
			for k, w := range weights {
				shares[k] = min(w, pricing.Percent(w, a.Value))
			}
		} else {
			shares = pricing.Allocate(a.Value, weights)
		}
		a.Cents, a.Allocations = 0, []Allocation{}
		for k, b := range covered {
			if shares[k] == 0 {
				continue
			}
			discounts[b.LineID] += shares[k]
			a.Cents += shares[k]
			a.Allocations = append(a.Allocations, Allocation{LineID: b.LineID, Cents: shares[k]})
		}
	}
	return discounts
}

// Allocated returns the discount of a on a line.
func (a Applied) Allocated(lineID string) int64 {
	i := slices.IndexFunc(a.Allocations, func(al Allocation) bool { return al.LineID == lineID })
	if i < 0 {
		return 0
	}
	return a.Allocations[i].Cents
}

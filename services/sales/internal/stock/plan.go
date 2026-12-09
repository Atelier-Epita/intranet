package stock

import (
	"slices"

	"github.com/Atelier-Epita/intranet/services/sales/internal/order"
)

// Ops of a step.
const (
	OpReserve = "reserve"
	OpRelease = "release"
	OpConsume = "consume"
)

// Step is one call to inventory to bring a line in line with its order.
type Step struct {
	Op string
	// Rec is the existing record (zero when the line has none yet); Want is set for a reserve.
	Rec  Reservation
	Want Want
}

// Active reports whether an order holds stock: from confirmation until delivery.
func Active(status string) bool {
	return status == order.StatusConfirmed || status == order.StatusInProduction || status == order.StatusReady
}

// Plan lists the steps that reconcile the records with the order:
//   - a confirmed, in production or ready order reserves what its resold lines need, moves a
//     reservation whose item changed and releases the lines that are gone;
//   - a delivered or closed order consumes what is held;
//   - a draft, cancelled or deleted order releases everything.
func Plan(o order.Order, recs []Reservation) []Step {
	var steps []Step
	byLine := map[string]Reservation{}
	for _, r := range recs {
		byLine[r.LineID] = r
	}
	switch {
	case o.DeletedAt != nil || o.Status == order.StatusDraft || o.Status == order.StatusCancelled:
		for _, r := range recs {
			if r.Open() {
				steps = append(steps, Step{Op: OpRelease, Rec: r})
			}
		}
	case o.Status == order.StatusDelivered || o.Status == order.StatusClosed:
		for _, r := range recs {
			if r.Open() {
				steps = append(steps, Step{Op: OpConsume, Rec: r})
			}
		}
	default:
		// Releases come first so that the stock they free can be held by the reservations that follow.
		var releases, reserves []Step
		wanted := map[string]bool{}
		for _, w := range Wanted(o) {
			wanted[w.LineID] = true
			r, ok := byLine[w.LineID]
			if ok && r.Open() && r.ItemID != w.ItemID {
				releases = append(releases, Step{Op: OpRelease, Rec: r})
			}
			if ok && r.Status == Consumed {
				continue
			}
			reserves = append(reserves, Step{Op: OpReserve, Rec: r, Want: w})
		}
		for _, r := range recs {
			if !wanted[r.LineID] && r.Open() {
				releases = append(releases, Step{Op: OpRelease, Rec: r})
			}
		}
		steps = slices.Concat(releases, reserves)
	}
	return slices.DeleteFunc(steps, func(s Step) bool { return s.Op == OpReserve && s.Want.Quantity <= 0 })
}

package item

import (
	"context"
	"errors"
	"math"
	"slices"

	"github.com/Atelier-Epita/intranet/pkg/eventstore"
	"github.com/Atelier-Epita/intranet/pkg/problem"
	"github.com/Atelier-Epita/intranet/services/inventory/internal/valid"
)

// Movement types.
const (
	MoveIn     = "in"
	MoveOut    = "out"
	MoveAdjust = "adjust"
)

// Movement is a stock movement request. Quantity is positive for in/out and a signed
// correction for adjust (the only type allowed to bring the stock below zero).
type Movement struct {
	Type      string  `json:"type"`
	Quantity  float64 `json:"quantity"`
	Reason    string  `json:"reason"`
	ProjectID string  `json:"project_id"`
	Reference string  `json:"reference"`
	// Version, when set, must match the item version; otherwise concurrent writes are retried.
	Version *int64 `json:"version"`
}

// Validate checks a movement.
func (m Movement) Validate() error {
	f := valid.Fields{}
	f.Check(slices.Contains([]string{MoveIn, MoveOut, MoveAdjust}, m.Type), "type", "oneof")
	f.Check(finite(m.Quantity), "quantity", "number")
	f.Check(m.Quantity > 0 || m.Type == MoveAdjust && m.Quantity != 0, "quantity", "min")
	f.Check(valid.Max(m.Reason, 500), "reason", "max")
	f.Check(ValidProject(m.ProjectID), "project_id", "format")
	f.Check(valid.Max(m.Reference, 128), "reference", "max")
	return f.Err()
}

var (
	errNotConsumable = problem.Conflict("not_consumable", "only consumables have a stock")
	errInsufficient  = problem.Conflict("insufficient_stock", "stock would become negative")
	errReserved      = problem.Conflict("stock_reserved", "the remaining stock is reserved for other uses")
)

func round(v float64) float64 { return math.Round(v*1e6) / 1e6 }

// Moved is a recorded stock movement and the item after it.
type Moved struct {
	Item     Item           `json:"item"`
	Movement StockMovedData `json:"movement"`
}

// MoveStock applies a movement to a consumable and emits inventory.stock.low when the
// quantity crosses the threshold downwards and alerts are enabled on the site.
func (s *Service) MoveStock(ctx context.Context, id string, m Movement) (Moved, error) {
	if err := m.Validate(); err != nil {
		return Moved{}, err
	}
	return retry(func() (Moved, error) {
		it, err := s.loadLive(ctx, id)
		if err != nil {
			return Moved{}, err
		}
		if m.Version != nil && *m.Version != it.Version {
			return Moved{}, errVersion
		}
		out, err := s.move(ctx, it, m, "")
		if m.Version != nil && errors.Is(err, errConcurrent) {
			return out, errVersion
		}
		return out, err
	})
}

// move applies m to the loaded consumable. A non-empty key also ends that reservation in the same
// write (its consumption); an out movement may not take what other reservations hold.
func (s *Service) move(ctx context.Context, it Item, m Movement, key string) (Moved, error) {
	if !it.IsConsumable() {
		return Moved{}, errNotConsumable
	}
	delta := m.Quantity
	if m.Type == MoveOut {
		delta = -delta
	}
	balance := round(*it.Quantity + delta)
	if balance < 0 && m.Type != MoveAdjust {
		return Moved{}, errInsufficient
	}
	rest := it.without(key)
	if m.Type == MoveOut && balance < total(rest) {
		return Moved{}, errReserved
	}
	data := StockMovedData{ItemID: it.ID, SiteID: it.SiteID, Type: m.Type, Quantity: m.Quantity, Delta: delta,
		Balance: balance, Unit: it.Unit, UnitCost: it.UnitCost, ProjectID: m.ProjectID, Reference: m.Reference, Reason: m.Reason}
	changes := []eventstore.Change{{Type: EventStockMoved, Data: data}}
	wasLow := it.LowStock
	it.setReservations(rest)
	it.setQuantity(balance)
	if it.LowStock && !wasLow {
		settings, err := s.Sites.Get(ctx, it.SiteID)
		if err != nil {
			return Moved{}, err
		}
		if settings.LowStockAlerts {
			changes = append(changes, eventstore.Change{Type: EventStockLow, Data: StockLowData{ItemID: it.ID,
				SiteID: it.SiteID, Quantity: balance, Threshold: *it.LowStockThreshold, Unit: it.Unit}})
		}
	}
	if m.Type == MoveOut {
		now := s.Clock.Now()
		it.LastUsedAt = &now
	}
	err := s.save(ctx, &it, "inventory.stock."+m.Type, changes...)
	return Moved{Item: it, Movement: data}, err
}

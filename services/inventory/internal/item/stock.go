package item

import (
	"context"
	"errors"
	"math"
	"slices"

	"github.com/Atelier-Epita/intranet/pkg/eventstore"
	"github.com/Atelier-Epita/intranet/pkg/problem"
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
	f := fieldErrors{}
	f.check(slices.Contains([]string{MoveIn, MoveOut, MoveAdjust}, m.Type), "type", "oneof")
	q := m.Quantity
	f.check(!math.IsNaN(q) && !math.IsInf(q, 0) && math.Abs(q) < 1e12, "quantity", "number")
	f.check(q > 0 || (m.Type == MoveAdjust && q != 0), "quantity", "min")
	f.check(maxLen(m.Reason, 500), "reason", "max")
	f.check(ValidProject(m.ProjectID), "project_id", "format")
	f.check(maxLen(m.Reference, 128), "reference", "max")
	return f.err()
}

var (
	errInsufficient = problem.Conflict("insufficient_stock", "stock would become negative")
	errReserved     = problem.Conflict("stock_reserved", "the remaining stock is reserved for other uses")
)

func round(v float64) float64 { return math.Round(v*1e6) / 1e6 }

// MoveStock applies a movement to a consumable and emits inventory.stock.low when the
// quantity crosses the threshold downwards and alerts are enabled on the site.
func (s *Service) MoveStock(ctx context.Context, id string, m Movement) (Item, StockMovedData, error) {
	if err := m.Validate(); err != nil {
		return Item{}, StockMovedData{}, err
	}
	var it Item
	var data StockMovedData
	err := retry(func() error {
		var err error
		it, data, err = s.moveStock(ctx, id, m)
		if m.Version != nil && errors.Is(err, errConcurrent) {
			return errVersion
		}
		return err
	})
	return it, data, err
}

func (s *Service) moveStock(ctx context.Context, id string, m Movement) (Item, StockMovedData, error) {
	it, err := s.loadLive(ctx, id)
	if err != nil {
		return it, StockMovedData{}, err
	}
	if m.Version != nil && *m.Version != it.Version {
		return it, StockMovedData{}, errVersion
	}
	return s.move(ctx, it, m, "")
}

// move applies m to the loaded consumable. A non-empty key also ends that reservation in the same
// write (its consumption); an out movement may not take what other reservations hold.
func (s *Service) move(ctx context.Context, it Item, m Movement, key string) (Item, StockMovedData, error) {
	if !it.IsConsumable() {
		return it, StockMovedData{}, problem.Conflict("not_consumable", "only consumables have a stock")
	}
	delta := m.Quantity
	if m.Type == MoveOut {
		delta = -delta
	}
	balance := round(*it.Quantity + delta)
	if balance < 0 && m.Type != MoveAdjust {
		return it, StockMovedData{}, errInsufficient
	}
	expected := it.Version
	rest := it.without(key)
	if m.Type == MoveOut && balance < total(rest) {
		return it, StockMovedData{}, errReserved
	}
	data := StockMovedData{ItemID: it.ID, SiteID: it.SiteID, Type: m.Type, Quantity: m.Quantity, Delta: delta,
		Balance: balance, Unit: it.Unit, UnitCost: it.UnitCost, ProjectID: m.ProjectID, Reference: m.Reference, Reason: m.Reason}
	changes := []eventstore.Change{{Type: EventStockMoved, Data: data}}
	low := it.LowStockThreshold != nil && balance <= *it.LowStockThreshold
	if low && !it.LowStock {
		enabled, err := s.Alerts.LowStockAlerts(ctx, it.SiteID)
		if err != nil {
			return it, data, err
		}
		if enabled {
			changes = append(changes, eventstore.Change{Type: EventStockLow, Data: StockLowData{ItemID: it.ID,
				SiteID: it.SiteID, Quantity: balance, Threshold: *it.LowStockThreshold, Unit: it.Unit}})
		}
	}
	it.setReservations(rest)
	it.Quantity, it.LowStock = &balance, low
	if m.Type == MoveOut {
		now := s.now()
		it.LastUsedAt = &now
	}
	err := s.save(ctx, &it, expected, "inventory.stock."+m.Type, changes...)
	return it, data, err
}

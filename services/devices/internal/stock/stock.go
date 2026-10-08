// Package stock posts consumable stock out movements to inventory exactly once per reference.
//
// A line is stored as pending before it is posted. Transient failures leave it pending: the
// maintenance job retries it with the service principal after checking that no movement with the
// same reference exists (inventory movements are not idempotent by themselves).
package stock

import (
	"context"
	"errors"
	"math"

	"github.com/Atelier-Epita/intranet/services/devices/internal/clients"
	"github.com/Atelier-Epita/intranet/services/devices/internal/model"
)

// Error codes stored on failed lines.
const (
	ErrCodeForbidden = "forbidden"
	ErrCodeRejected  = "rejected"
	ErrCodeNotFound  = "not_found"
)

// Inventory is the inventory API used to post movements.
type Inventory interface {
	Item(ctx context.Context, id string) (clients.Item, error)
	Move(ctx context.Context, itemID string, m clients.Movement, asService bool) error
	HasMovement(ctx context.Context, itemID, reference string) (bool, error)
}

// Poster posts stock lines.
type Poster struct {
	Inventory Inventory
}

// Consumable returns the item when it is a consumable, or a failure code.
func (p *Poster) Consumable(ctx context.Context, id string) (clients.Item, string, error) {
	it, err := p.Inventory.Item(ctx, id)
	switch {
	case errors.Is(err, clients.ErrNotFound), errors.Is(err, clients.ErrForbidden):
		return it, ErrCodeNotFound, nil
	case err != nil:
		return it, "", err
	case it.Kind != "consumable":
		return it, ErrCodeRejected, nil
	}
	return it, "", nil
}

// Post sends the movement of a pending line and returns the line with its new status. When check
// is true (a retry), an existing movement with the same reference completes the line instead.
// asService posts with the service principal instead of the caller.
func (p *Poster) Post(ctx context.Context, l model.StockLine, projectID, reason string, check, asService bool) model.StockLine {
	if check {
		found, err := p.Inventory.HasMovement(ctx, l.ItemID, l.Reference)
		if err != nil {
			return pending(l, err)
		}
		if found {
			l.Status, l.Error = model.StockDone, ""
			return l
		}
	}
	err := p.Inventory.Move(ctx, l.ItemID, clients.Movement{Type: "out", Quantity: Round(l.Quantity), Reason: reason,
		ProjectID: projectID, Reference: l.Reference}, asService)
	if err == nil {
		l.Status, l.Error = model.StockDone, ""
		return l
	}
	return pending(l, err)
}

// pending maps an error to a failed line, or keeps it pending for transient errors.
func pending(l model.StockLine, err error) model.StockLine {
	switch {
	case errors.Is(err, clients.ErrForbidden):
		l.Status, l.Error = model.StockFailed, ErrCodeForbidden
	case errors.Is(err, clients.ErrRejected):
		l.Status, l.Error = model.StockFailed, ErrCodeRejected
	case errors.Is(err, clients.ErrNotFound):
		l.Status, l.Error = model.StockFailed, ErrCodeNotFound
	default:
		l.Status, l.Error = model.StockPending, ""
	}
	return l
}

// Round keeps 6 decimals (inventory precision).
func Round(v float64) float64 { return math.Round(v*1e6) / 1e6 }

// DefaultGramsPerMeter is the weight of 1.75 mm PLA filament.
const DefaultGramsPerMeter = 2.98

// Filament converts a filament length in mm to the unit of a consumable; ok is false for units
// that cannot be derived from a length.
func Filament(mm float64, unit string, gramsPerMeter float64) (float64, bool) {
	if gramsPerMeter <= 0 {
		gramsPerMeter = DefaultGramsPerMeter
	}
	m := mm / 1000
	switch unit {
	case "m":
		return Round(m), true
	case "g":
		return Round(m * gramsPerMeter), true
	case "kg":
		return Round(m * gramsPerMeter / 1000), true
	}
	return 0, false
}

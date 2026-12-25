// Package stock posts consumable stock out movements to inventory exactly once per reference.
//
// A line is stored as pending before it is posted, only when the caller may adjust the stock (see Allowed).
// Transient failures leave it pending: the maintenance job retries it with the service principal, which may adjust
// any stock, after checking that no movement with the same reference exists (inventory movements are not
// idempotent by themselves). Exclusive keeps concurrent calls from posting the same line.
package stock

import (
	"context"
	"errors"
	"math"
	"time"

	"go.mongodb.org/mongo-driver/v2/mongo"

	"github.com/Atelier-Epita/intranet/pkg/arn"
	"github.com/Atelier-Epita/intranet/pkg/authzclient"
	"github.com/Atelier-Epita/intranet/pkg/lease"
	"github.com/Atelier-Epita/intranet/pkg/svcclient"
	"github.com/Atelier-Epita/intranet/services/devices/internal/clients"
	"github.com/Atelier-Epita/intranet/services/devices/internal/model"
)

// Error codes stored on failed lines.
const (
	ErrCodeForbidden = "forbidden"
	ErrCodeRejected  = "rejected"
	ErrCodeNotFound  = "not_found"
)

// PermAdjust is the permission inventory requires for a movement.
const PermAdjust = "inventory.stock.adjust"

// Authorizer asks authz for decisions.
type Authorizer interface {
	Check(ctx context.Context, permission string, target arn.ARN, parents ...arn.ARN) error
}

// Inventory is the inventory API used to post movements.
type Inventory interface {
	Item(ctx context.Context, id string) (clients.Item, error)
	Move(ctx context.Context, itemID string, m clients.Movement) error
	HasMovement(ctx context.Context, itemID, reference string) (bool, error)
}

// Poster posts stock lines.
type Poster struct {
	Inventory Inventory
	Authz     Authorizer
	// DB holds the locks of Exclusive.
	DB *mongo.Database
}

// postTimeout bounds the calls to inventory made under a lock, which expires later if its holder dies.
const postTimeout = 2 * time.Minute

// Exclusive calls fn while no other request or replica posts the lines of the job or print id;
// otherwise it does nothing. fn must read the lines again and use its context to post them only.
func (p *Poster) Exclusive(ctx context.Context, id string, fn func(ctx context.Context) error) error {
	l := lease.New(p.DB, "devices-stock-"+id, 2*postTimeout)
	if ok, err := l.Acquire(ctx); err != nil || !ok {
		return err
	}
	defer func() { _ = l.Release(context.WithoutCancel(ctx)) }()
	ctx, cancel := context.WithTimeout(ctx, postTimeout)
	defer cancel()
	return fn(ctx)
}

// Consumable returns the item when it is a consumable of site, or a failure code.
func (p *Poster) Consumable(ctx context.Context, id, site string) (clients.Item, string, error) {
	it, err := p.Inventory.Item(ctx, id)
	switch {
	case errors.Is(err, svcclient.ErrNotFound), errors.Is(err, svcclient.ErrForbidden):
		return it, ErrCodeNotFound, nil
	case err != nil:
		return it, "", err
	case it.Kind != "consumable" || it.SiteID != site:
		return it, ErrCodeRejected, nil
	}
	return it, "", nil
}

// Allowed reports whether the caller may take it out of the stock and charge projectID, as inventory checks it.
func (p *Poster) Allowed(ctx context.Context, it clients.Item, projectID string) (bool, error) {
	owners := []string{it.ProjectID}
	if projectID != "" && projectID != it.ProjectID {
		owners = append(owners, projectID)
	}
	for _, owner := range owners {
		parents := []arn.ARN{arn.Site(it.SiteID)}
		if owner != "" {
			parents = append(parents, arn.Project(it.SiteID, owner))
		}
		err := p.Authz.Check(ctx, PermAdjust, arn.New("inventory", it.SiteID, "stock", it.ID), parents...)
		if authzclient.Denied(err) {
			return false, nil
		}
		if err != nil {
			return false, err
		}
	}
	return true, nil
}

// Line returns the line taking quantity of it out of the stock: pending, or failed when the caller may not.
func (p *Poster) Line(ctx context.Context, it clients.Item, quantity float64, reference, projectID string) (model.StockLine, error) {
	l := model.StockLine{ItemID: it.ID, Quantity: quantity, Unit: it.Unit, Reference: reference, Status: model.StockPending}
	ok, err := p.Allowed(ctx, it, projectID)
	if err == nil && !ok {
		l.Status, l.Error = model.StockFailed, ErrCodeForbidden
	}
	return l, err
}

// PostAs is Post for a caller retrying a stored line: nothing is posted, and the line keeps its status, unless
// the caller may adjust the stock.
func (p *Poster) PostAs(ctx context.Context, l model.StockLine, projectID, reason string) (model.StockLine, error) {
	it, err := p.Inventory.Item(ctx, l.ItemID)
	if errors.Is(err, svcclient.ErrNotFound) {
		return p.Post(ctx, l, projectID, reason), nil
	}
	if err != nil {
		return l, err
	}
	ok, err := p.Allowed(ctx, it, projectID)
	if err != nil || !ok {
		if err == nil && l.Status == model.StockFailed {
			l.Error = ErrCodeForbidden
		}
		return l, err
	}
	return p.Post(ctx, l, projectID, reason), nil
}

// Post sends the movement of a line, unless one with its reference exists, and returns the line with
// its new status: transient errors leave it pending. Call it within Exclusive.
func (p *Poster) Post(ctx context.Context, l model.StockLine, projectID, reason string) model.StockLine {
	found, err := p.Inventory.HasMovement(ctx, l.ItemID, l.Reference)
	if err == nil && !found {
		err = p.Inventory.Move(ctx, l.ItemID, clients.Movement{Type: "out", Quantity: Round(l.Quantity), Reason: reason,
			ProjectID: projectID, Reference: l.Reference})
	}
	switch {
	case err == nil:
		l.Status, l.Error = model.StockDone, ""
	case errors.Is(err, svcclient.ErrForbidden):
		l.Status, l.Error = model.StockFailed, ErrCodeForbidden
	case errors.Is(err, clients.ErrRejected):
		l.Status, l.Error = model.StockFailed, ErrCodeRejected
	case errors.Is(err, svcclient.ErrNotFound):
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

package stock

import (
	"cmp"
	"context"
	"time"

	"github.com/Atelier-Epita/intranet/pkg/arn"
	"github.com/Atelier-Epita/intranet/pkg/clock"
	"github.com/Atelier-Epita/intranet/pkg/docstore"
	"github.com/Atelier-Epita/intranet/pkg/ids"
	"github.com/Atelier-Epita/intranet/pkg/mongox"
	"github.com/Atelier-Epita/intranet/pkg/problem"
	"github.com/Atelier-Epita/intranet/services/sales/internal/order"
	"github.com/Atelier-Epita/intranet/services/sales/internal/purchasing"
	"github.com/Atelier-Epita/intranet/services/sales/internal/store"
)

// Held is what inventory holds for a key after a reservation.
type Held struct {
	Key       string  `json:"key"`
	Requested float64 `json:"requested"`
	Held      float64 `json:"held"`
	Short     float64 `json:"short"`
}

// Inventory holds, releases and consumes stock on behalf of the caller.
type Inventory interface {
	Reserve(ctx context.Context, item, key string, quantity float64, reason string) (Held, error)
	Release(ctx context.Context, item, key string) error
	Consume(ctx context.Context, item, key, reason string) error
}

// NeedInput is a purchase need to open in a project.
type NeedInput struct {
	Kind        string  `json:"kind"`
	Description string  `json:"description"`
	Quantity    float64 `json:"quantity"`
	Unit        string  `json:"unit,omitempty"`
}

// Projects opens the needs of the project of an order, on behalf of the caller.
type Projects interface {
	CreateNeed(ctx context.Context, projectID string, in NeedInput) (string, error)
}

// Service reconciles the reservations of orders with inventory.
type Service struct {
	Store      *store.Store
	Inventory  Inventory
	Projects   Projects
	Purchasing *purchasing.Service
	Clock      clock.Func
}

// List returns the reservation records of an order, in line order of creation.
func (s *Service) List(ctx context.Context, orderID string) ([]Reservation, error) {
	return store.Page[Reservation](ctx, s.Store.Reservations, store.By("order_id", orderID), "", order.MaxLines*2)
}

// Sync brings the reservations of o in line with its status and lines, and returns the records.
// Inventory failures are kept in the records (status failed) so a later sync retries them; only
// a failing store is an error.
func (s *Service) Sync(ctx context.Context, o order.Order) ([]Reservation, error) {
	recs, err := s.List(ctx, o.ID)
	if err != nil {
		return nil, err
	}
	for _, st := range Plan(o, recs) {
		if err := s.apply(ctx, o, st); err != nil {
			return nil, err
		}
	}
	if recs, err = s.List(ctx, o.ID); err == nil && o.ProjectID != "" && o.CanProduce() {
		err = s.openNeeds(ctx, o, recs)
	}
	return recs, err
}

// apply runs one step against inventory and records the outcome.
func (s *Service) apply(ctx context.Context, o order.Order, st Step) error {
	line := cmp.Or(st.Want.LineID, st.Rec.LineID)
	// Read again: a release may have changed the record of the line since the plan.
	rec, found, err := mongox.Get[Reservation](ctx, s.Store.Reservations, store.Where("order_id", o.ID, "line_id", line))
	if err != nil {
		return store.Unavailable(err)
	}
	now := s.Clock.Now()
	if !found {
		rec = Reservation{ID: ids.New(), OrderID: o.ID, SiteID: o.SiteID, LineID: line, CreatedAt: now}
	}
	before := rec
	switch st.Op {
	case OpReserve:
		rec.ItemID, rec.Quantity = st.Want.ItemID, st.Want.Quantity
		h, err := s.Inventory.Reserve(ctx, rec.ItemID, Key(o.ID, rec.LineID), float64(rec.Quantity), "Commande "+o.Number)
		rec.Held, rec.Missing, rec.Error = h.Held, h.Short, ""
		rec.Status = Reserved
		if rec.Missing > 0 {
			rec.Status = Short
		}
		if err != nil {
			rec.Status, rec.Error = Failed, problem.From(err).Code
		}
	case OpRelease:
		if err := s.Inventory.Release(ctx, rec.ItemID, Key(o.ID, rec.LineID)); err != nil {
			rec.Status, rec.Error = Failed, problem.From(err).Code
		} else {
			rec.Status, rec.Held, rec.Missing, rec.Error = Released, 0, 0, ""
		}
	case OpConsume:
		if err := s.Inventory.Consume(ctx, rec.ItemID, Key(o.ID, rec.LineID), "Commande "+o.Number+" livrée"); err != nil {
			rec.Status, rec.Error = Failed, problem.From(err).Code
		} else {
			rec.Status, rec.Missing, rec.Error = Consumed, 0, ""
		}
	}
	if found && before == rec {
		return nil
	}
	return s.save(ctx, &rec, st.Op, now)
}

// save writes a record (insert or versioned replace) with its event and audit record.
func (s *Service) save(ctx context.Context, rec *Reservation, action string, now time.Time) error {
	rec.Version++
	rec.UpdatedAt = now
	return s.Store.Write(ctx, Type, func(ctx context.Context) (docstore.Effects, error) {
		return s.Store.Effect(ctx, docstore.Event{Type: "sales.stock." + action, Subject: rec.OrderID, Site: rec.SiteID,
			Data: map[string]any{"order_id": rec.OrderID, "site_id": rec.SiteID, "line_id": rec.LineID, "item_id": rec.ItemID,
				"status": rec.Status, "held": rec.Held, "missing": rec.Missing}},
			"sales.stock."+action, arn.New(store.Service, rec.SiteID, Type, rec.ID).String()), store.Put(ctx, s.Store.Reservations, rec.ID, rec.Version, *rec)
	})
}

// openNeeds opens a purchase need for the missing quantity of each short line, once, and links it
// to the order. A failing project is retried by the next sync.
func (s *Service) openNeeds(ctx context.Context, o order.Order, recs []Reservation) error {
	for i := range recs {
		r := &recs[i]
		if r.Status != Short || r.Missing <= 0 || r.NeedID != "" {
			continue
		}
		desc := "Stock manquant"
		if l, ok := o.Line(r.LineID); ok {
			desc += " : " + l.Description
		}
		id, err := s.Projects.CreateNeed(ctx, o.ProjectID, NeedInput{Kind: "consumable", Description: order.Truncate(desc, 500),
			Quantity: r.Missing, Unit: "piece"})
		if err != nil {
			continue
		}
		r.NeedID = id
		if err := s.save(ctx, r, "need", s.Clock.Now()); err != nil {
			return err
		}
		// The trace is a convenience: the need exists either way.
		_, _ = s.Purchasing.Add(ctx, o, purchasing.LinkInput{Kind: purchasing.KindNeed, RefID: id, LineID: r.LineID, Note: "stock"})
	}
	return nil
}

package stock

import (
	"context"
	"fmt"
	"time"

	"go.mongodb.org/mongo-driver/v2/bson"
	"go.mongodb.org/mongo-driver/v2/mongo/options"

	"github.com/Atelier-Epita/intranet/pkg/audit"
	"github.com/Atelier-Epita/intranet/pkg/ids"
	"github.com/Atelier-Epita/intranet/pkg/problem"
	"github.com/Atelier-Epita/intranet/services/sales/internal/order"
	"github.com/Atelier-Epita/intranet/services/sales/internal/production"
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

// Needs opens a purchase need in a project.
type Needs interface {
	CreateNeed(ctx context.Context, projectID string, in production.NeedInput) (string, error)
}

// Links ties a need to the order in the purchasing trace.
type Links interface {
	Add(ctx context.Context, o order.Order, in purchasing.LinkInput) (purchasing.Link, error)
}

// Service reconciles the reservations of orders with inventory.
type Service struct {
	Store     *store.Store
	Inventory Inventory
	Needs     Needs
	Links     Links
	Now       func() time.Time
}

func (s *Service) now() time.Time {
	if s.Now != nil {
		return s.Now().UTC()
	}
	return time.Now().UTC()
}

// List returns the reservation records of an order, in line order of creation.
func (s *Service) List(ctx context.Context, orderID string) ([]Reservation, error) {
	rs, err := store.Find[Reservation](ctx, s.Store.Reservations, bson.D{{Key: "order_id", Value: orderID}},
		options.Find().SetSort(bson.D{{Key: "_id", Value: 1}}).SetLimit(order.MaxLines*2))
	if err != nil {
		return nil, store.Unavailable(err)
	}
	return rs, nil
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
	recs, err = s.List(ctx, o.ID)
	if err != nil {
		return nil, err
	}
	if o.ProjectID != "" && Active(o.Status) {
		recs, err = s.openNeeds(ctx, o, recs)
	}
	return recs, err
}

// apply runs one step against inventory and records the outcome.
func (s *Service) apply(ctx context.Context, o order.Order, st Step) error {
	rec, found, err := store.Get[Reservation](ctx, s.Store.Reservations, bson.D{{Key: "order_id", Value: o.ID}, {Key: "line_id", Value: lineOf(st)}})
	if err != nil {
		return store.Unavailable(err)
	}
	now := s.now()
	if !found {
		rec = Reservation{ID: ids.New(), OrderID: o.ID, SiteID: o.SiteID, LineID: lineOf(st), CreatedAt: now}
	}
	before := rec
	var action string
	switch st.Op {
	case OpReserve:
		action = "reserve"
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
		action = "release"
		if err := s.Inventory.Release(ctx, rec.ItemID, Key(o.ID, rec.LineID)); err != nil {
			rec.Status, rec.Error = Failed, problem.From(err).Code
		} else {
			rec.Status, rec.Held, rec.Missing, rec.Error = Released, 0, 0, ""
		}
	case OpConsume:
		action = "consume"
		if err := s.Inventory.Consume(ctx, rec.ItemID, Key(o.ID, rec.LineID), "Commande "+o.Number+" livrée"); err != nil {
			rec.Status, rec.Error = Failed, problem.From(err).Code
		} else {
			rec.Status, rec.Missing, rec.Error = Consumed, 0, ""
		}
	}
	if found && same(before, rec) {
		return nil
	}
	return s.save(ctx, &rec, action, now)
}

// same reports whether two states of a record only differ by their timestamps.
func same(a, b Reservation) bool {
	return a.ItemID == b.ItemID && a.Quantity == b.Quantity && a.Held == b.Held && a.Missing == b.Missing &&
		a.Status == b.Status && a.Error == b.Error && a.NeedID == b.NeedID
}

func lineOf(st Step) string {
	if st.Op == OpReserve {
		return st.Want.LineID
	}
	return st.Rec.LineID
}

// save writes a record (insert or versioned replace) with its event and audit record.
func (s *Service) save(ctx context.Context, rec *Reservation, action string, now time.Time) error {
	rec.Version++
	rec.UpdatedAt = now
	err := store.WriteError(Type, s.Store.Tx(ctx, func(ctx context.Context) (store.Effects, error) {
		if err := store.Put(ctx, s.Store.Reservations, rec.ID, rec.Version, *rec); err != nil {
			return store.Effects{}, err
		}
		return store.Effects{
			Events: []store.Event{{Type: "sales.stock." + action, Subject: rec.OrderID, Site: rec.SiteID,
				Data: map[string]any{"order_id": rec.OrderID, "site_id": rec.SiteID, "line_id": rec.LineID, "item_id": rec.ItemID,
					"status": rec.Status, "held": rec.Held, "missing": rec.Missing}}},
			Audit: []audit.Record{store.Record(ctx, "sales.stock."+action, fmt.Sprintf("atl:sales:%s:%s/%s", rec.SiteID, Type, rec.ID))},
		}, nil
	}))
	return err
}

// openNeeds opens a purchase need for the missing quantity of each short line, once, and links it
// to the order. A failing project is retried by the next sync.
func (s *Service) openNeeds(ctx context.Context, o order.Order, recs []Reservation) ([]Reservation, error) {
	for i := range recs {
		r := &recs[i]
		if r.Status != Short || r.Missing <= 0 || r.NeedID != "" || s.Needs == nil {
			continue
		}
		desc := "Stock manquant"
		if l, ok := o.Line(r.LineID); ok {
			desc += " : " + l.Description
		}
		id, err := s.Needs.CreateNeed(ctx, o.ProjectID, production.NeedInput{Kind: "consumable", Description: truncate(desc, 500),
			Quantity: r.Missing, Unit: "piece"})
		if err != nil {
			continue
		}
		r.NeedID = id
		if err := s.save(ctx, r, "need", s.now()); err != nil {
			return recs, err
		}
		if s.Links != nil {
			// The trace is a convenience: the need exists either way.
			_, _ = s.Links.Add(ctx, o, purchasing.LinkInput{Kind: purchasing.KindNeed, RefID: id, LineID: r.LineID, Note: "stock"})
		}
	}
	return recs, nil
}

func truncate(s string, n int) string {
	if r := []rune(s); len(r) > n {
		return string(r[:n])
	}
	return s
}

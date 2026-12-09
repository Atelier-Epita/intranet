package purchasing

import (
	"context"
	"strings"
	"time"

	"go.mongodb.org/mongo-driver/v2/bson"
	"go.mongodb.org/mongo-driver/v2/mongo/options"

	"github.com/Atelier-Epita/intranet/pkg/audit"
	"github.com/Atelier-Epita/intranet/pkg/ids"
	"github.com/Atelier-Epita/intranet/pkg/principal"
	"github.com/Atelier-Epita/intranet/pkg/problem"
	"github.com/Atelier-Epita/intranet/services/sales/internal/order"
	"github.com/Atelier-Epita/intranet/services/sales/internal/production"
	"github.com/Atelier-Epita/intranet/services/sales/internal/store"
)

// Service handles purchase links, the trace and the margin of orders.
type Service struct {
	Store      *store.Store
	Production *production.Service
	Purchases  Purchases
	Now        func() time.Time
}

func (s *Service) now() time.Time {
	if s.Now != nil {
		return s.Now().UTC()
	}
	return time.Now().UTC()
}

// LinkInput links a purchase or a need to an order, a line or an item.
type LinkInput struct {
	Kind   string `json:"kind" binding:"required,oneof=purchase need"`
	RefID  string `json:"ref_id" binding:"required,len=26"`
	LineID string `json:"line_id" binding:"omitempty,len=26"`
	ItemID string `json:"item_id" binding:"omitempty,len=26"`
	Note   string `json:"note" binding:"max=500"`
}

func linkNotFound() error { return problem.NotFound("link_not_found", "purchase link not found") }

// Link returns a link.
func (s *Service) Link(ctx context.Context, id string) (Link, error) {
	if !ids.Valid(id) {
		return Link{}, linkNotFound()
	}
	l, found, err := store.Get[Link](ctx, s.Store.Links, store.ByID(id))
	switch {
	case err != nil:
		return l, store.Unavailable(err)
	case !found || l.DeletedAt != nil:
		return l, linkNotFound()
	}
	return l, nil
}

// Links lists the live links of an order in creation order.
func (s *Service) Links(ctx context.Context, orderID string) ([]Link, error) {
	ls, err := store.Find[Link](ctx, s.Store.Links, bson.D{{Key: "order_id", Value: orderID}, {Key: "deleted_at", Value: bson.D{{Key: "$exists", Value: false}}}},
		options.Find().SetSort(bson.D{{Key: "_id", Value: 1}}).SetLimit(MaxLinksPerOrder))
	return ls, store.Unavailable(err)
}

// Add links a purchase or a need to the order. A purchase is read from finance with the caller's
// permissions, which fixes its amount and status; the same reference can be linked once per
// target.
func (s *Service) Add(ctx context.Context, o order.Order, in LinkInput) (Link, error) {
	in.Note = strings.TrimSpace(in.Note)
	f := map[string]string{}
	if !ids.Valid(in.RefID) {
		f["ref_id"] = "invalid"
	}
	if in.LineID != "" {
		if _, ok := o.Line(in.LineID); !ok {
			f["line_id"] = "invalid"
		}
	}
	if len([]rune(in.Note)) > MaxNote {
		f["note"] = "max"
	}
	if in.ItemID != "" {
		it, err := s.Production.Item(ctx, in.ItemID)
		if err != nil || it.OrderID != o.ID {
			f["item_id"] = "invalid"
		}
	}
	if len(f) > 0 {
		return Link{}, problem.Validation(f)
	}
	existing, err := s.Links(ctx, o.ID)
	if err != nil {
		return Link{}, err
	}
	if len(existing) >= MaxLinksPerOrder {
		return Link{}, problem.Conflict("too_many_links", "the order has too many purchase links")
	}
	for _, l := range existing {
		if l.Kind == in.Kind && l.RefID == in.RefID && l.LineID == in.LineID && l.ItemID == in.ItemID {
			return Link{}, problem.Conflict("link_exists", "this purchase is already linked there")
		}
	}
	now := s.now()
	l := Link{ID: ids.New(), OrderID: o.ID, SiteID: o.SiteID, LineID: in.LineID, ItemID: in.ItemID, Kind: in.Kind, RefID: in.RefID,
		Note: in.Note, CreatedBy: principal.FromContext(ctx).ID, CreatedAt: now, UpdatedAt: now}
	if in.Kind == KindPurchase {
		if err := s.read(ctx, &l); err != nil {
			return Link{}, err
		}
	}
	err = store.WriteError("link", s.Store.Tx(ctx, func(ctx context.Context) (store.Effects, error) {
		if _, err := s.Store.Links.InsertOne(ctx, l); err != nil {
			return store.Effects{}, store.Unavailable(err)
		}
		return s.effects(ctx, "link", l), nil
	}))
	return l, err
}

// read sets the title, status and amount of a purchase link from finance.
func (s *Service) read(ctx context.Context, l *Link) error {
	if s.Purchases == nil {
		return problem.Unavailable("finance unavailable")
	}
	p, err := s.Purchases.Purchase(ctx, l.RefID)
	if err != nil {
		return err
	}
	l.Title, l.Status, l.AmountCents = p.Title, p.Status, p.NetCents
	return nil
}

// Refresh reads the purchase of a link again (its amount changes once invoiced).
func (s *Service) Refresh(ctx context.Context, l Link) (Link, error) {
	if l.Kind != KindPurchase {
		return l, nil
	}
	if err := s.read(ctx, &l); err != nil {
		return l, err
	}
	l.UpdatedAt = s.now()
	err := store.WriteError("link", s.Store.Tx(ctx, func(ctx context.Context) (store.Effects, error) {
		if _, err := s.Store.Links.ReplaceOne(ctx, store.ByID(l.ID), l); err != nil {
			return store.Effects{}, store.Unavailable(err)
		}
		return s.effects(ctx, "refresh", l), nil
	}))
	return l, err
}

// Remove unlinks a purchase (soft delete).
func (s *Service) Remove(ctx context.Context, l Link) error {
	now := s.now()
	l.DeletedAt, l.UpdatedAt = &now, now
	return store.WriteError("link", s.Store.Tx(ctx, func(ctx context.Context) (store.Effects, error) {
		if _, err := s.Store.Links.ReplaceOne(ctx, store.ByID(l.ID), l); err != nil {
			return store.Effects{}, store.Unavailable(err)
		}
		return s.effects(ctx, "unlink", l), nil
	}))
}

func (s *Service) effects(ctx context.Context, action string, l Link) store.Effects {
	return store.Effects{
		Events: []store.Event{{Type: "sales.order.purchase_" + eventNames[action], Subject: l.OrderID, Site: l.SiteID,
			Data: map[string]string{"order_id": l.OrderID, "site_id": l.SiteID, "link_id": l.ID, "kind": l.Kind}}},
		Audit: []audit.Record{store.Record(ctx, "sales.order."+action+"_purchase", "atl:sales:"+l.SiteID+":"+Type+"/"+l.ID)},
	}
}

var eventNames = map[string]string{"link": "linked", "refresh": "refreshed", "unlink": "unlinked"}

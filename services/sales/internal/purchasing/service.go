package purchasing

import (
	"context"
	"strings"

	"github.com/Atelier-Epita/intranet/pkg/arn"
	"github.com/Atelier-Epita/intranet/pkg/clock"
	"github.com/Atelier-Epita/intranet/pkg/docstore"
	"github.com/Atelier-Epita/intranet/pkg/ids"
	"github.com/Atelier-Epita/intranet/pkg/mongox"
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
	Clock      clock.Func
}

// LinkInput links a purchase or a need to an order, a line or an item.
type LinkInput struct {
	Kind   string `json:"kind" binding:"required,oneof=purchase need"`
	RefID  string `json:"ref_id" binding:"required,len=26"`
	LineID string `json:"line_id" binding:"omitempty,len=26"`
	ItemID string `json:"item_id" binding:"omitempty,len=26"`
	Note   string `json:"note" binding:"max=500"`
}

// Link returns a live link of an order.
func (s *Service) Link(ctx context.Context, orderID, id string) (Link, error) {
	missing := problem.NotFound("link_not_found", "purchase link not found")
	if !ids.Valid(id) {
		return Link{}, missing
	}
	return store.Load[Link](ctx, s.Store.Links, mongox.NotDeleted(store.Where("_id", id, "order_id", orderID)), missing)
}

// Links lists the live links of an order in creation order.
func (s *Service) Links(ctx context.Context, orderID string) ([]Link, error) {
	return store.Page[Link](ctx, s.Store.Links, mongox.NotDeleted(store.By("order_id", orderID)), "", MaxLinksPerOrder)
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
	if in.ItemID != "" {
		it, err := s.Production.Item(ctx, in.ItemID)
		if err != nil || it.OrderID != o.ID {
			f["item_id"] = "invalid"
		}
	}
	if err := problem.Invalid(f); err != nil {
		return Link{}, err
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
	now := s.Clock.Now()
	l := Link{ID: ids.New(), OrderID: o.ID, SiteID: o.SiteID, LineID: in.LineID, ItemID: in.ItemID, Kind: in.Kind, RefID: in.RefID,
		Note: in.Note, CreatedBy: principal.FromContext(ctx).ID, CreatedAt: now, UpdatedAt: now}
	if in.Kind == KindPurchase {
		if err := s.read(ctx, &l); err != nil {
			return Link{}, err
		}
	}
	return l, s.save(ctx, "link", l)
}

// read sets the title, status and amount of a purchase link from finance.
func (s *Service) read(ctx context.Context, l *Link) error {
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
	l.UpdatedAt = s.Clock.Now()
	return l, s.save(ctx, "refresh", l)
}

// Remove unlinks a purchase (soft delete).
func (s *Service) Remove(ctx context.Context, l Link) error {
	now := s.Clock.Now()
	l.DeletedAt, l.UpdatedAt = &now, now
	return s.save(ctx, "unlink", l)
}

var eventNames = map[string]string{"link": "linked", "refresh": "refreshed", "unlink": "unlinked"}

// save inserts a new link (action "link") or replaces it.
func (s *Service) save(ctx context.Context, action string, l Link) error {
	return s.Store.Write(ctx, "link", func(ctx context.Context) (docstore.Effects, error) {
		var err error
		if action == "link" {
			err = store.Insert(ctx, s.Store.Links, l)
		} else {
			_, err = s.Store.Links.ReplaceOne(ctx, mongox.ByID(l.ID), l)
		}
		return s.Store.Effect(ctx, docstore.Event{Type: "sales.order.purchase_" + eventNames[action], Subject: l.OrderID, Site: l.SiteID,
			Data: map[string]string{"order_id": l.OrderID, "site_id": l.SiteID, "link_id": l.ID, "kind": l.Kind}},
			"sales.order."+action+"_purchase", arn.New(store.Service, l.SiteID, Type, l.ID).String()), err
	})
}

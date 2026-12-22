package production

import (
	"context"
	"slices"

	"go.mongodb.org/mongo-driver/v2/bson"

	"github.com/Atelier-Epita/intranet/pkg/arn"
	"github.com/Atelier-Epita/intranet/pkg/docstore"
	"github.com/Atelier-Epita/intranet/pkg/ids"
	"github.com/Atelier-Epita/intranet/pkg/mongox"
	"github.com/Atelier-Epita/intranet/pkg/principal"
	"github.com/Atelier-Epita/intranet/pkg/problem"
	"github.com/Atelier-Epita/intranet/services/sales/internal/store"
)

// Designs lists the live designs of an order.
func (s *Service) Designs(ctx context.Context, orderID string) ([]Design, error) {
	return store.Find[Design](ctx, s.Store.Designs, mongox.NotDeleted(store.By("order_id", orderID)))
}

// Design reads a design.
func (s *Service) Design(ctx context.Context, id string) (Design, error) {
	missing := problem.NotFound("design_not_found", "design not found")
	if !ids.Valid(id) {
		return Design{}, missing
	}
	return store.Load[Design](ctx, s.Store.Designs, mongox.NotDeleted(mongox.ByID(id)), missing)
}

// Attach creates the designs of in for an order and puts the assets on their items.
func (s *Service) Attach(ctx context.Context, orderID string, in DesignInput) ([]Design, error) {
	o, err := s.editable(ctx, orderID)
	if err != nil {
		return nil, err
	}
	if o.ProjectID == "" {
		return nil, problem.Conflict("no_project", "the order has no project yet")
	}
	items, err := s.itemsBy(ctx, "order_id", orderID)
	if err != nil {
		return nil, err
	}
	now, actor := s.Clock.Now(), principal.FromContext(ctx).ID
	base := Design{Version: 1, OrderID: o.ID, SiteID: o.SiteID, ProjectID: o.ProjectID, CreatedBy: actor, CreatedAt: now, UpdatedAt: now}
	var designs []Design
	if len(in.Mapping) > 0 {
		if designs, err = mappedDesigns(base, items, in.Mapping); err != nil {
			return nil, err
		}
	} else {
		if !ids.Valid(in.AssetID) || in.Scope == "" {
			return nil, problem.Validation(map[string]string{"asset_id": "required"})
		}
		d := base
		d.AssetID = in.AssetID
		if err := d.rescope(in.Scope, in.LineID, in.ItemIDs); err != nil {
			return nil, err
		}
		designs = []Design{d}
	}
	for i := range designs {
		designs[i].ID = ids.New()
		if !slices.ContainsFunc(items, designs[i].Match) {
			return nil, problem.Validation(map[string]string{"scope": "no_target"})
		}
	}
	err = s.Store.Write(ctx, "design", func(ctx context.Context) (docstore.Effects, error) {
		var evs []Event
		for _, d := range designs {
			for _, it := range items {
				if d.Match(it) {
					evs = append(evs, s.event(ctx, o.ID, it.ID, "", ActDesign, map[string]string{"asset_id": d.AssetID, "design_id": d.ID, "op": "added"}))
				}
			}
		}
		if err := store.Insert(ctx, s.Store.Designs, designs...); err != nil {
			return docstore.Effects{}, err
		}
		for _, d := range designs {
			if err := s.sync(ctx, d.AssetID, items); err != nil {
				return docstore.Effects{}, err
			}
		}
		return s.designEffects(ctx, "attach", designs...), store.Insert(ctx, s.Store.ItemEvents, evs...)
	})
	return designs, err
}

// sync aligns the items with the stored designs of asset: it is put on the live items a design
// matches and removed from the live items none matches. It runs inside the transaction that
// changed the designs, which it therefore sees.
func (s *Service) sync(ctx context.Context, asset string, items []Item) error {
	stored, err := store.Find[Design](ctx, s.Store.Designs,
		mongox.NotDeleted(store.Where("order_id", items[0].OrderID, "asset_id", asset)))
	if err != nil {
		return err
	}
	var add, drop []string
	for _, it := range items {
		has := slices.Contains(it.AssetIDs, asset)
		wanted := slices.ContainsFunc(stored, func(d Design) bool { return d.Match(it) })
		switch {
		case wanted && !has:
			add = append(add, it.ID)
		case !wanted && has && it.Live():
			drop = append(drop, it.ID)
		}
	}
	for op, list := range map[string][]string{"$addToSet": add, "$pull": drop} {
		if len(list) == 0 {
			continue
		}
		if _, err := s.Store.Items.UpdateMany(ctx, store.By("_id", store.In(list)), bson.D{{Key: op, Value: store.By("asset_ids", asset)},
			{Key: "$inc", Value: store.By("version", 1)}, {Key: "$set", Value: store.By("updated_at", s.Clock.Now())}}); err != nil {
			return store.Unavailable(err)
		}
	}
	return nil
}

// designEvents maps an action to its event name.
var designEvents = map[string]string{"attach": "attached", "rescope": "rescoped", "remove": "removed"}

func (s *Service) designEffects(ctx context.Context, action string, ds ...Design) docstore.Effects {
	var eff docstore.Effects
	for _, d := range ds {
		eff.Add(s.Store.Effect(ctx, docstore.Event{Type: "sales.design." + designEvents[action], Subject: d.ID, Site: d.SiteID,
			Data: Data{OrderID: d.OrderID, SiteID: d.SiteID, ProjectID: d.ProjectID, Count: len(d.ItemIDs)}},
			"sales.design."+action, arn.New(store.Service, d.SiteID, DesignType, d.ID).String()))
	}
	return eff
}

// Rescope changes the scope of a design (promotion to global, or restriction). Items that no
// longer match lose the asset, unless another design of the same asset covers them.
func (s *Service) Rescope(ctx context.Context, d Design, in DesignPatch) (Design, error) {
	if _, err := s.editable(ctx, d.OrderID); err != nil {
		return d, err
	}
	if err := d.rescope(in.Scope, in.LineID, in.ItemIDs); err != nil {
		return d, err
	}
	d.UpdatedAt = s.Clock.Now()
	d.Version++
	return d, s.changeDesign(ctx, d, "rescope")
}

// RemoveDesign deletes a design; its assets leave the items no other design covers.
func (s *Service) RemoveDesign(ctx context.Context, d Design) error {
	if _, err := s.editable(ctx, d.OrderID); err != nil {
		return err
	}
	now := s.Clock.Now()
	d.DeletedAt, d.UpdatedAt = &now, now
	d.Version++
	return s.changeDesign(ctx, d, "remove")
}

func (s *Service) changeDesign(ctx context.Context, d Design, op string) error {
	return s.Store.Write(ctx, "design", func(ctx context.Context) (docstore.Effects, error) {
		items, err := s.itemsBy(ctx, "order_id", d.OrderID)
		if err != nil || len(items) == 0 {
			return docstore.Effects{}, err
		}
		if err := store.Put(ctx, s.Store.Designs, d.ID, d.Version, d); err != nil {
			return docstore.Effects{}, err
		}
		if err := s.sync(ctx, d.AssetID, items); err != nil {
			return docstore.Effects{}, err
		}
		return s.designEffects(ctx, op, d), store.Insert(ctx, s.Store.ItemEvents, s.event(ctx, d.OrderID, "", "", ActDesign,
			map[string]string{"asset_id": d.AssetID, "design_id": d.ID, "op": op, "scope": d.Scope}))
	})
}

// inherit gives new items the designs of their order (order and line scopes).
func (s *Service) inherit(ctx context.Context, orderID string, fresh []Item) error {
	ds, err := s.Designs(ctx, orderID)
	if err != nil || len(ds) == 0 || len(fresh) == 0 {
		return err
	}
	for i := range fresh {
		for _, d := range ds {
			if d.Scope != ScopeItems && d.Match(fresh[i]) && !slices.Contains(fresh[i].AssetIDs, d.AssetID) {
				fresh[i].AssetIDs = append(fresh[i].AssetIDs, d.AssetID)
			}
		}
	}
	return nil
}

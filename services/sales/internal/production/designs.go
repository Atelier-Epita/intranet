package production

import (
	"context"
	"slices"

	"go.mongodb.org/mongo-driver/v2/bson"

	"github.com/Atelier-Epita/intranet/pkg/ids"
	"github.com/Atelier-Epita/intranet/pkg/principal"
	"github.com/Atelier-Epita/intranet/pkg/problem"
	"github.com/Atelier-Epita/intranet/services/sales/internal/store"
)

// Designs lists the live designs of an order.
func (s *Service) Designs(ctx context.Context, orderID string) ([]Design, error) {
	ds, err := store.Find[Design](ctx, s.Store.Designs, bson.D{{Key: "order_id", Value: orderID}, {Key: "deleted_at", Value: bson.D{{Key: "$exists", Value: false}}}})
	return ds, store.Unavailable(err)
}

// Design reads a design.
func (s *Service) Design(ctx context.Context, id string) (Design, error) {
	notFound := problem.NotFound("design_not_found", "design not found")
	if !ids.Valid(id) {
		return Design{}, notFound
	}
	d, found, err := store.Get[Design](ctx, s.Store.Designs, store.ByID(id))
	switch {
	case err != nil:
		return d, store.Unavailable(err)
	case !found || d.DeletedAt != nil:
		return d, notFound
	}
	return d, nil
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
	items, err := store.Find[Item](ctx, s.Store.Items, bson.D{{Key: "order_id", Value: orderID}})
	if err != nil {
		return nil, store.Unavailable(err)
	}
	now, actor := s.now(), principal.FromContext(ctx).ID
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
		if f := scopeErrors(in.Scope, in.LineID, in.ItemIDs); len(f) > 0 {
			return nil, problem.Validation(f)
		}
		d := base
		d.AssetID, d.Scope = in.AssetID, in.Scope
		if in.Scope == ScopeLine {
			d.LineID = in.LineID
		}
		if in.Scope == ScopeItems {
			d.ItemIDs = slices.Clone(in.ItemIDs)
		}
		designs = []Design{d}
	}
	for i := range designs {
		designs[i].ID = ids.New()
		if !slices.ContainsFunc(items, designs[i].Match) {
			return nil, problem.Validation(map[string]string{"scope": "no_target"})
		}
	}
	err = s.write(ctx, "design", func(ctx context.Context) (store.Effects, error) {
		docs := make([]any, len(designs))
		var evs []Event
		for i, d := range designs {
			docs[i] = d
			for _, it := range items {
				if d.Match(it) {
					evs = append(evs, s.event(ctx, o.ID, it.ID, "", ActDesign, map[string]string{"asset_id": d.AssetID, "design_id": d.ID, "op": "added"}))
				}
			}
		}
		if _, err := s.Store.Designs.InsertMany(ctx, docs); err != nil {
			return store.Effects{}, insertError(err)
		}
		for _, d := range designs {
			if err := s.sync(ctx, d.AssetID, items); err != nil {
				return store.Effects{}, err
			}
		}
		if err := s.insertEvents(ctx, evs); err != nil {
			return store.Effects{}, err
		}
		return s.designEffects(ctx, o.ID, o.SiteID, o.ProjectID, "attach", designs), nil
	})
	return designs, err
}

// sync aligns the items with the stored designs of asset: it is put on the live items a design
// matches and removed from the live items none matches. It runs inside the transaction that
// changed the designs, which it therefore sees.
func (s *Service) sync(ctx context.Context, asset string, items []Item) error {
	stored, err := store.Find[Design](ctx, s.Store.Designs, bson.D{{Key: "order_id", Value: items[0].OrderID}, {Key: "asset_id", Value: asset},
		{Key: "deleted_at", Value: bson.D{{Key: "$exists", Value: false}}}})
	if err != nil {
		return store.Unavailable(err)
	}
	var have, drop []string
	for _, it := range items {
		if slices.ContainsFunc(stored, func(d Design) bool { return d.Match(it) }) {
			if !slices.Contains(it.AssetIDs, asset) {
				have = append(have, it.ID)
			}
		} else if it.Live() && slices.Contains(it.AssetIDs, asset) {
			drop = append(drop, it.ID)
		}
	}
	now := s.now()
	if len(have) > 0 {
		if _, err := s.Store.Items.UpdateMany(ctx, bson.D{{Key: "_id", Value: bson.D{{Key: "$in", Value: have}}}},
			bson.D{{Key: "$addToSet", Value: bson.D{{Key: "asset_ids", Value: asset}}}, {Key: "$inc", Value: bson.D{{Key: "version", Value: 1}}},
				{Key: "$set", Value: bson.D{{Key: "updated_at", Value: now}}}}); err != nil {
			return store.Unavailable(err)
		}
	}
	if len(drop) > 0 {
		if _, err := s.Store.Items.UpdateMany(ctx, bson.D{{Key: "_id", Value: bson.D{{Key: "$in", Value: drop}}}},
			bson.D{{Key: "$pull", Value: bson.D{{Key: "asset_ids", Value: asset}}}, {Key: "$inc", Value: bson.D{{Key: "version", Value: 1}}},
				{Key: "$set", Value: bson.D{{Key: "updated_at", Value: now}}}}); err != nil {
			return store.Unavailable(err)
		}
	}
	return nil
}

// designEvents maps an action to its event name.
var designEvents = map[string]string{"attach": "attached", "rescope": "rescoped", "remove": "removed"}

func (s *Service) designEffects(ctx context.Context, orderID, site, project, action string, ds []Design) store.Effects {
	eff := store.Effects{}
	for _, d := range ds {
		eff.Events = append(eff.Events, store.Event{Type: "sales.design." + designEvents[action], Subject: d.ID, Site: site,
			Data: Data{OrderID: orderID, SiteID: site, ProjectID: project, Count: len(d.ItemIDs)}})
		eff.Audit = append(eff.Audit, store.Record(ctx, "sales.design."+action, "atl:sales:"+site+":"+DesignType+"/"+d.ID))
	}
	return eff
}

// Rescope changes the scope of a design (promotion to global, or restriction). Items that no
// longer match lose the asset, unless another design of the same asset covers them.
func (s *Service) Rescope(ctx context.Context, d Design, in DesignPatch) (Design, error) {
	if _, err := s.editable(ctx, d.OrderID); err != nil {
		return d, err
	}
	if f := scopeErrors(in.Scope, in.LineID, in.ItemIDs); len(f) > 0 {
		return d, problem.Validation(f)
	}
	d.Scope, d.LineID, d.ItemIDs = in.Scope, "", nil
	if in.Scope == ScopeLine {
		d.LineID = in.LineID
	}
	if in.Scope == ScopeItems {
		d.ItemIDs = slices.Clone(in.ItemIDs)
	}
	d.UpdatedAt = s.now()
	d.Version++
	err := s.changeDesign(ctx, d, "rescope", func(ctx context.Context) error {
		return store.Put(ctx, s.Store.Designs, d.ID, d.Version, d)
	})
	return d, err
}

// RemoveDesign deletes a design; its assets leave the items no other design covers.
func (s *Service) RemoveDesign(ctx context.Context, d Design) error {
	if _, err := s.editable(ctx, d.OrderID); err != nil {
		return err
	}
	now := s.now()
	d.DeletedAt, d.UpdatedAt = &now, now
	d.Version++
	return s.changeDesign(ctx, d, "remove", func(ctx context.Context) error {
		return store.Put(ctx, s.Store.Designs, d.ID, d.Version, d)
	})
}

func (s *Service) changeDesign(ctx context.Context, d Design, op string, put func(context.Context) error) error {
	return s.write(ctx, "design", func(ctx context.Context) (store.Effects, error) {
		items, err := store.Find[Item](ctx, s.Store.Items, bson.D{{Key: "order_id", Value: d.OrderID}})
		if err != nil {
			return store.Effects{}, store.Unavailable(err)
		}
		if len(items) == 0 {
			return store.Effects{}, nil
		}
		if err := put(ctx); err != nil {
			return store.Effects{}, err
		}
		if err := s.sync(ctx, d.AssetID, items); err != nil {
			return store.Effects{}, err
		}
		if err := s.insertEvents(ctx, []Event{s.event(ctx, d.OrderID, "", "", ActDesign, map[string]string{"asset_id": d.AssetID, "design_id": d.ID, "op": op, "scope": d.Scope})}); err != nil {
			return store.Effects{}, err
		}
		return s.designEffects(ctx, d.OrderID, d.SiteID, d.ProjectID, op, []Design{d}), nil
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

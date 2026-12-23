package production

import (
	"context"
	"slices"

	"go.mongodb.org/mongo-driver/v2/bson"
	"go.mongodb.org/mongo-driver/v2/mongo/options"

	"github.com/Atelier-Epita/intranet/pkg/arn"
	"github.com/Atelier-Epita/intranet/pkg/docstore"
	"github.com/Atelier-Epita/intranet/pkg/ids"
	"github.com/Atelier-Epita/intranet/pkg/mongox"
	"github.com/Atelier-Epita/intranet/pkg/problem"
	"github.com/Atelier-Epita/intranet/services/projects/internal/project"
	"github.com/Atelier-Epita/intranet/services/projects/internal/store"
)

// Designs lists the live designs of a project.
func (s *Service) Designs(ctx context.Context, projectID string) ([]Design, error) {
	return store.Find[Design](ctx, s.Store.Designs, mongox.NotDeleted(store.By("project_id", projectID)), byID())
}

// Design reads a design of p.
func (s *Service) Design(ctx context.Context, p project.Project, id string) (Design, error) {
	missing := problem.NotFound("design_not_found", "design not found")
	if !ids.Valid(id) {
		return Design{}, missing
	}
	return store.Load[Design](ctx, s.Store.Designs, mongox.NotDeleted(store.Where("_id", id, "project_id", p.ID)), missing)
}

// targets reads what designs need to know of the items of the project.
func (c *change) targets(ctx context.Context) ([]Item, error) {
	projection := bson.D{}
	for _, k := range []string{"project_id", "kind", "status", "line_id", "code", "asset_ids"} {
		projection = append(projection, bson.E{Key: k, Value: 1})
	}
	return store.Find[Item](ctx, c.s.Store.Items, store.By("project_id", c.state.ID), options.Find().SetProjection(projection))
}

// newDesigns builds the designs asked by in, without checking that they apply to an item.
func newDesigns(base Design, items []Item, in DesignInput) ([]Design, error) {
	if len(in.Mapping) > 0 {
		return mappedDesigns(base, items, in.Mapping)
	}
	if !ids.Valid(in.AssetID) || in.Scope == "" {
		return nil, problem.Validation(map[string]string{"asset_id": "required"})
	}
	base.AssetID = in.AssetID
	return []Design{base}, nil
}

// Attach creates the designs of in for p and puts the assets on their items.
func (s *Service) Attach(ctx context.Context, p project.Project, in DesignInput) ([]Design, error) {
	var designs []Design
	err := s.write(ctx, p.ID, func(ctx context.Context, c *change) (docstore.Effects, error) {
		items, err := c.targets(ctx)
		if err != nil {
			return docstore.Effects{}, err
		}
		base := Design{Version: 1, OrderID: c.state.OrderID, SiteID: c.state.SiteID, ProjectID: c.state.ID,
			CreatedBy: c.actor, CreatedAt: c.now, UpdatedAt: c.now}
		if designs, err = newDesigns(base, items, in); err != nil {
			return docstore.Effects{}, err
		}
		for i := range designs {
			d := &designs[i]
			d.ID = ids.New()
			if len(in.Mapping) == 0 {
				if err := d.rescope(in.Scope, in.LineID, in.ItemIDs); err != nil {
					return docstore.Effects{}, err
				}
			}
			if !slices.ContainsFunc(items, d.Match) {
				return docstore.Effects{}, problem.Validation(map[string]string{"scope": "no_target"})
			}
			for _, it := range items {
				if d.Match(it) {
					c.log(it.ID, "", ActDesign, map[string]string{"asset_id": d.AssetID, "design_id": d.ID, "op": "added"})
				}
			}
		}
		if err := store.Insert(ctx, s.Store.Designs, designs...); err != nil {
			return docstore.Effects{}, err
		}
		for _, d := range designs {
			if err := c.spread(ctx, d.AssetID, items); err != nil {
				return docstore.Effects{}, err
			}
		}
		return s.designEffects(ctx, "attach", designs...), nil
	})
	return designs, err
}

// spread aligns the items with the stored designs of asset: it is put on the live items a design
// matches and removed from the live items none matches.
func (c *change) spread(ctx context.Context, asset string, items []Item) error {
	stored, err := store.Find[Design](ctx, c.s.Store.Designs,
		mongox.NotDeleted(store.Where("project_id", c.state.ID, "asset_id", asset)))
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
		if _, err := c.s.Store.Items.UpdateMany(ctx, store.By("_id", store.In(list)), bson.D{{Key: op, Value: store.By("asset_ids", asset)},
			{Key: "$inc", Value: store.By("version", 1)}, {Key: "$set", Value: store.By("updated_at", c.now)}}); err != nil {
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
		eff.Add(s.Store.Effect(ctx, docstore.Event{Type: "projects.design." + designEvents[action], Subject: d.ID, Site: d.SiteID,
			Data: Data{OrderID: d.OrderID, SiteID: d.SiteID, ProjectID: d.ProjectID, Count: len(d.ItemIDs)}},
			"projects.design."+action, arn.New(store.Service, d.SiteID, DesignType, d.ID).String()))
	}
	return eff
}

// Rescope changes the scope of a design (promotion to the whole order, or restriction). Items that
// no longer match lose the asset, unless another design of the same asset covers them.
func (s *Service) Rescope(ctx context.Context, d Design, in DesignPatch) (Design, error) {
	if err := d.rescope(in.Scope, in.LineID, in.ItemIDs); err != nil {
		return d, err
	}
	return s.changeDesign(ctx, d, "rescope")
}

// RemoveDesign deletes a design; its asset leaves the items no other design covers.
func (s *Service) RemoveDesign(ctx context.Context, d Design) error {
	now := s.Clock.Now()
	d.DeletedAt = &now
	_, err := s.changeDesign(ctx, d, "remove")
	return err
}

func (s *Service) changeDesign(ctx context.Context, d Design, op string) (Design, error) {
	d.UpdatedAt = s.Clock.Now()
	d.Version++
	return d, s.write(ctx, d.ProjectID, func(ctx context.Context, c *change) (docstore.Effects, error) {
		items, err := c.targets(ctx)
		if err != nil {
			return docstore.Effects{}, err
		}
		if err := store.Put(ctx, s.Store.Designs, d.ID, d.Version, d); err != nil {
			return docstore.Effects{}, err
		}
		if err := c.spread(ctx, d.AssetID, items); err != nil {
			return docstore.Effects{}, err
		}
		c.log("", "", ActDesign, map[string]string{"asset_id": d.AssetID, "design_id": d.ID, "op": op, "scope": d.Scope})
		return s.designEffects(ctx, op, d), nil
	})
}

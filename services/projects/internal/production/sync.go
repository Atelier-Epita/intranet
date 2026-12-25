package production

import (
	"context"

	"go.mongodb.org/mongo-driver/v2/bson"

	"github.com/Atelier-Epita/intranet/pkg/docstore"
	"github.com/Atelier-Epita/intranet/pkg/mongox"
	"github.com/Atelier-Epita/intranet/pkg/problem"
	"github.com/Atelier-Epita/intranet/services/projects/internal/project"
	"github.com/Atelier-Epita/intranet/services/projects/internal/store"
)

// Sync aligns the production of p with its order, read from sales as the caller: missing items and
// tasks are added, changed lines are applied to the items not done, and what the order no longer asks
// for is cancelled unless work started on it. Syncing again changes nothing.
func (s *Service) Sync(ctx context.Context, p project.Project) (Synced, error) {
	if p.OrderID == "" {
		return Synced{}, problem.Conflict("no_order", "the project was not made from an order")
	}
	if err := s.importPending(ctx, p.ID); err != nil {
		return Synced{}, err
	}
	before, plan, err := s.plan(ctx, p, s.Sales)
	if err != nil {
		return Synced{}, err
	}
	switch plan.Status {
	case orderDraft:
		return Synced{}, problem.Conflict("order_not_confirmed", "only confirmed orders can be produced")
	case orderClosed, orderCancelled:
		return Synced{}, orderLocked()
	}
	var res Synced
	err = s.transact(ctx, p.ID, func(ctx context.Context, c *change) (docstore.Effects, error) {
		if plan.Revision < c.state.SyncedRevision {
			return docstore.Effects{}, problem.Conflict("concurrent_modification", "the order changed meanwhile, retry")
		}
		if err := c.loadAll(ctx); err != nil {
			return docstore.Effects{}, err
		}
		designs, err := s.Designs(ctx, p.ID)
		if err != nil {
			return docstore.Effects{}, err
		}
		y := newSyncer(c, designs)
		if err := y.run(plan.Lines); err != nil {
			return docstore.Effects{}, err
		}
		res, c.publish = y.res, true
		return s.projectEffect(ctx, "projects.item.synced", "projects.production.sync", c.state, res.Created),
			s.saveOrder(ctx, c, before, plan, true)
	})
	return res, err
}

// plan reads the plan of the order of p, and the state of its production just before. The first time,
// the order is read once more beforehand: nothing follows an order that sales refuses to show.
func (s *Service) plan(ctx context.Context, p project.Project, sales Sales) (State, Plan, error) {
	st, found, err := s.findState(ctx, p)
	if err != nil {
		return st, Plan{}, err
	}
	if !found {
		if plan, err := readPlan(ctx, p, sales); err != nil {
			return st, plan, err
		}
		if st, err = s.ensureState(ctx, p); err != nil {
			return st, Plan{}, err
		}
	}
	plan, err := readPlan(ctx, p, sales)
	return st, plan, err
}

func readPlan(ctx context.Context, p project.Project, sales Sales) (Plan, error) {
	plan, err := sales.Plan(ctx, p.OrderID)
	if err != nil {
		return plan, err
	}
	if plan.OrderID != p.OrderID || plan.SiteID != p.SiteID {
		return plan, problem.Conflict("order_mismatch", "the order belongs to another site")
	}
	for i, l := range plan.Lines {
		plan.Lines[i] = l.normalize()
	}
	return plan, nil
}

// saveOrder stores the order and lines of a plan. The status brought by an event received since the
// plan was asked is more recent and stays, and so does a higher revision. The project stays outdated
// unless its items follow the plan.
func (s *Service) saveOrder(ctx context.Context, c *change, before State, plan Plan, follows bool) error {
	o := plan.Order()
	if at := c.state.OrderEventAt; at != nil && (before.OrderEventAt == nil || at.After(*before.OrderEventAt)) {
		o.Status = c.state.Order.Status
	}
	o.Revision = max(o.Revision, c.state.Order.Revision)
	lines := plan.Lines
	if lines == nil {
		lines = []Line{}
	}
	set := bson.D{{Key: "order", Value: o}, {Key: "lines", Value: lines}}
	if follows {
		set = append(set, bson.E{Key: "synced_revision", Value: plan.Revision}, bson.E{Key: "synced_at", Value: c.now})
	}
	_, err := s.Store.Production.UpdateOne(ctx, mongox.ByID(c.state.ID), store.By("$set", set))
	return store.Unavailable(err)
}

package production

import (
	"context"
	"slices"
	"strings"

	"github.com/Atelier-Epita/intranet/pkg/docstore"
	"github.com/Atelier-Epita/intranet/pkg/ids"
	"github.com/Atelier-Epita/intranet/pkg/mongox"
	"github.com/Atelier-Epita/intranet/pkg/principal"
	"github.com/Atelier-Epita/intranet/pkg/problem"
	"github.com/Atelier-Epita/intranet/services/sales/internal/catalog"
	"github.com/Atelier-Epita/intranet/services/sales/internal/order"
	"github.com/Atelier-Epita/intranet/services/sales/internal/store"
)

// products loads the catalogue products of the order lines (deleted ones included).
func (s *Service) products(ctx context.Context, o order.Order) (map[string]catalog.Product, error) {
	var list []string
	for _, l := range o.Lines {
		if l.ProductID != "" {
			list = append(list, l.ProductID)
		}
	}
	out := map[string]catalog.Product{}
	if len(list) == 0 {
		return out, nil
	}
	ps, err := store.Find[catalog.Product](ctx, mongox.Primary(s.Store.Products), store.By("_id", store.In(list)))
	for _, p := range ps {
		out[p.ID] = p
	}
	return out, err
}

// existing counts what the order already has in production.
func (s *Service) existing(ctx context.Context, orderID string) (Existing, []Item, []Task, error) {
	items, err := s.itemsBy(ctx, "order_id", orderID)
	if err != nil {
		return Existing{}, nil, nil, err
	}
	tasks, err := s.tasksBy(ctx, "order_id", orderID)
	if err != nil {
		return Existing{}, nil, nil, err
	}
	have := Existing{Units: map[string]int{}, OrderTasks: map[string]bool{}, Total: len(items)}
	for _, it := range items {
		if it.Kind == KindUnit && it.ReplacesID == "" && it.Status != ItemCancelled {
			have.Units[it.LineID]++
		}
	}
	for _, t := range tasks {
		if t.ItemID == "" {
			have.OrderTasks[OrderTaskKey(t.ProductID, t.Name)] = true
		}
	}
	return have, items, tasks, nil
}

// CreateProject creates the project of a confirmed order (in the caller's name) and the production
// items and tasks of its lines. A confirmed order moves to in_production.
func (s *Service) CreateProject(ctx context.Context, o order.Order) (order.Order, error) {
	switch {
	case o.ProjectID != "":
		return o, problem.Conflict("project_exists", "the order already has a project")
	case !o.CanProduce():
		return o, problem.Conflict("order_not_confirmed", "only confirmed orders can be produced")
	}
	products, err := s.products(ctx, o)
	if err != nil {
		return o, err
	}
	// Plan before creating the project, so that an invalid order leaves nothing behind.
	if _, err := Build(o, "", products, Existing{}, ids.New, s.newCode, "", s.Clock.Now()); err != nil {
		return o, err
	}
	pid, err := s.Projects.Create(ctx, ProjectInput{Name: o.Title(200), SiteID: o.SiteID, CustomerID: o.CustomerID,
		OrderID: o.ID, Description: "Projet créé depuis la commande " + o.Number})
	if err != nil {
		return o, err
	}
	var out order.Order
	err = withNewCodes(func() (err error) {
		out, err = s.createItems(ctx, o, pid, products)
		return err
	})
	if err != nil {
		// Do not leave a project without items behind; the removal is best effort.
		_ = s.Projects.Delete(ctx, pid)
		return o, err
	}
	return out, nil
}

func (s *Service) createItems(ctx context.Context, o order.Order, projectID string, products map[string]catalog.Product) (order.Order, error) {
	actor := principal.FromContext(ctx).ID
	plan, err := Build(o, projectID, products, Existing{}, ids.New, s.newCode, actor, s.Clock.Now())
	if err != nil {
		return o, err
	}
	o.ProjectID = projectID
	if o.Status == order.StatusConfirmed {
		o.Status = order.StatusInProduction
	}
	o.Version++
	evs := make([]Event, len(plan.Items))
	for i, it := range plan.Items {
		evs[i] = s.event(ctx, o.ID, it.ID, "", ActCreated, map[string]string{"code": it.Code})
	}
	err = s.Store.Write(ctx, "item", func(ctx context.Context) (docstore.Effects, error) {
		if err := s.Orders.Persist(ctx, &o); err != nil {
			return docstore.Effects{}, err
		}
		eff := s.Store.Effect(ctx, docstore.Event{Type: "sales.order.project_created", Subject: o.ID, Site: o.SiteID, Data: o.EventData()},
			"sales.order.create_project", o.ARN().String())
		eff.Events = append(eff.Events, docstore.Event{Type: "sales.item.created", Subject: o.ID, Site: o.SiteID,
			Data: Data{OrderID: o.ID, SiteID: o.SiteID, ProjectID: projectID, Count: len(plan.Items)}})
		return eff, s.insert(ctx, plan.Items, plan.Tasks, evs)
	})
	return o, err
}

// Synced is the outcome of a sync: what was added and what could not be removed.
type Synced struct {
	Created   int `json:"created"`
	Tasks     int `json:"tasks"`
	Cancelled int `json:"cancelled"`
	// Kept counts the surplus units that already have work done on them and stay.
	Kept int `json:"kept"`
}

// Sync aligns the production items with the lines of the order after an amendment: new units get
// items and tasks, surplus units without any work are cancelled, started ones are kept and counted.
func (s *Service) Sync(ctx context.Context, o order.Order) (Synced, error) {
	if o.ProjectID == "" {
		return Synced{}, problem.Conflict("no_project", "the order has no project yet")
	}
	if !o.Editable() {
		return Synced{}, problem.Conflict("order_locked", "closed or cancelled orders cannot change")
	}
	products, err := s.products(ctx, o)
	if err != nil {
		return Synced{}, err
	}
	var res Synced
	err = withNewCodes(func() (err error) {
		res, err = s.syncOnce(ctx, o, products)
		return err
	})
	return res, err
}

func (s *Service) syncOnce(ctx context.Context, o order.Order, products map[string]catalog.Product) (Synced, error) {
	have, items, tasks, err := s.existing(ctx, o.ID)
	if err != nil {
		return Synced{}, err
	}
	actor := principal.FromContext(ctx).ID
	plan, err := Build(o, o.ProjectID, products, have, ids.New, s.newCode, actor, s.Clock.Now())
	if err != nil {
		return Synced{}, err
	}
	if err := s.inherit(ctx, o.ID, plan.Items); err != nil {
		return Synced{}, err
	}
	res := Synced{Created: len(plan.Items), Tasks: len(plan.Tasks)}
	cancel := s.surplus(items, tasks, plan.Surplus, &res)
	res.Cancelled = len(cancel)
	if res.Created == 0 && res.Tasks == 0 && len(cancel) == 0 {
		return res, nil
	}
	evs := make([]Event, 0, len(plan.Items)+len(cancel))
	for _, it := range plan.Items {
		evs = append(evs, s.event(ctx, o.ID, it.ID, "", ActCreated, map[string]string{"code": it.Code}))
	}
	for i := range cancel {
		cancel[i].Status, cancel[i].UpdatedAt = ItemCancelled, s.Clock.Now()
		cancel[i].Version++
		evs = append(evs, s.event(ctx, o.ID, cancel[i].ID, "", ActCancelled, map[string]string{"reason": "quantity"}))
	}
	err = s.Store.Write(ctx, "item", func(ctx context.Context) (docstore.Effects, error) {
		for _, it := range cancel {
			if err := store.Put(ctx, s.Store.Items, it.ID, it.Version, it); err != nil {
				return docstore.Effects{}, err
			}
		}
		return s.Store.Effect(ctx, docstore.Event{Type: "sales.item.synced", Subject: o.ID, Site: o.SiteID,
			Data: Data{OrderID: o.ID, SiteID: o.SiteID, ProjectID: o.ProjectID, Count: res.Created}},
			"sales.order.sync_items", o.ARN().String()), s.insert(ctx, plan.Items, plan.Tasks, evs)
	})
	return res, err
}

// surplus picks the units to cancel: the last ones of each line, only when no task started.
func (s *Service) surplus(items []Item, tasks []Task, surplus map[string]int, res *Synced) []Item {
	started := map[string]bool{}
	for _, t := range tasks {
		if t.ItemID != "" && t.Status != TaskTodo {
			started[t.ItemID] = true
		}
	}
	var out []Item
	for line, n := range surplus {
		units := slices.DeleteFunc(slices.Clone(items), func(it Item) bool {
			return it.LineID != line || it.Kind != KindUnit || it.ReplacesID != "" || it.Status == ItemCancelled
		})
		slices.SortFunc(units, func(a, b Item) int { return strings.Compare(b.ID, a.ID) })
		for _, it := range units[:min(n, len(units))] {
			if started[it.ID] || it.Status != ItemTodo {
				res.Kept++
			} else {
				out = append(out, it)
			}
		}
	}
	return out
}

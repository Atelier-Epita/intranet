package production

import (
	"context"
	"slices"
	"strings"

	"go.mongodb.org/mongo-driver/v2/bson"

	"github.com/Atelier-Epita/intranet/pkg/ids"
	"github.com/Atelier-Epita/intranet/pkg/principal"
	"github.com/Atelier-Epita/intranet/pkg/problem"
	"github.com/Atelier-Epita/intranet/services/sales/internal/catalog"
	"github.com/Atelier-Epita/intranet/services/sales/internal/order"
	"github.com/Atelier-Epita/intranet/services/sales/internal/store"
)

// codeRetries bounds the attempts after a code collision (40 random bits make one very unlikely).
const codeRetries = 3

// products loads the catalogue products of the order lines (deleted ones included).
func (s *Service) products(ctx context.Context, o order.Order) (map[string]catalog.Product, error) {
	out := map[string]catalog.Product{}
	for _, l := range o.Lines {
		if l.ProductID == "" || out[l.ProductID].ID != "" {
			continue
		}
		p, err := s.Catalog.LoadProduct(ctx, l.ProductID)
		if problem.From(err).Status == 404 {
			p, err = s.Catalog.LoadDeletedProduct(ctx, l.ProductID)
		}
		switch {
		case problem.From(err).Status == 404:
			continue
		case err != nil:
			return nil, err
		}
		out[p.ID] = p
	}
	return out, nil
}

// existing counts what the order already has in production.
func (s *Service) existing(ctx context.Context, orderID string) (Existing, []Item, []Task, error) {
	items, err := store.Find[Item](ctx, s.Store.Items, bson.D{{Key: "order_id", Value: orderID}})
	if err != nil {
		return Existing{}, nil, nil, store.Unavailable(err)
	}
	tasks, err := store.Find[Task](ctx, s.Store.Tasks, bson.D{{Key: "order_id", Value: orderID}})
	if err != nil {
		return Existing{}, nil, nil, store.Unavailable(err)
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

func projectName(o order.Order) string {
	n := "Commande " + o.Number
	if o.Subject != "" {
		n += " — " + o.Subject
	}
	if r := []rune(n); len(r) > MaxName {
		n = string(r[:MaxName])
	}
	return n
}

// CreateProject creates the project of a confirmed order (in the caller's name) and the production
// items and tasks of its lines. A confirmed order moves to in_production.
func (s *Service) CreateProject(ctx context.Context, o order.Order) (order.Order, error) {
	switch {
	case o.ProjectID != "":
		return o, problem.Conflict("project_exists", "the order already has a project")
	case o.Status != order.StatusConfirmed && o.Status != order.StatusInProduction && o.Status != order.StatusReady:
		return o, problem.Conflict("order_not_confirmed", "only confirmed orders can be produced")
	}
	products, err := s.products(ctx, o)
	if err != nil {
		return o, err
	}
	// Plan before creating the project, so that an invalid order leaves nothing behind.
	if _, err := Build(o, "", products, Existing{}, ids.New, s.newCode, "", s.now()); err != nil {
		return o, err
	}
	pid, err := s.Projects.Create(ctx, ProjectInput{Name: projectName(o), SiteID: o.SiteID, CustomerID: o.CustomerID,
		OrderID: o.ID, Description: "Projet créé depuis la commande " + o.Number})
	if err != nil {
		return o, err
	}
	var out order.Order
	for attempt := 0; ; attempt++ {
		out, err = s.createItems(ctx, o, pid, products)
		if err != nil && problem.From(err).Code == "item_exists" && attempt < codeRetries {
			continue
		}
		break
	}
	if err != nil {
		// Do not leave a project without items behind; the removal is best effort.
		_ = s.Projects.Delete(ctx, pid)
		return o, err
	}
	return out, nil
}

func (s *Service) createItems(ctx context.Context, o order.Order, projectID string, products map[string]catalog.Product) (order.Order, error) {
	actor := principal.FromContext(ctx).ID
	plan, err := Build(o, projectID, products, Existing{}, ids.New, s.newCode, actor, s.now())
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
	err = s.write(ctx, "item", func(ctx context.Context) (store.Effects, error) {
		if err := s.Orders.Persist(ctx, &o); err != nil {
			return store.Effects{}, err
		}
		if err := s.insertItems(ctx, plan.Items, plan.Tasks); err != nil {
			return store.Effects{}, err
		}
		if err := s.insertEvents(ctx, evs); err != nil {
			return store.Effects{}, err
		}
		return store.Effects{
			Events: []store.Event{
				{Type: "sales.order.project_created", Subject: o.ID, Site: o.SiteID, Data: o.EventData()},
				{Type: "sales.item.created", Subject: o.ID, Site: o.SiteID, Data: Data{OrderID: o.ID, SiteID: o.SiteID,
					ProjectID: projectID, Count: len(plan.Items)}},
			},
			Audit: audits(ctx, "sales.order.create_project", o.ARN().String()),
		}, nil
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
	for attempt := 0; ; attempt++ {
		res, err = s.syncOnce(ctx, o, products)
		if err != nil && problem.From(err).Code == "item_exists" && attempt < codeRetries {
			continue
		}
		return res, err
	}
}

func (s *Service) syncOnce(ctx context.Context, o order.Order, products map[string]catalog.Product) (Synced, error) {
	have, items, tasks, err := s.existing(ctx, o.ID)
	if err != nil {
		return Synced{}, err
	}
	actor := principal.FromContext(ctx).ID
	plan, err := Build(o, o.ProjectID, products, have, ids.New, s.newCode, actor, s.now())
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
		cancel[i].Status, cancel[i].UpdatedAt = ItemCancelled, s.now()
		cancel[i].Version++
		evs = append(evs, s.event(ctx, o.ID, cancel[i].ID, "", ActCancelled, map[string]string{"reason": "quantity"}))
	}
	err = s.write(ctx, "item", func(ctx context.Context) (store.Effects, error) {
		for _, it := range cancel {
			if err := store.Put(ctx, s.Store.Items, it.ID, it.Version, it); err != nil {
				return store.Effects{}, err
			}
		}
		if err := s.insertItems(ctx, plan.Items, plan.Tasks); err != nil {
			return store.Effects{}, err
		}
		if err := s.insertEvents(ctx, evs); err != nil {
			return store.Effects{}, err
		}
		return store.Effects{
			Events: []store.Event{{Type: "sales.item.synced", Subject: o.ID, Site: o.SiteID, Data: Data{OrderID: o.ID,
				SiteID: o.SiteID, ProjectID: o.ProjectID, Count: res.Created}}},
			Audit: audits(ctx, "sales.order.sync_items", o.ARN().String()),
		}, nil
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
		for _, it := range units {
			if n == 0 {
				break
			}
			switch {
			case started[it.ID] || it.Status != ItemTodo:
				res.Kept++
				n--
			default:
				out = append(out, it)
				n--
			}
		}
	}
	return out
}

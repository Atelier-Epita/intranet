package production

import (
	"context"

	"go.mongodb.org/mongo-driver/v2/bson"
	"go.mongodb.org/mongo-driver/v2/mongo/options"

	"github.com/Atelier-Epita/intranet/pkg/authzclient"
	"github.com/Atelier-Epita/intranet/services/sales/internal/store"
)

// View is an item with its tasks and, for a group, its children.
type View struct {
	Item
	Tasks    []Task `json:"tasks"`
	Children []View `json:"children,omitempty"`
}

// ItemFilter narrows an item list.
type ItemFilter struct {
	Scope     authzclient.Scope
	OrderID   string
	ProjectID string
	LineID    string
	Status    string
	Kind      string
	// ParentID lists the children of a group; Roots keeps the items that are in no group.
	ParentID string
	Roots    bool
}

// unset matches the documents without the field key.
func unset(key string) bson.E { return bson.E{Key: key, Value: store.By("$exists", false)} }

func (f ItemFilter) filter() bson.D {
	d := store.Where("order_id", f.OrderID, "project_id", f.ProjectID, "line_id", f.LineID, "status", f.Status, "kind", f.Kind,
		"parent_id", f.ParentID)
	if f.Roots {
		d = append(d, unset("parent_id"))
	}
	return store.InScope(d, f.Scope, true)
}

// Items returns a page of items within the scope in ULID order, with their tasks.
func (s *Service) Items(ctx context.Context, f ItemFilter, after string, limit int) ([]View, error) {
	items, err := store.Page[Item](ctx, s.Store.Items, f.filter(), after, limit)
	if err != nil {
		return nil, err
	}
	return s.views(ctx, items)
}

// views attaches the tasks to items.
func (s *Service) views(ctx context.Context, items []Item) ([]View, error) {
	out := make([]View, len(items))
	if len(items) == 0 {
		return out, nil
	}
	list := make([]string, len(items))
	for i, it := range items {
		list[i] = it.ID
	}
	tasks, err := store.Find[Task](ctx, s.Store.Tasks, store.By("item_id", store.In(list)),
		options.Find().SetSort(bson.D{{Key: "position", Value: 1}, {Key: "_id", Value: 1}}))
	if err != nil {
		return nil, err
	}
	by := map[string][]Task{}
	for _, t := range tasks {
		by[t.ItemID] = append(by[t.ItemID], t)
	}
	for i, it := range items {
		out[i] = View{Item: it, Tasks: append([]Task{}, by[it.ID]...)}
	}
	return out, nil
}

// Detail returns an item with its tasks and children.
func (s *Service) Detail(ctx context.Context, it Item) (View, error) {
	vs, err := s.views(ctx, []Item{it})
	if err != nil {
		return View{}, err
	}
	v := vs[0]
	if it.Kind == KindGroup {
		kids, err := store.Find[Item](ctx, s.Store.Items, store.By("parent_id", it.ID),
			options.Find().SetSort(store.By("_id", 1)).SetLimit(1000))
		if err != nil {
			return v, err
		}
		if v.Children, err = s.views(ctx, kids); err != nil {
			return v, err
		}
	}
	return v, nil
}

// TaskFilter narrows a task list.
type TaskFilter struct {
	Scope    authzclient.Scope
	OrderID  string
	ItemID   string
	Status   string
	Assignee string
	// OrderLevel keeps the tasks of the whole order (no item).
	OrderLevel bool
}

// Tasks returns a page of tasks within the scope in ULID order.
func (s *Service) Tasks(ctx context.Context, f TaskFilter, after string, limit int) ([]Task, error) {
	d := store.Where("order_id", f.OrderID, "item_id", f.ItemID, "status", f.Status, "assignee_id", f.Assignee)
	if f.OrderLevel {
		d = append(d, unset("item_id"))
	}
	return store.Page[Task](ctx, s.Store.Tasks, store.InScope(d, f.Scope, true), after, limit)
}

// History returns the latest history entries of an item (and its tasks), newest first.
func (s *Service) History(ctx context.Context, it Item) ([]Event, error) {
	return store.Find[Event](ctx, s.Store.ItemEvents, store.By("item_id", it.ID),
		options.Find().SetSort(store.By("_id", -1)).SetLimit(200))
}

// Progress computes the production progress of an order or a project (one of the two is set).
func (s *Service) Progress(ctx context.Context, sc authzclient.Scope, orderID, projectID string) (Progress, error) {
	f := store.InScope(store.Where("order_id", orderID, "project_id", projectID), sc, true)
	items, err := store.Find[Item](ctx, s.Store.Items, f, options.Find().SetLimit(MaxItemsPerOrder*2))
	if err != nil {
		return Progress{}, err
	}
	tasks, err := store.Find[Task](ctx, s.Store.Tasks, f, options.Find().SetLimit(MaxItemsPerOrder*20))
	return Summarize(items, tasks), err
}

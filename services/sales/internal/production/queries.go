package production

import (
	"context"
	"slices"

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

// ScopeFilter restricts a query on site-owned documents to the scope (nil when unrestricted).
func ScopeFilter(sc authzclient.Scope) bson.D { return scopeFilter(sc) }

func scopeFilter(sc authzclient.Scope) bson.D {
	if sc.All {
		return nil
	}
	or := bson.A{}
	if len(sc.Sites) > 0 {
		or = append(or, bson.D{{Key: "site_id", Value: bson.D{{Key: "$in", Value: sc.Sites}}}})
	}
	if len(sc.Projects) > 0 {
		or = append(or, bson.D{{Key: "project_id", Value: bson.D{{Key: "$in", Value: sc.Projects}}}})
	}
	if len(sc.IDs) > 0 {
		or = append(or, bson.D{{Key: "_id", Value: bson.D{{Key: "$in", Value: sc.IDs}}}})
	}
	if len(or) == 0 {
		return bson.D{{Key: "_id", Value: bson.D{{Key: "$in", Value: bson.A{}}}}}
	}
	return bson.D{{Key: "$or", Value: or}}
}

func (f ItemFilter) filter() bson.D {
	d := bson.D{}
	for _, kv := range [][2]string{{"order_id", f.OrderID}, {"project_id", f.ProjectID}, {"line_id", f.LineID},
		{"status", f.Status}, {"kind", f.Kind}, {"parent_id", f.ParentID}} {
		if kv[1] != "" {
			d = append(d, bson.E{Key: kv[0], Value: kv[1]})
		}
	}
	if f.Roots {
		d = append(d, bson.E{Key: "parent_id", Value: bson.D{{Key: "$exists", Value: false}}})
	}
	if sc := scopeFilter(f.Scope); sc != nil {
		d = bson.D{{Key: "$and", Value: bson.A{d, sc}}}
	}
	return d
}

// Items returns a page of items within the scope in ULID order, with their tasks.
func (s *Service) Items(ctx context.Context, f ItemFilter, after string, limit int) ([]View, error) {
	items, err := store.Page[Item](ctx, s.Store.Items, f.filter(), after, limit)
	if err != nil {
		return nil, store.Unavailable(err)
	}
	return s.views(ctx, items)
}

// views attaches the tasks to items.
func (s *Service) views(ctx context.Context, items []Item) ([]View, error) {
	out := make([]View, len(items))
	if len(items) == 0 {
		return out, nil
	}
	idList := make([]string, len(items))
	for i, it := range items {
		idList[i] = it.ID
	}
	tasks, err := store.Find[Task](ctx, s.Store.Tasks, bson.D{{Key: "item_id", Value: bson.D{{Key: "$in", Value: idList}}}},
		options.Find().SetSort(bson.D{{Key: "position", Value: 1}, {Key: "_id", Value: 1}}))
	if err != nil {
		return nil, store.Unavailable(err)
	}
	by := map[string][]Task{}
	for _, t := range tasks {
		by[t.ItemID] = append(by[t.ItemID], t)
	}
	for i, it := range items {
		out[i] = View{Item: it, Tasks: by[it.ID]}
		if out[i].Tasks == nil {
			out[i].Tasks = []Task{}
		}
	}
	return out, nil
}

// Scanned returns the item with a code, its tasks and, for a group, its children with theirs.
func (s *Service) Scanned(ctx context.Context, code string) (View, error) {
	it, err := s.ByCode(ctx, code)
	if err != nil {
		return View{}, err
	}
	return s.Detail(ctx, it)
}

// Detail returns an item with its tasks and children.
func (s *Service) Detail(ctx context.Context, it Item) (View, error) {
	vs, err := s.views(ctx, []Item{it})
	if err != nil {
		return View{}, err
	}
	v := vs[0]
	if it.Kind == KindGroup {
		kids, err := store.Find[Item](ctx, s.Store.Items, bson.D{{Key: "parent_id", Value: it.ID}},
			options.Find().SetSort(bson.D{{Key: "_id", Value: 1}}).SetLimit(MaxGroupSize*5))
		if err != nil {
			return v, store.Unavailable(err)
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
	d := bson.D{}
	for _, kv := range [][2]string{{"order_id", f.OrderID}, {"item_id", f.ItemID}, {"status", f.Status}, {"assignee_id", f.Assignee}} {
		if kv[1] != "" {
			d = append(d, bson.E{Key: kv[0], Value: kv[1]})
		}
	}
	if f.OrderLevel {
		d = append(d, bson.E{Key: "item_id", Value: bson.D{{Key: "$exists", Value: false}}})
	}
	if sc := scopeFilter(f.Scope); sc != nil {
		d = bson.D{{Key: "$and", Value: bson.A{d, sc}}}
	}
	ts, err := store.Page[Task](ctx, s.Store.Tasks, d, after, limit)
	if err != nil {
		return nil, store.Unavailable(err)
	}
	return ts, nil
}

// History returns the latest history entries of an item (and its tasks), newest first.
func (s *Service) History(ctx context.Context, it Item) ([]Event, error) {
	evs, err := store.Find[Event](ctx, s.Store.ItemEvents, bson.D{{Key: "item_id", Value: it.ID}},
		options.Find().SetSort(bson.D{{Key: "_id", Value: -1}}).SetLimit(200))
	if err != nil {
		return nil, store.Unavailable(err)
	}
	return evs, nil
}

// Progress computes the production progress of the items and tasks matching the filter
// (cancelled items are ignored).
func (s *Service) Progress(ctx context.Context, f ItemFilter) (Progress, error) {
	items, err := store.Find[Item](ctx, s.Store.Items, f.filter(), options.Find().SetLimit(MaxItemsPerOrder*2))
	if err != nil {
		return Progress{}, store.Unavailable(err)
	}
	td := bson.D{}
	if f.OrderID != "" {
		td = append(td, bson.E{Key: "order_id", Value: f.OrderID})
	}
	if f.ProjectID != "" {
		td = append(td, bson.E{Key: "project_id", Value: f.ProjectID})
	}
	if sc := scopeFilter(f.Scope); sc != nil {
		td = bson.D{{Key: "$and", Value: bson.A{td, sc}}}
	}
	tasks, err := store.Find[Task](ctx, s.Store.Tasks, td, options.Find().SetLimit(MaxItemsPerOrder*20))
	if err != nil {
		return Progress{}, store.Unavailable(err)
	}
	live := slices.DeleteFunc(items, func(it Item) bool { return it.Status == ItemCancelled })
	return Summarize(live, tasks), nil
}

package production

import (
	"context"

	"go.mongodb.org/mongo-driver/v2/bson"
	"go.mongodb.org/mongo-driver/v2/mongo/options"

	"github.com/Atelier-Epita/intranet/pkg/text"
	"github.com/Atelier-Epita/intranet/services/projects/internal/store"
)

// View is an item with its tasks, the options applied to it and, for a group, its units.
type View struct {
	Item
	Tasks    []Task `json:"tasks"`
	Options  []View `json:"options"`
	Children []View `json:"children,omitempty"`
}

// ItemFilter narrows the item list of a project.
type ItemFilter struct {
	ProjectID string
	LineID    string
	// Status is compared with the own status of the items.
	Status string
	Kind   string
	// HostID lists the options applied to an item, ParentID the units of a group; Roots keeps the
	// items that are neither.
	HostID   string
	ParentID string
	Roots    bool
	// Query searches names, codes, attributes, notes and personalised texts. With Roots it also finds
	// the items holding a matching option or unit.
	Query string
}

func (s *Service) itemFilter(ctx context.Context, f ItemFilter) (bson.D, error) {
	d := store.Where("project_id", f.ProjectID, "line_id", f.LineID, "status", f.Status, "kind", f.Kind,
		"host_id", f.HostID, "parent_id", f.ParentID)
	if f.Roots {
		d = append(d, store.Unset("parent_id"), store.Unset("host_id"))
	}
	if f.Query == "" {
		return d, nil
	}
	match := bson.D{{Key: "project_id", Value: f.ProjectID}}
	if IsCode(f.Query) {
		match = append(match, bson.E{Key: "code", Value: NormalizeCode(f.Query)})
	} else if m := text.Match(f.Query); m != nil {
		match = append(match, bson.E{Key: "search_terms", Value: m})
	}
	if !f.Roots {
		return append(d, match[1:]...), nil
	}
	roots, err := s.rootsOf(ctx, match)
	return append(d, bson.E{Key: "_id", Value: bson.D{{Key: "$in", Value: roots}}}), err
}

// rootsOf returns the items matching filter with the units and groups holding them.
func (s *Service) rootsOf(ctx context.Context, filter bson.D) ([]string, error) {
	fields := options.Find().SetProjection(bson.D{{Key: "unit_id", Value: 1}, {Key: "parent_id", Value: 1}})
	found, err := store.Find[Item](ctx, s.Store.Items, filter, fields)
	if err != nil {
		return nil, err
	}
	out, units := []string{}, []string{}
	for _, it := range found {
		out = append(out, it.ID)
		if it.UnitID != "" {
			units = append(units, it.UnitID)
		}
		if it.ParentID != "" {
			out = append(out, it.ParentID)
		}
	}
	if len(units) == 0 {
		return out, nil
	}
	hosts, err := store.Find[Item](ctx, s.Store.Items, store.By("_id", store.In(units)), fields)
	for _, it := range hosts {
		out = append(out, it.ID)
		if it.ParentID != "" {
			out = append(out, it.ParentID)
		}
	}
	return out, err
}

// Items returns a page of items in ULID order.
func (s *Service) Items(ctx context.Context, f ItemFilter, after string, limit int) ([]View, error) {
	filter, err := s.itemFilter(ctx, f)
	if err != nil {
		return nil, err
	}
	if after != "" { // the filter may already hold _id
		filter = bson.D{{Key: "$and", Value: bson.A{filter, store.By("_id", store.By("$gt", after))}}}
	}
	items, err := store.Find[Item](ctx, s.Store.Items, filter, byID().SetLimit(int64(limit)))
	if err != nil {
		return nil, err
	}
	return s.views(ctx, items)
}

// Detail returns an item with its tasks, options and units.
func (s *Service) Detail(ctx context.Context, it Item) (View, error) {
	vs, err := s.views(ctx, []Item{it})
	if err != nil {
		return View{}, err
	}
	return vs[0], nil
}

// views attaches to items their tasks, their options and, for groups, their units.
func (s *Service) views(ctx context.Context, items []Item) ([]View, error) {
	var groups []string
	for _, it := range items {
		if it.Kind == KindGroup {
			groups = append(groups, it.ID)
		}
	}
	all := items
	members := map[string][]Item{}
	if len(groups) > 0 {
		kids, err := store.Find[Item](ctx, s.Store.Items, store.By("parent_id", store.In(groups)), byID())
		if err != nil {
			return nil, err
		}
		for _, k := range kids {
			members[k.ParentID] = append(members[k.ParentID], k)
		}
		all = append(append([]Item{}, items...), kids...)
	}
	var units, list []string
	for _, it := range all {
		list = append(list, it.ID)
		switch {
		case it.UnitID != "":
			units = append(units, it.UnitID)
		case it.Kind != KindGroup:
			units = append(units, it.ID)
		}
	}
	applied := map[string][]Item{}
	if len(units) > 0 {
		opts, err := store.Find[Item](ctx, s.Store.Items, store.By("unit_id", store.In(units)), byID())
		if err != nil {
			return nil, err
		}
		for _, o := range opts {
			applied[o.HostID] = append(applied[o.HostID], o)
			list = append(list, o.ID)
		}
	}
	tasks, err := s.tasksOf(ctx, list)
	if err != nil {
		return nil, err
	}
	var view func(it Item) View
	view = func(it Item) View {
		v := View{Item: it, Tasks: append([]Task{}, tasks[it.ID]...), Options: []View{}}
		for _, o := range applied[it.ID] {
			v.Options = append(v.Options, view(o))
		}
		for _, k := range members[it.ID] {
			v.Children = append(v.Children, view(k))
		}
		return v
	}
	out := make([]View, len(items))
	for i, it := range items {
		out[i] = view(it)
	}
	return out, nil
}

func (s *Service) tasksOf(ctx context.Context, items []string) (map[string][]Task, error) {
	out := map[string][]Task{}
	if len(items) == 0 {
		return out, nil
	}
	tasks, err := store.Find[Task](ctx, s.Store.Tasks, store.By("item_id", store.In(items)),
		options.Find().SetSort(bson.D{{Key: "position", Value: 1}, {Key: "_id", Value: 1}}))
	for _, t := range tasks {
		out[t.ItemID] = append(out[t.ItemID], t)
	}
	return out, err
}

// TaskFilter narrows the task list of a project.
type TaskFilter struct {
	ProjectID string
	// ItemID also lists the tasks of a failed or cancelled item, otherwise left out.
	ItemID   string
	Status   string
	Assignee string
	// OrderLevel keeps the tasks of the whole order (no item).
	OrderLevel bool
}

// Tasks returns a page of tasks in ULID order.
func (s *Service) Tasks(ctx context.Context, f TaskFilter, after string, limit int) ([]Task, error) {
	d := store.Where("project_id", f.ProjectID, "item_id", f.ItemID, "status", f.Status, "assignee_id", f.Assignee)
	if f.ItemID == "" {
		d = append(d, bson.E{Key: "closed", Value: store.By("$ne", true)})
	}
	if f.OrderLevel {
		d = append(d, store.Unset("item_id"))
	}
	return store.Page[Task](ctx, s.Store.Tasks, d, after, limit)
}

// History returns the latest history entries of an item (and its tasks), newest first.
func (s *Service) History(ctx context.Context, it Item) ([]Event, error) {
	return store.Find[Event](ctx, s.Store.ItemEvents, store.By("item_id", it.ID),
		options.Find().SetSort(store.By("_id", -1)).SetLimit(200))
}

package production

import (
	"context"
	"slices"
	"strconv"
	"strings"

	"github.com/Atelier-Epita/intranet/pkg/docstore"
	"github.com/Atelier-Epita/intranet/pkg/ids"
	"github.com/Atelier-Epita/intranet/pkg/mongox"
	"github.com/Atelier-Epita/intranet/pkg/principal"
	"github.com/Atelier-Epita/intranet/pkg/problem"
	"github.com/Atelier-Epita/intranet/services/sales/internal/order"
	"github.com/Atelier-Epita/intranet/services/sales/internal/store"
)

// GroupInput groups units under one parent item (a box or batch with a single barcode).
type GroupInput struct {
	Name    string   `json:"name" binding:"required,max=200"`
	ItemIDs []string `json:"item_ids" binding:"required,min=1,max=200"`
}

// Group creates a parent item carrying its own code and tasks for the given units of an order.
// The units must be live, ungrouped units of the order of the group.
func (s *Service) Group(ctx context.Context, orderID string, in GroupInput) (Item, error) {
	in.Name = strings.TrimSpace(in.Name)
	f := map[string]string{}
	if in.Name == "" {
		f["name"] = "required"
	}
	unique := slices.Compact(slices.Sorted(slices.Values(in.ItemIDs)))
	if len(unique) == 0 || len(unique) != len(in.ItemIDs) || slices.ContainsFunc(unique, func(id string) bool { return !ids.Valid(id) }) {
		f["item_ids"] = "invalid"
	}
	if err := problem.Invalid(f); err != nil {
		return Item{}, err
	}
	o, err := s.editable(ctx, orderID)
	if err != nil {
		return Item{}, err
	}
	if o.ProjectID == "" {
		return Item{}, problem.Conflict("no_project", "the order has no project yet")
	}
	var group Item
	err = withNewCodes(func() (err error) {
		group, err = s.groupOnce(ctx, o, in)
		return err
	})
	return group, err
}

func (s *Service) groupOnce(ctx context.Context, o order.Order, in GroupInput) (Item, error) {
	var group Item
	err := s.Store.Write(ctx, "item", func(ctx context.Context) (docstore.Effects, error) {
		kids, err := store.Find[Item](ctx, s.Store.Items, store.By("_id", store.In(in.ItemIDs)))
		if err != nil {
			return docstore.Effects{}, err
		}
		if len(kids) != len(in.ItemIDs) || slices.ContainsFunc(kids, func(k Item) bool {
			return k.OrderID != o.ID || k.Kind != KindUnit || !k.Live() || k.ParentID != ""
		}) {
			return docstore.Effects{}, problem.Validation(map[string]string{"item_ids": "invalid"})
		}
		now := s.Clock.Now()
		group = Item{ID: ids.New(), Version: 1, OrderID: o.ID, SiteID: o.SiteID, ProjectID: o.ProjectID, Kind: KindGroup,
			Name: in.Name, Code: s.newCode(), Attributes: map[string]string{}, Status: ItemTodo,
			CreatedBy: principal.FromContext(ctx).ID, CreatedAt: now, UpdatedAt: now}
		if line := kids[0].LineID; !slices.ContainsFunc(kids, func(k Item) bool { return k.LineID != line }) {
			group.LineID, group.ProductID = line, kids[0].ProductID
		}
		evs := []Event{s.event(ctx, o.ID, group.ID, "", ActCreated, map[string]string{"code": group.Code, "children": strconv.Itoa(len(kids))})}
		for _, k := range kids {
			k.ParentID, k.UpdatedAt = group.ID, now
			k.Version++
			if err := store.Put(ctx, s.Store.Items, k.ID, k.Version, k); err != nil {
				return docstore.Effects{}, err
			}
			evs = append(evs, s.event(ctx, o.ID, k.ID, "", ActGrouped, map[string]string{"group_id": group.ID, "group_code": group.Code}))
		}
		if err := s.insert(ctx, []Item{group}, nil, evs); err != nil {
			return docstore.Effects{}, err
		}
		if err := s.refresh(ctx, map[string]bool{group.ID: true}); err != nil {
			return docstore.Effects{}, err
		}
		return s.effect(ctx, "grouped", "sales.item.group", group, Data{Count: len(kids)}), nil
	})
	if err == nil {
		group, err = s.Item(ctx, group.ID)
	}
	return group, err
}

// Ungroup detaches a child from its group, or disbands a group (its children are kept, the group
// and its tasks are removed; the history stays).
func (s *Service) Ungroup(ctx context.Context, it Item) error {
	if _, err := s.editable(ctx, it.OrderID); err != nil {
		return err
	}
	if it.Kind != KindGroup && it.ParentID == "" {
		return problem.Conflict("not_grouped", "the item is not in a group")
	}
	return s.Store.Write(ctx, "item", func(ctx context.Context) (docstore.Effects, error) {
		cur, err := s.Item(ctx, it.ID)
		if err != nil {
			return docstore.Effects{}, err
		}
		now := s.Clock.Now()
		var evs []Event
		detach := func(k Item) error {
			evs = append(evs, s.event(ctx, k.OrderID, k.ID, "", ActUngrouped, map[string]string{"group_id": k.ParentID}))
			k.ParentID, k.UpdatedAt = "", now
			k.Version++
			return store.Put(ctx, s.Store.Items, k.ID, k.Version, k)
		}
		if cur.Kind == KindGroup {
			kids, err := s.itemsBy(ctx, "parent_id", cur.ID)
			if err != nil {
				return docstore.Effects{}, err
			}
			for _, k := range kids {
				if err := detach(k); err != nil {
					return docstore.Effects{}, err
				}
			}
			if _, err := s.Store.Tasks.DeleteMany(ctx, store.By("item_id", cur.ID)); err != nil {
				return docstore.Effects{}, store.Unavailable(err)
			}
			if _, err := s.Store.Items.DeleteOne(ctx, mongox.ByID(cur.ID)); err != nil {
				return docstore.Effects{}, store.Unavailable(err)
			}
			evs = append(evs, s.event(ctx, cur.OrderID, cur.ID, "", ActCancelled, map[string]string{"reason": "disbanded"}))
		} else {
			if err := detach(cur); err != nil {
				return docstore.Effects{}, err
			}
			if err := s.refresh(ctx, map[string]bool{cur.ParentID: true}); err != nil {
				return docstore.Effects{}, err
			}
		}
		return s.effect(ctx, "ungrouped", "sales.item.ungroup", cur, Data{}), store.Insert(ctx, s.Store.ItemEvents, evs...)
	})
}

// ItemPatch holds the editable fields of an item; nil fields are kept.
type ItemPatch struct {
	Notes *string `json:"notes" binding:"omitempty,max=2000"`
	// Status sets done or todo on an item without tasks.
	Status *string `json:"status" binding:"omitempty,max=32"`
}

// UpdateItem changes the notes of an item and the status of an item without tasks.
func (s *Service) UpdateItem(ctx context.Context, it Item, in ItemPatch) (Item, error) {
	if _, err := s.editable(ctx, it.OrderID); err != nil {
		return it, err
	}
	if !it.Live() {
		return it, problem.Conflict("item_inactive", "the item is failed or cancelled")
	}
	detail := map[string]string{}
	if in.Notes != nil {
		it.Notes = strings.TrimSpace(*in.Notes)
		detail["notes"] = "changed"
	}
	err := s.Store.Write(ctx, "item", func(ctx context.Context) (docstore.Effects, error) {
		if in.Status != nil {
			tasks, err := s.tasksBy(ctx, "item_id", it.ID)
			if err != nil {
				return docstore.Effects{}, err
			}
			switch {
			case len(tasks) > 0 || it.Kind == KindGroup:
				return docstore.Effects{}, problem.Conflict("item_has_tasks", "the status follows the tasks of the item")
			case *in.Status != ItemTodo && *in.Status != ItemDone:
				return docstore.Effects{}, problem.Validation(map[string]string{"status": "oneof"})
			}
			detail["status"] = *in.Status
			it.Status = *in.Status
		}
		it.UpdatedAt = s.Clock.Now()
		it.Version++
		if err := store.Put(ctx, s.Store.Items, it.ID, it.Version, it); err != nil {
			return docstore.Effects{}, err
		}
		action := ActNotes
		if in.Status != nil {
			action = ActStatus
			if err := s.refresh(ctx, map[string]bool{it.ParentID: true}); err != nil {
				return docstore.Effects{}, err
			}
		}
		return s.effect(ctx, "updated", "sales.item.update", it, Data{Status: it.Status}),
			store.Insert(ctx, s.Store.ItemEvents, s.event(ctx, it.OrderID, it.ID, "", action, detail))
	})
	return it, err
}

package production

import (
	"context"
	"slices"
	"strconv"
	"strings"

	"go.mongodb.org/mongo-driver/v2/bson"

	"github.com/Atelier-Epita/intranet/pkg/ids"
	"github.com/Atelier-Epita/intranet/pkg/principal"
	"github.com/Atelier-Epita/intranet/pkg/problem"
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
	if in.Name == "" || len([]rune(in.Name)) > MaxName {
		f["name"] = "required"
	}
	if len(in.ItemIDs) == 0 || slices.ContainsFunc(in.ItemIDs, func(id string) bool { return !ids.Valid(id) }) || hasDuplicates(in.ItemIDs) {
		f["item_ids"] = "invalid"
	}
	if len(f) > 0 {
		return Item{}, problem.Validation(f)
	}
	o, err := s.editable(ctx, orderID)
	if err != nil {
		return Item{}, err
	}
	if o.ProjectID == "" {
		return Item{}, problem.Conflict("no_project", "the order has no project yet")
	}
	var group Item
	for attempt := 0; ; attempt++ {
		group, err = s.groupOnce(ctx, o.ProjectID, o.SiteID, o.ID, in)
		if err != nil && problem.From(err).Code == "item_exists" && attempt < codeRetries {
			continue
		}
		return group, err
	}
}

func hasDuplicates(list []string) bool {
	seen := map[string]bool{}
	for _, id := range list {
		if seen[id] {
			return true
		}
		seen[id] = true
	}
	return false
}

func (s *Service) groupOnce(ctx context.Context, projectID, siteID, orderID string, in GroupInput) (Item, error) {
	var group Item
	err := s.write(ctx, "item", func(ctx context.Context) (store.Effects, error) {
		kids, err := store.Find[Item](ctx, s.Store.Items, bson.D{{Key: "_id", Value: bson.D{{Key: "$in", Value: in.ItemIDs}}}})
		if err != nil {
			return store.Effects{}, store.Unavailable(err)
		}
		if len(kids) != len(in.ItemIDs) || slices.ContainsFunc(kids, func(k Item) bool {
			return k.OrderID != orderID || k.Kind != KindUnit || !k.Live() || k.ParentID != ""
		}) {
			return store.Effects{}, problem.Validation(map[string]string{"item_ids": "invalid"})
		}
		now := s.now()
		group = Item{ID: ids.New(), Version: 1, OrderID: orderID, SiteID: siteID, ProjectID: projectID, Kind: KindGroup,
			Name: in.Name, Code: s.newCode(), Attributes: map[string]string{}, Status: ItemTodo,
			CreatedBy: principal.FromContext(ctx).ID, CreatedAt: now, UpdatedAt: now}
		if line := kids[0].LineID; !slices.ContainsFunc(kids, func(k Item) bool { return k.LineID != line }) {
			group.LineID, group.ProductID = line, kids[0].ProductID
		}
		evs := []Event{s.event(ctx, orderID, group.ID, "", ActCreated, map[string]string{"code": group.Code, "children": strconv.Itoa(len(kids))})}
		for _, k := range kids {
			k.ParentID, k.UpdatedAt = group.ID, now
			k.Version++
			if err := store.Put(ctx, s.Store.Items, k.ID, k.Version, k); err != nil {
				return store.Effects{}, err
			}
			evs = append(evs, s.event(ctx, orderID, k.ID, "", ActGrouped, map[string]string{"group_id": group.ID, "group_code": group.Code}))
		}
		if err := s.insertItems(ctx, []Item{group}, nil); err != nil {
			return store.Effects{}, err
		}
		if err := s.refresh(ctx, map[string]bool{group.ID: true}); err != nil {
			return store.Effects{}, err
		}
		if err := s.insertEvents(ctx, evs); err != nil {
			return store.Effects{}, err
		}
		return store.Effects{
			Events: []store.Event{{Type: "sales.item.grouped", Subject: group.ID, Site: siteID, Data: Data{OrderID: orderID, SiteID: siteID,
				ProjectID: projectID, ItemID: group.ID, Count: len(kids)}}},
			Audit: audits(ctx, "sales.item.group", group.ARN().String()),
		}, nil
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
	return s.write(ctx, "item", func(ctx context.Context) (store.Effects, error) {
		cur, err := s.Item(ctx, it.ID)
		if err != nil {
			return store.Effects{}, err
		}
		now := s.now()
		var evs []Event
		detach := func(k Item) error {
			evs = append(evs, s.event(ctx, k.OrderID, k.ID, "", ActUngrouped, map[string]string{"group_id": k.ParentID}))
			k.ParentID, k.UpdatedAt = "", now
			k.Version++
			return store.Put(ctx, s.Store.Items, k.ID, k.Version, k)
		}
		groupID := cur.ParentID
		if cur.Kind == KindGroup {
			groupID = cur.ID
			kids, err := store.Find[Item](ctx, s.Store.Items, bson.D{{Key: "parent_id", Value: cur.ID}})
			if err != nil {
				return store.Effects{}, store.Unavailable(err)
			}
			for _, k := range kids {
				if err := detach(k); err != nil {
					return store.Effects{}, err
				}
			}
			if _, err := s.Store.Tasks.DeleteMany(ctx, bson.D{{Key: "item_id", Value: cur.ID}}); err != nil {
				return store.Effects{}, store.Unavailable(err)
			}
			if _, err := s.Store.Items.DeleteOne(ctx, store.ByID(cur.ID)); err != nil {
				return store.Effects{}, store.Unavailable(err)
			}
			evs = append(evs, s.event(ctx, cur.OrderID, cur.ID, "", ActCancelled, map[string]string{"reason": "disbanded"}))
		} else {
			if err := detach(cur); err != nil {
				return store.Effects{}, err
			}
			if err := s.refresh(ctx, map[string]bool{groupID: true}); err != nil {
				return store.Effects{}, err
			}
		}
		if err := s.insertEvents(ctx, evs); err != nil {
			return store.Effects{}, err
		}
		return store.Effects{
			Events: []store.Event{{Type: "sales.item.ungrouped", Subject: cur.ID, Site: cur.SiteID, Data: Data{OrderID: cur.OrderID,
				SiteID: cur.SiteID, ProjectID: cur.ProjectID, ItemID: cur.ID}}},
			Audit: audits(ctx, "sales.item.ungroup", cur.ARN().String()),
		}, nil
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
		if len([]rune(it.Notes)) > MaxText {
			return it, problem.Validation(map[string]string{"notes": "max"})
		}
		detail["notes"] = "changed"
	}
	err := s.write(ctx, "item", func(ctx context.Context) (store.Effects, error) {
		if in.Status != nil {
			tasks, err := store.Find[Task](ctx, s.Store.Tasks, bson.D{{Key: "item_id", Value: it.ID}})
			if err != nil {
				return store.Effects{}, store.Unavailable(err)
			}
			switch {
			case len(tasks) > 0 || it.Kind == KindGroup:
				return store.Effects{}, problem.Conflict("item_has_tasks", "the status follows the tasks of the item")
			case *in.Status != ItemTodo && *in.Status != ItemDone:
				return store.Effects{}, problem.Validation(map[string]string{"status": "oneof"})
			}
			detail["status"] = *in.Status
			it.Status = *in.Status
		}
		it.UpdatedAt = s.now()
		it.Version++
		if err := store.Put(ctx, s.Store.Items, it.ID, it.Version, it); err != nil {
			return store.Effects{}, err
		}
		action := ActNotes
		if in.Status != nil {
			action = ActStatus
			if err := s.refresh(ctx, map[string]bool{it.ParentID: true}); err != nil {
				return store.Effects{}, err
			}
		}
		if err := s.insertEvents(ctx, []Event{s.event(ctx, it.OrderID, it.ID, "", action, detail)}); err != nil {
			return store.Effects{}, err
		}
		return store.Effects{
			Events: []store.Event{{Type: "sales.item.updated", Subject: it.ID, Site: it.SiteID, Data: Data{OrderID: it.OrderID,
				SiteID: it.SiteID, ProjectID: it.ProjectID, ItemID: it.ID, Status: it.Status}}},
			Audit: audits(ctx, "sales.item.update", it.ARN().String()),
		}, nil
	})
	return it, err
}

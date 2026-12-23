package production

import (
	"context"
	"slices"
	"strconv"
	"strings"

	"github.com/Atelier-Epita/intranet/pkg/docstore"
	"github.com/Atelier-Epita/intranet/pkg/ids"
	"github.com/Atelier-Epita/intranet/pkg/problem"
	"github.com/Atelier-Epita/intranet/services/projects/internal/project"
)

// GroupInput groups units under one parent item (a box or batch with a single code).
type GroupInput struct {
	Name    string   `json:"name" binding:"required,max=200"`
	ItemIDs []string `json:"item_ids" binding:"required,min=1,max=200"`
}

// Group creates a parent item carrying its own code and tasks for the given units of p, which must
// be live and in no other group. Their options follow them.
func (s *Service) Group(ctx context.Context, p project.Project, in GroupInput) (Item, error) {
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
	var out *Item
	err := s.write(ctx, p.ID, func(ctx context.Context, c *change) (docstore.Effects, error) {
		if err := c.load(ctx, unique...); err != nil {
			return docstore.Effects{}, err
		}
		group := Item{ID: ids.New(), Kind: KindGroup, Name: in.Name, Code: s.newCode(), Status: ItemTodo}
		for i, id := range unique {
			k := c.items[id]
			if k == nil || k.Kind != KindUnit || !k.Live() || k.ParentID != "" {
				return docstore.Effects{}, problem.Validation(map[string]string{"item_ids": "invalid"})
			}
			if i == 0 {
				group.LineID, group.ProductID = k.LineID, k.ProductID
			} else if k.LineID != group.LineID {
				group.LineID, group.ProductID = "", ""
			}
		}
		out = c.add(group, nil)
		c.log(out.ID, "", ActCreated, map[string]string{"code": out.Code, "children": strconv.Itoa(len(unique))})
		for _, id := range unique {
			c.items[id].ParentID = out.ID
			c.touch(c.items[id])
			c.log(id, "", ActGrouped, map[string]string{"group_id": out.ID, "group_code": out.Code})
		}
		return s.effect(ctx, "grouped", "group", *out, Data{Count: len(unique)}), nil
	})
	if err != nil {
		return Item{}, err
	}
	return *out, nil
}

// Ungroup detaches a unit from its group, or disbands a group (its units are kept, the group and its
// tasks are removed; the history stays).
func (s *Service) Ungroup(ctx context.Context, it Item) error {
	return s.write(ctx, it.ProjectID, func(ctx context.Context, c *change) (docstore.Effects, error) {
		cur, err := c.item(ctx, it.ID)
		if err != nil {
			return docstore.Effects{}, err
		}
		detach := func(k *Item) {
			c.log(k.ID, "", ActUngrouped, map[string]string{"group_id": k.ParentID})
			c.touch(k)
			k.ParentID = ""
		}
		switch {
		case cur.Kind == KindGroup:
			kids, err := c.members(ctx, cur.ID)
			if err != nil {
				return docstore.Effects{}, err
			}
			for _, k := range kids {
				detach(k)
			}
			c.dropped = append(c.dropped, cur.ID)
			for _, t := range c.tasks[cur.ID] {
				c.droppedTasks = append(c.droppedTasks, t.ID)
			}
			c.log(cur.ID, "", ActCancelled, map[string]string{"reason": "disbanded"})
		case cur.ParentID == "":
			return docstore.Effects{}, problem.Conflict("not_grouped", "the item is not in a group")
		default:
			detach(cur)
		}
		return s.effect(ctx, "ungrouped", "ungroup", *cur, Data{}), nil
	})
}

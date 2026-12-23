package production

import (
	"context"
	"fmt"
	"maps"
	"slices"
	"strings"

	"go.mongodb.org/mongo-driver/v2/bson"

	"github.com/Atelier-Epita/intranet/pkg/docstore"
	"github.com/Atelier-Epita/intranet/pkg/ids"
	"github.com/Atelier-Epita/intranet/pkg/problem"
	"github.com/Atelier-Epita/intranet/services/projects/internal/project"
	"github.com/Atelier-Epita/intranet/services/projects/internal/store"
	"github.com/Atelier-Epita/intranet/services/projects/internal/work"
)

// FailureInput reports an item that cannot be finished (spoiled piece, wrong print…).
type FailureInput struct {
	Reason string `json:"reason" binding:"required,max=500"`
	// TaskID is the task that failed (optional); it is marked failed.
	TaskID string `json:"task_id" binding:"omitempty,len=26"`
	// Replace opens a replacement at the same place in the order (default true); an item the order no
	// longer asks for is never replaced.
	Replace *bool `json:"replace"`
	// Rebuy creates a need in the project for the piece to buy again.
	Rebuy bool `json:"rebuy"`
	// CanBuy tells that the caller may add needs to the project.
	CanBuy bool `json:"-"`
}

// Failure is the outcome of a failure report.
type Failure struct {
	Item        Item  `json:"item"`
	Replacement *Item `json:"replacement,omitempty"`
	// NeedID is the project need created for the piece to buy again.
	NeedID string `json:"need_id,omitempty"`
	// NeedFailed is true when the need was asked for but could not be created (the failure is
	// recorded anyway; the need can be added by hand in the project).
	NeedFailed bool `json:"need_failed,omitempty"`
}

// ReportFailure marks a live unit or option failed, keeping its history. The options applied to it
// are lost with it. The replacement takes its place in the order, in the group and in the designs,
// with every option and task to do again.
func (s *Service) ReportFailure(ctx context.Context, p project.Project, it Item, in FailureInput) (Failure, error) {
	in.Reason = strings.TrimSpace(in.Reason)
	switch {
	case in.Reason == "":
		return Failure{}, problem.Validation(map[string]string{"reason": "required"})
	case in.TaskID != "" && !ids.Valid(in.TaskID):
		return Failure{}, problem.Validation(map[string]string{"task_id": "invalid"})
	case it.Kind == KindGroup:
		return Failure{}, problem.Validation(map[string]string{"item_id": "unit_required"})
	}
	var failed, replacement *Item
	err := s.write(ctx, it.ProjectID, func(ctx context.Context, c *change) (docstore.Effects, error) {
		replacement = nil
		cur, err := c.item(ctx, it.ID)
		if err != nil {
			return docstore.Effects{}, err
		}
		if !cur.Live() {
			return docstore.Effects{}, problem.Conflict("item_inactive", "the item is already failed or cancelled")
		}
		if in.TaskID != "" {
			i := slices.IndexFunc(c.tasks[cur.ID], func(t *Task) bool { return t.ID == in.TaskID })
			if i < 0 {
				return docstore.Effects{}, problem.Validation(map[string]string{"task_id": "invalid"})
			}
			c.moveTask(c.tasks[cur.ID][i], TaskFailed)
		}
		eff := docstore.Effects{}
		switch {
		case cur.Surplus: // the order does not ask for it: nothing is missing
			cur.Slot = ""
		case in.Replace == nil || *in.Replace:
			copied := map[string]string{}
			replacement = c.replace(cur, nil, copied)
			if err := c.redesign(ctx, copied); err != nil {
				return docstore.Effects{}, err
			}
			eff.Events = append(eff.Events, itemEvent("created", *replacement, Data{Count: len(copied)}))
		}
		c.cancelOptions(cur, "host_failed")
		c.close(cur, ItemFailed)
		cur.FailureReason = in.Reason
		c.log(cur.ID, in.TaskID, ActFailed, map[string]string{"reason": in.Reason})
		failed = cur
		eff.Add(s.effect(ctx, "failed", "report_failure", *cur, Data{Status: ItemFailed}))
		return eff, nil
	})
	if err != nil {
		return Failure{}, err
	}
	out := Failure{Item: *failed, Replacement: replacement}
	switch {
	case in.Rebuy && in.CanBuy:
		out.NeedID, out.NeedFailed = s.rebuy(ctx, p, out)
	case in.Rebuy:
		out.NeedFailed = true
	}
	return out, nil
}

// replace creates the item taking the place of old, on host when its own host is replaced as well,
// with fresh copies of its tasks and of its options. copied maps the replaced items to the new ones.
func (c *change) replace(old, host *Item, copied map[string]string) *Item {
	rep := Item{ID: ids.New(), LineID: old.LineID, ProductID: old.ProductID, SKU: old.SKU, Kind: old.Kind, Name: old.Name,
		OptionName: old.OptionName, Code: c.s.newCode(), ParentID: old.ParentID, HostID: old.HostID, UnitID: old.UnitID, Slot: old.Slot,
		Index: old.Index, Count: old.Count, Sourcing: old.Sourcing, Attributes: maps.Clone(old.Attributes),
		Personalization: slices.Clone(old.Personalization), Notes: old.Notes, Status: ItemTodo, ReplacesID: old.ID,
		AssetIDs: slices.Clone(old.AssetIDs)}
	if host != nil {
		rep.HostID, rep.UnitID = host.ID, host.ID
		if host.UnitID != "" {
			rep.UnitID = host.UnitID
		}
		rep.Slot = slotOf(host.ID, rep.LineID, rep.Index)
	}
	old.Slot = ""
	c.touch(old)
	var tasks []Task
	for _, t := range c.tasks[old.ID] {
		tasks = append(tasks, Task{Name: t.Name, Mode: t.Mode, Position: t.Position, Text: t.Text, AssetIDs: slices.Clone(t.AssetIDs)})
	}
	out := c.add(rep, tasks)
	copied[old.ID] = out.ID
	c.log(out.ID, "", ActCreated, map[string]string{"code": out.Code, "replaces": old.ID})
	for _, o := range c.options(old) {
		if o.Slot != "" && !o.Surplus {
			c.replace(o, out, copied)
		}
	}
	return out
}

// redesign adds the replacements to the designs that name the items they replace.
func (c *change) redesign(ctx context.Context, copied map[string]string) error {
	designs, err := c.s.Designs(ctx, c.state.ID)
	if err != nil {
		return err
	}
	for _, d := range designs {
		var add []string
		for _, id := range d.ItemIDs {
			if copied[id] != "" {
				add = append(add, copied[id])
			}
		}
		if len(add) == 0 {
			continue
		}
		if _, err := c.s.Store.Designs.UpdateOne(ctx, store.By("_id", d.ID), bson.D{
			{Key: "$push", Value: store.By("item_ids", store.By("$each", add))}, {Key: "$inc", Value: store.By("version", 1)},
		}); err != nil {
			return store.Unavailable(err)
		}
	}
	return nil
}

// rebuy adds the need for the piece to buy again; the failure is already stored, so an error only
// sets the failed flag.
func (s *Service) rebuy(ctx context.Context, p project.Project, f Failure) (string, bool) {
	it := f.Item
	if f.Replacement != nil {
		it = *f.Replacement
	}
	desc := "Pièce de remplacement : " + it.Name
	if it.Index > 0 {
		desc = fmt.Sprintf("%s %d/%d", desc, it.Index, it.Count)
	}
	if len(it.Attributes) > 0 {
		desc += " (" + strings.Join(it.values(), ", ") + ")"
	}
	desc = shorten(desc, 500)
	kind, quantity, unit := "product", 1.0, "piece"
	n, err := s.Needs.CreateNeed(ctx, p, work.NeedPatch{Kind: &kind, Description: &desc, Quantity: &quantity, Unit: &unit})
	if err != nil {
		s.Log.WarnContext(ctx, "need of a replacement not created", "project", p.ID, "err", err)
		return "", true
	}
	return n.ID, false
}

// shorten cuts s to n characters, the last one an ellipsis.
func shorten(s string, n int) string {
	r := []rune(s)
	if len(r) <= n {
		return s
	}
	return strings.TrimSpace(string(r[:n-1])) + "…"
}

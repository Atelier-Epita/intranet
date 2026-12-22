package production

import (
	"context"
	"fmt"
	"slices"
	"strings"
	"time"

	"github.com/Atelier-Epita/intranet/pkg/docstore"
	"github.com/Atelier-Epita/intranet/pkg/ids"
	"github.com/Atelier-Epita/intranet/pkg/principal"
	"github.com/Atelier-Epita/intranet/pkg/problem"
	"github.com/Atelier-Epita/intranet/services/sales/internal/order"
	"github.com/Atelier-Epita/intranet/services/sales/internal/store"
)

// FailureInput reports a unit that cannot be finished (spoiled garment, wrong print…).
type FailureInput struct {
	Reason string `json:"reason" binding:"required,max=500"`
	// TaskID is the task that failed (optional); it is marked failed.
	TaskID string `json:"task_id" binding:"omitempty,len=26"`
	// Replace opens a replacement unit in the same line (default true).
	Replace *bool `json:"replace"`
	// Rebuy creates a need in the project for the blank to buy again.
	Rebuy bool `json:"rebuy"`
}

// Failure is the outcome of a failure report.
type Failure struct {
	Item        Item  `json:"item"`
	Replacement *Item `json:"replacement,omitempty"`
	// NeedID is the project need created for the replacement blank.
	NeedID string `json:"need_id,omitempty"`
	// NeedFailed is true when the need was asked for but could not be created (the failure is
	// recorded anyway; the need can be added by hand in the project).
	NeedFailed bool `json:"need_failed,omitempty"`
}

// ReportFailure marks a live unit failed, keeping its history, and opens a replacement unit that
// belongs to the same line, group and designs, with fresh copies of the tasks (the replacement
// is not counted as an extra unit of the line).
func (s *Service) ReportFailure(ctx context.Context, it Item, in FailureInput) (Failure, error) {
	in.Reason = strings.TrimSpace(in.Reason)
	switch {
	case in.Reason == "":
		return Failure{}, problem.Validation(map[string]string{"reason": "required"})
	case in.TaskID != "" && !ids.Valid(in.TaskID):
		return Failure{}, problem.Validation(map[string]string{"task_id": "invalid"})
	case it.Kind != KindUnit:
		return Failure{}, problem.Validation(map[string]string{"item_id": "unit_required"})
	}
	if _, err := s.editable(ctx, it.OrderID); err != nil {
		return Failure{}, err
	}
	replace := in.Replace == nil || *in.Replace
	var out Failure
	if err := withNewCodes(func() error { return s.failOnce(ctx, it.ID, in, replace, &out) }); err != nil {
		return Failure{}, err
	}
	if in.Rebuy {
		out.NeedID, out.NeedFailed = s.rebuy(ctx, out)
	}
	return out, nil
}

func (s *Service) failOnce(ctx context.Context, id string, in FailureInput, replace bool, out *Failure) error {
	return s.Store.Write(ctx, "item", func(ctx context.Context) (docstore.Effects, error) {
		*out = Failure{}
		cur, err := s.Item(ctx, id)
		if err != nil {
			return docstore.Effects{}, err
		}
		if !cur.Live() {
			return docstore.Effects{}, problem.Conflict("item_inactive", "the item is already failed or cancelled")
		}
		tasks, err := s.tasksBy(ctx, "item_id", cur.ID)
		if err != nil {
			return docstore.Effects{}, err
		}
		now := s.Clock.Now()
		var evs []Event
		if in.TaskID != "" {
			i := slices.IndexFunc(tasks, func(t Task) bool { return t.ID == in.TaskID })
			if i < 0 {
				return docstore.Effects{}, problem.Validation(map[string]string{"task_id": "invalid"})
			}
			t := tasks[i]
			t.Status, t.UpdatedAt, t.DoneAt = TaskFailed, now, nil
			t.Version++
			if err := store.Put(ctx, s.Store.Tasks, t.ID, t.Version, t); err != nil {
				return docstore.Effects{}, err
			}
			tasks[i] = t
			evs = append(evs, s.event(ctx, cur.OrderID, cur.ID, t.ID, ActTaskStatus, map[string]string{"name": t.Name, "to": TaskFailed}))
		}
		cur.Status, cur.FailureReason, cur.UpdatedAt = ItemFailed, in.Reason, now
		cur.Version++
		if err := store.Put(ctx, s.Store.Items, cur.ID, cur.Version, cur); err != nil {
			return docstore.Effects{}, err
		}
		out.Item = cur
		evs = append(evs, s.event(ctx, cur.OrderID, cur.ID, in.TaskID, ActFailed, map[string]string{"reason": in.Reason}))
		eff := s.effect(ctx, "failed", "sales.item.report_failure", cur, Data{Status: ItemFailed})
		if replace {
			rep, copies := s.replacement(ctx, cur, tasks, now)
			if err := s.insert(ctx, []Item{rep}, copies, nil); err != nil {
				return docstore.Effects{}, err
			}
			out.Replacement = &rep
			evs = append(evs, s.event(ctx, cur.OrderID, rep.ID, "", ActCreated, map[string]string{"code": rep.Code, "replaces": cur.ID}))
			eff.Events = append(eff.Events, itemEvent("created", rep, Data{Count: 1}))
		}
		if err := s.refresh(ctx, map[string]bool{cur.ParentID: true}); err != nil {
			return docstore.Effects{}, err
		}
		return eff, store.Insert(ctx, s.Store.ItemEvents, evs...)
	})
}

// replacement builds the unit that replaces failed, with fresh copies of its tasks.
func (s *Service) replacement(ctx context.Context, failed Item, tasks []Task, now time.Time) (Item, []Task) {
	rep := Item{ID: ids.New(), Version: 1, OrderID: failed.OrderID, SiteID: failed.SiteID, ProjectID: failed.ProjectID,
		LineID: failed.LineID, ProductID: failed.ProductID, SKU: failed.SKU, Kind: KindUnit, Name: failed.Name, Code: s.newCode(),
		ParentID: failed.ParentID, Index: failed.Index, Count: failed.Count, Attributes: cloneAttrs(failed.Attributes),
		Notes: failed.Notes, Status: ItemTodo, ReplacesID: failed.ID, AssetIDs: slices.Clone(failed.AssetIDs),
		CreatedBy: principal.FromContext(ctx).ID, CreatedAt: now, UpdatedAt: now}
	slices.SortStableFunc(tasks, func(a, b Task) int { return a.Position - b.Position })
	copies := make([]Task, len(tasks))
	for i, t := range tasks {
		copies[i] = Task{ID: ids.New(), Version: 1, OrderID: t.OrderID, SiteID: t.SiteID, ProjectID: t.ProjectID, ItemID: rep.ID,
			LineID: t.LineID, ProductID: t.ProductID, Name: t.Name, Mode: t.Mode, Position: t.Position, Status: TaskTodo,
			Text: t.Text, AssetIDs: append([]string{}, t.AssetIDs...), CreatedAt: now, UpdatedAt: now}
	}
	return rep, copies
}

// rebuy asks the project for the blank of the replacement; the failure is already stored, so an
// error only sets the failed flag.
func (s *Service) rebuy(ctx context.Context, f Failure) (string, bool) {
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
	id, err := s.Projects.CreateNeed(ctx, it.ProjectID, NeedInput{Kind: "product", Description: order.Truncate(desc, 500), Quantity: 1, Unit: "piece"})
	return id, err != nil
}

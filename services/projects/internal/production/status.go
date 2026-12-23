package production

import (
	"context"
	"slices"
	"strings"

	"github.com/Atelier-Epita/intranet/pkg/docstore"
	"github.com/Atelier-Epita/intranet/pkg/ids"
	"github.com/Atelier-Epita/intranet/pkg/problem"
	"github.com/Atelier-Epita/intranet/services/projects/internal/project"
	"github.com/Atelier-Epita/intranet/services/projects/internal/store"
)

// maxWaitingNote bounds the note of a waiting item.
const maxWaitingNote = 500

// StatusChange is a status given to items by hand. On an item with tasks, whose status follows
// them, it moves the tasks: done finishes them all, todo reopens them all, in_progress starts one.
type StatusChange struct {
	Status        string `json:"status" binding:"required,max=16"`
	WaitingReason string `json:"waiting_reason" binding:"max=16"`
	WaitingNote   string `json:"waiting_note" binding:"max=500"`
	// IncludeOptions also applies the status to the options of the items.
	IncludeOptions bool `json:"include_options"`
}

// StatusInput gives a status to chosen items, or to every item of a line.
type StatusInput struct {
	ItemIDs []string `json:"item_ids" binding:"max=1000"`
	LineID  string   `json:"line_id" binding:"omitempty,len=26"`
	StatusChange
}

func (in *StatusChange) validate() error {
	in.WaitingNote = strings.TrimSpace(in.WaitingNote)
	f := map[string]string{}
	switch in.Status {
	case ItemFailed:
		return problem.Conflict("use_failure_report", "report a failure instead of setting the status")
	case ItemWaiting:
		if in.WaitingReason == "" {
			in.WaitingReason = "other"
		}
		if !slices.Contains(WaitingReasons, in.WaitingReason) {
			f["waiting_reason"] = "oneof"
		}
		if len([]rune(in.WaitingNote)) > maxWaitingNote {
			f["waiting_note"] = "max"
		}
	case ItemTodo, ItemInProgress, ItemDone:
		in.WaitingReason, in.WaitingNote = "", ""
	default:
		f["status"] = "oneof"
	}
	return problem.Invalid(f)
}

// SetItemStatus applies a status to several items of p and returns how many it changed. Groups pass
// it to their units. Failed and cancelled items are left alone.
func (s *Service) SetItemStatus(ctx context.Context, p project.Project, in StatusInput) (int, error) {
	if err := in.validate(); err != nil {
		return 0, err
	}
	if (len(in.ItemIDs) > 0) == (in.LineID != "") {
		return 0, problem.Validation(map[string]string{"item_ids": "required"})
	}
	if slices.ContainsFunc(in.ItemIDs, func(id string) bool { return !ids.Valid(id) }) {
		return 0, problem.Validation(map[string]string{"item_ids": "invalid"})
	}
	n := 0
	err := s.write(ctx, p.ID, func(ctx context.Context, c *change) (docstore.Effects, error) {
		list := in.ItemIDs
		if in.LineID != "" {
			items, err := store.Find[Item](ctx, s.Store.Items, append(store.Where("project_id", p.ID, "line_id", in.LineID),
				store.By("kind", store.By("$ne", KindGroup))...), byID())
			if err != nil {
				return docstore.Effects{}, err
			}
			list = nil
			for _, it := range items {
				list = append(list, it.ID)
			}
		}
		if err := c.load(ctx, list...); err != nil {
			return docstore.Effects{}, err
		}
		a := applier{c: c, in: in.StatusChange, done: map[string]bool{}}
		for _, id := range list {
			it := c.items[id]
			if it == nil {
				return docstore.Effects{}, problem.Validation(map[string]string{"item_ids": "invalid"})
			}
			if err := a.apply(ctx, it, in.LineID == ""); err != nil {
				return docstore.Effects{}, err
			}
		}
		if n = a.changed; n == 0 {
			return docstore.Effects{}, nil
		}
		eff := s.projectEffect(ctx, "projects.item.status_changed", "projects.item.update_status", c.state, n)
		return eff, nil
	})
	return n, err
}

// applier gives one status to items, once each.
type applier struct {
	c       *change
	in      StatusChange
	done    map[string]bool
	changed int
}

// apply changes an item, the units of a group and, when asked, the options below. Only the items
// chosen by name go from done back to waiting.
func (a *applier) apply(ctx context.Context, it *Item, named bool) error {
	if a.done[it.ID] || !it.Live() {
		return nil
	}
	a.done[it.ID] = true
	if it.Kind == KindGroup {
		if a.in.Status != ItemWaiting && len(a.c.tasks[it.ID]) > 0 {
			a.set(it, named)
		}
		kids, err := a.c.members(ctx, it.ID)
		if err != nil {
			return err
		}
		for _, k := range kids {
			if err := a.apply(ctx, k, false); err != nil {
				return err
			}
		}
		return nil
	}
	a.set(it, named)
	if !a.in.IncludeOptions {
		return nil
	}
	for _, o := range a.c.options(it) {
		if err := a.apply(ctx, o, false); err != nil {
			return err
		}
	}
	return nil
}

func (a *applier) set(it *Item, named bool) {
	c, in, tasks := a.c, a.in, a.c.tasks[it.ID]
	switch {
	case in.Status == ItemWaiting:
		if it.Status == ItemDone && (!named || len(tasks) > 0) ||
			it.Status == ItemWaiting && it.WaitingReason == in.WaitingReason && it.WaitingNote == in.WaitingNote {
			return
		}
		c.setStatus(it, ItemWaiting)
		it.WaitingReason, it.WaitingNote = in.WaitingReason, in.WaitingNote
	case len(tasks) == 0:
		if it.Status == in.Status {
			return
		}
		c.setStatus(it, in.Status)
	default:
		waiting := it.Status == ItemWaiting
		if waiting {
			c.setStatus(it, ItemTodo)
		}
		if !c.moveTasks(tasks, in.Status) && !waiting {
			return
		}
	}
	a.changed++
	detail := map[string]string{"status": in.Status}
	if in.WaitingReason != "" {
		detail["reason"] = in.WaitingReason
	}
	c.log(it.ID, "", ActStatus, detail)
}

// moveTasks moves the tasks of an item so that it gets the given status.
func (c *change) moveTasks(tasks []*Task, status string) bool {
	finished := func(t *Task) bool { return t.Status == TaskDone || t.Status == TaskSkipped }
	changed := false
	switch status {
	case ItemDone:
		for _, t := range tasks {
			if !finished(t) {
				changed = c.moveTask(t, TaskDone) || changed
			}
		}
	case ItemTodo:
		for _, t := range tasks {
			changed = c.moveTask(t, TaskTodo) || changed
		}
	case ItemInProgress:
		if slices.ContainsFunc(tasks, func(t *Task) bool { return t.Status == TaskInProgress }) {
			return false
		}
		order := slices.SortedStableFunc(slices.Values(tasks), func(x, y *Task) int { return x.Position - y.Position })
		next := slices.IndexFunc(order, func(t *Task) bool { return !finished(t) })
		if next < 0 {
			next = len(order) - 1
		}
		changed = c.moveTask(order[next], TaskInProgress)
	}
	return changed
}

// ItemPatch holds the editable fields of an item; nil fields are kept.
type ItemPatch struct {
	Notes          *string `json:"notes" binding:"omitempty,max=2000"`
	Status         *string `json:"status" binding:"omitempty,max=16"`
	WaitingReason  string  `json:"waiting_reason" binding:"max=16"`
	WaitingNote    string  `json:"waiting_note" binding:"max=500"`
	IncludeOptions bool    `json:"include_options"`
}

// UpdateItem changes the notes and the status of an item (see StatusChange).
func (s *Service) UpdateItem(ctx context.Context, it Item, in ItemPatch) (Item, error) {
	status := StatusChange{WaitingReason: in.WaitingReason, WaitingNote: in.WaitingNote, IncludeOptions: in.IncludeOptions}
	if in.Status != nil {
		status.Status = *in.Status
		if err := status.validate(); err != nil {
			return it, err
		}
	}
	var out *Item
	err := s.write(ctx, it.ProjectID, func(ctx context.Context, c *change) (docstore.Effects, error) {
		cur, err := c.item(ctx, it.ID)
		if err != nil {
			return docstore.Effects{}, err
		}
		if !cur.Live() {
			return docstore.Effects{}, inactive()
		}
		out = cur
		if in.Notes != nil {
			cur.Notes = strings.TrimSpace(*in.Notes)
			c.touch(cur)
			c.log(cur.ID, "", ActNotes, map[string]string{"notes": "changed"})
		}
		if in.Status != nil {
			a := applier{c: c, in: status, done: map[string]bool{}}
			if err := a.apply(ctx, cur, true); err != nil {
				return docstore.Effects{}, err
			}
		}
		return s.effect(ctx, "updated", "update", *cur, Data{Status: status.Status}), nil
	})
	if err != nil {
		return it, err
	}
	return *out, nil
}

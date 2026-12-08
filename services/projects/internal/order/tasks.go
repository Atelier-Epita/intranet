package order

import (
	"context"
	"slices"
	"strings"

	"go.mongodb.org/mongo-driver/v2/bson"

	"github.com/Atelier-Epita/intranet/pkg/audit"
	"github.com/Atelier-Epita/intranet/pkg/ids"
	"github.com/Atelier-Epita/intranet/pkg/problem"
	"github.com/Atelier-Epita/intranet/services/projects/internal/project"
	"github.com/Atelier-Epita/intranet/services/projects/internal/store"
)

// Task actions. Taking and giving back work is done per garment (Reserve, Release).
const (
	ActionDone   = "done"
	ActionFail   = "fail"
	ActionReopen = "reopen"
)

// MaxActions bounds the tasks changed in one call.
const MaxActions = 100

// Action reports progress on tasks.
type Action struct {
	Action string   `json:"action"`
	IDs    []string `json:"ids"`
	// Reason explains a failure (required by the fail action).
	Reason string `json:"reason"`
	// Comment is kept in the progress log.
	Comment string `json:"comment"`
	// Minutes is the time spent, for a single task; 0 means measured from the reservation.
	Minutes int `json:"minutes"`
}

// Actor is the member acting on tasks; managers may act on the work of others.
type Actor struct {
	UserID  string
	Manager bool
}

func (a Action) validate() error {
	f := map[string]string{}
	if !slices.Contains([]string{ActionDone, ActionFail, ActionReopen}, a.Action) {
		f["action"] = "oneof"
	}
	if len(a.IDs) == 0 || len(a.IDs) > MaxActions || slices.ContainsFunc(a.IDs, func(v string) bool { return !ids.Valid(v) }) {
		f["ids"] = "invalid"
	}
	if a.Action == ActionFail && (a.Reason == "" || len([]rune(a.Reason)) > MaxText) {
		f["reason"] = "required"
	}
	if len([]rune(a.Comment)) > MaxText {
		f["comment"] = "max"
	}
	if a.Minutes < 0 || a.Minutes > MaxMinutes || (a.Minutes > 0 && len(a.IDs) > 1) {
		f["minutes"] = "range"
	}
	if len(f) > 0 {
		return problem.Validation(f)
	}
	return nil
}

// allowed lists the statuses each action starts from.
var allowed = map[string][]string{
	ActionDone:   {TaskTodo, TaskClaimed, TaskFailed},
	ActionFail:   {TaskTodo, TaskClaimed},
	ActionReopen: {TaskDone},
}

// check refuses an action on a task of it that who may not run.
func check(t Task, it Item, a Action, who Actor) error {
	if !slices.Contains(allowed[a.Action], t.Status) {
		return problem.Conflict("task_changed", "the task is no longer in a state allowing this")
	}
	switch {
	case who.Manager:
	case a.Action == ActionReopen:
		if t.AssigneeID != who.UserID {
			return problem.Conflict("task_taken", "someone else did this task")
		}
	case it.ReservedBy == "":
		return problem.Conflict("not_reserved", "reserve the garment first")
	case it.ReservedBy != who.UserID:
		return problem.Conflict("item_reserved", "someone else reserved this garment")
	}
	return nil
}

// transition applies a to t for who; a reopened task goes back to the holder of the garment.
func (s *Service) transition(t Task, it Item, a Action, who Actor) Task {
	now := s.now()
	t.UpdatedAt, t.Reason = now, ""
	switch a.Action {
	case ActionDone:
		t.Status, t.AssigneeID, t.DoneAt = TaskDone, who.UserID, &now
	case ActionFail:
		t.Status, t.AssigneeID, t.Reason, t.ClaimedAt = TaskFailed, who.UserID, a.Reason, nil
	case ActionReopen:
		t.Status, t.AssigneeID, t.ClaimedAt, t.DoneAt = TaskTodo, "", nil, nil
		if it.ReservedBy != "" {
			t.Status, t.AssigneeID, t.ClaimedAt = TaskClaimed, it.ReservedBy, &now
		}
	}
	return t
}

// Act applies an action to tasks of p, all or nothing, logs it and refreshes their items.
func (s *Service) Act(ctx context.Context, p project.Project, a Action, who Actor) ([]Task, error) {
	a.Reason, a.Comment = strings.TrimSpace(a.Reason), strings.TrimSpace(a.Comment)
	slices.Sort(a.IDs)
	a.IDs = slices.Compact(a.IDs)
	if err := a.validate(); err != nil {
		return nil, err
	}
	if p.Status != project.StatusOngoing {
		return nil, errNotRunning()
	}
	recs := make([]audit.Record, len(a.IDs))
	for i, id := range a.IDs {
		recs[i] = record(ctx, TypeTask, a.Action, p, id)
	}
	var out []Task
	return out, s.tx(ctx, recs, func(ctx context.Context) error {
		tasks, err := store.Find[Task](ctx, s.Store.OrderTasks,
			append(byProject(p), bson.E{Key: "_id", Value: bson.D{{Key: "$in", Value: a.IDs}}}))
		if err != nil {
			return err
		}
		if len(tasks) != len(a.IDs) {
			return notFound(TypeTask)
		}
		out = out[:0]
		items := map[string]Item{}
		for _, t := range tasks {
			it, seen := items[t.ItemID]
			if !seen {
				if it, err = get[Item](ctx, s.Store.OrderItems, TypeItem, p, t.ItemID); err != nil {
					return err
				}
			}
			if err := check(t, it, a, who); err != nil {
				return err
			}
			next := s.transition(t, it, a, who)
			if _, err := s.Store.OrderTasks.ReplaceOne(ctx, scoped(p, t.ID), next); err != nil {
				return err
			}
			if err := s.logTask(ctx, p, &it, next, a, who); err != nil {
				return err
			}
			items[t.ItemID] = it
			out = append(out, next)
		}
		// Writing the items makes concurrent actions on their tasks conflict, so the
		// transaction is retried with fresh data.
		for id, it := range items {
			if err := s.refreshStatus(ctx, p, &it); err != nil {
				return err
			}
			it.UpdatedAt = s.now()
			if _, err := s.Store.OrderItems.ReplaceOne(ctx, scoped(p, id), it); err != nil {
				return err
			}
		}
		return nil
	})
}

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

// Task actions.
const (
	ActionClaim   = "claim"
	ActionRelease = "release"
	ActionDone    = "done"
	ActionFail    = "fail"
	ActionReopen  = "reopen"
)

// MaxActions bounds the tasks changed in one call.
const MaxActions = 100

// Action changes the status of a set of tasks.
type Action struct {
	Action string   `json:"action"`
	IDs    []string `json:"ids"`
	// Reason explains a failure (required by the fail action).
	Reason string `json:"reason"`
}

// Actor is the member acting on tasks; managers may act on the work of others.
type Actor struct {
	UserID  string
	Manager bool
}

func (a Action) validate() error {
	f := map[string]string{}
	if !slices.Contains([]string{ActionClaim, ActionRelease, ActionDone, ActionFail, ActionReopen}, a.Action) {
		f["action"] = "oneof"
	}
	if len(a.IDs) == 0 || len(a.IDs) > MaxActions || slices.ContainsFunc(a.IDs, func(v string) bool { return !ids.Valid(v) }) {
		f["ids"] = "invalid"
	}
	if a.Action == ActionFail && (a.Reason == "" || len([]rune(a.Reason)) > MaxText) {
		f["reason"] = "required"
	}
	if len(f) > 0 {
		return problem.Validation(f)
	}
	return nil
}

// allowed lists the statuses each action starts from.
var allowed = map[string][]string{
	ActionClaim:   {TaskTodo, TaskFailed},
	ActionRelease: {TaskClaimed},
	ActionDone:    {TaskTodo, TaskClaimed, TaskFailed},
	ActionFail:    {TaskTodo, TaskClaimed},
	ActionReopen:  {TaskDone},
}

// transition applies a to t for who.
func (s *Service) transition(t Task, a Action, who Actor) (Task, error) {
	if !slices.Contains(allowed[a.Action], t.Status) {
		return t, problem.Conflict("task_changed", "the task is no longer in a state allowing this")
	}
	// A claimed or done task belongs to its assignee.
	owned := t.Status == TaskClaimed || t.Status == TaskDone
	if owned && t.AssigneeID != who.UserID && !who.Manager {
		return t, problem.Conflict("task_taken", "someone else is working on this task")
	}
	now := s.now()
	t.UpdatedAt, t.Reason = now, ""
	switch a.Action {
	case ActionClaim:
		t.Status, t.AssigneeID, t.ClaimedAt = TaskClaimed, who.UserID, &now
	case ActionRelease, ActionReopen:
		t.Status, t.AssigneeID, t.ClaimedAt, t.DoneAt = TaskTodo, "", nil, nil
	case ActionDone:
		t.Status, t.AssigneeID, t.DoneAt = TaskDone, who.UserID, &now
	case ActionFail:
		t.Status, t.AssigneeID, t.Reason, t.ClaimedAt = TaskFailed, who.UserID, a.Reason, nil
	}
	return t, nil
}

// Act applies an action to tasks of p, all or nothing, and refreshes the status of their items.
func (s *Service) Act(ctx context.Context, p project.Project, a Action, who Actor) ([]Task, error) {
	a.Reason = strings.TrimSpace(a.Reason)
	slices.Sort(a.IDs)
	a.IDs = slices.Compact(a.IDs)
	if err := a.validate(); err != nil {
		return nil, err
	}
	if p.Status != project.StatusOngoing {
		return nil, problem.Conflict("order_not_in_progress", "the order is not in production")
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
		items := map[string]bool{}
		for _, t := range tasks {
			next, err := s.transition(t, a, who)
			if err != nil {
				return err
			}
			if _, err := s.Store.OrderTasks.ReplaceOne(ctx, scoped(p, t.ID), next); err != nil {
				return err
			}
			items[t.ItemID] = true
			out = append(out, next)
		}
		for id := range items {
			if err := s.refresh(ctx, p, id); err != nil {
				return err
			}
		}
		return nil
	})
}

// refresh recomputes the status of an item. Writing the item makes concurrent actions on its
// tasks conflict, so the transaction is retried with fresh data.
func (s *Service) refresh(ctx context.Context, p project.Project, itemID string) error {
	it, found, err := store.Get[Item](ctx, s.Store.OrderItems, scoped(p, itemID))
	if err != nil || !found {
		return err
	}
	tasks, err := s.itemTasks(ctx, p, itemID)
	if err != nil {
		return err
	}
	_, err = s.Store.OrderItems.UpdateOne(ctx, scoped(p, itemID), bson.D{{Key: "$set", Value: bson.D{
		{Key: "status", Value: itemStatus(it.GivenAt != nil, tasks)}, {Key: "updated_at", Value: s.now()},
	}}})
	return err
}

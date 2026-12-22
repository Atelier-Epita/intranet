package maintenance

import (
	"context"
	"errors"

	"go.mongodb.org/mongo-driver/v2/bson"
	"go.mongodb.org/mongo-driver/v2/mongo/options"

	"github.com/Atelier-Epita/intranet/pkg/ids"
	"github.com/Atelier-Epita/intranet/pkg/mongox"
	"github.com/Atelier-Epita/intranet/pkg/principal"
	"github.com/Atelier-Epita/intranet/services/inventory/internal/store"
)

// TaskView is an open maintenance task.
type TaskView struct {
	Task
	PlanID     string `json:"plan_id"`
	ItemID     string `json:"item_id"`
	SiteID     string `json:"site_id"`
	Title      string `json:"title"`
	AssigneeID string `json:"assignee_id,omitempty"`
}

// Tasks returns up to limit open tasks after the given task ID (ascending task ID).
func (s *Service) Tasks(ctx context.Context, f Filter, after string, limit int) ([]TaskView, error) {
	cond := bson.D{{Key: "$exists", Value: true}}
	if after != "" {
		cond = append(cond, bson.E{Key: "$gt", Value: after})
	}
	d := append(f.bson(), bson.E{Key: "open_task.id", Value: cond})
	pls, err := mongox.Find[Plan](ctx, s.Store.Plans, d, options.Find().SetSort(bson.D{{Key: "open_task.id", Value: 1}}).SetLimit(int64(limit)))
	out := make([]TaskView, len(pls))
	for i, pl := range pls {
		out[i] = TaskView{Task: *pl.OpenTask, PlanID: pl.ID, ItemID: pl.ItemID, SiteID: pl.SiteID, Title: pl.Title, AssigneeID: pl.AssigneeID}
	}
	return out, unavailable(err)
}

// PlanOfTask returns the plan holding an open task.
func (s *Service) PlanOfTask(ctx context.Context, taskID string) (Plan, error) {
	return store.Load[Plan](ctx, s.Store.Plans, bson.D{{Key: "open_task.id", Value: taskID}}, errTaskNotFound, unavailable)
}

// Complete closes an open task; the plan restarts from now and the current use count.
func (s *Service) Complete(ctx context.Context, taskID, notes string) (Plan, error) {
	pl, err := s.PlanOfTask(ctx, taskID)
	if err != nil {
		return pl, err
	}
	it, err := s.Items.Load(ctx, pl.ItemID)
	if err != nil {
		return pl, err
	}
	t := *pl.OpenTask
	now := s.Clock.Now()
	pl.OpenTask, pl.LastDoneAt, pl.LastDoneUses = nil, &now, it.UseCount
	pl.NextDueAt = pl.nextDue()
	data := TaskData{ItemID: pl.ItemID, TaskID: t.ID, DueAt: t.DueAt, Reason: t.Reason, AssigneeID: pl.AssigneeID,
		CompletedBy: principal.FromContext(ctx).ID, Notes: notes}
	err = s.save(ctx, &pl, "task_complete", EventTaskCompleted, data)
	return pl, err
}

// open creates the task of a due plan.
func (s *Service) open(ctx context.Context, pl Plan, reason string) error {
	now := s.Clock.Now()
	due := now
	if pl.NextDueAt != nil && reason == ReasonDays {
		due = *pl.NextDueAt
	}
	pl.OpenTask = &Task{ID: ids.New(), DueAt: due, Reason: reason, CreatedAt: now}
	pl.NextDueAt = nil
	data := TaskData{ItemID: pl.ItemID, TaskID: pl.OpenTask.ID, DueAt: due, Reason: reason, AssigneeID: pl.AssigneeID}
	return s.save(ctx, &pl, "task_due", EventTaskDue, data)
}

func (s *Service) due(ctx context.Context, filter bson.D) ([]Plan, error) {
	base := bson.D{{Key: "active", Value: true}, {Key: "open_task", Value: nil}, {Key: "deleted_at", Value: nil}}
	return mongox.Find[Plan](ctx, mongox.Primary(s.Store.Plans), append(filter, base...), options.Find().SetLimit(1000))
}

// Generate opens the tasks of plans due by date or by use count; it returns the number opened.
func (s *Service) Generate(ctx context.Context) (int, error) {
	byDate, err := s.due(ctx, bson.D{{Key: "next_due_at", Value: bson.D{{Key: "$lte", Value: s.Clock.Now()}}}})
	if err != nil {
		return 0, err
	}
	byUses, err := s.due(ctx, bson.D{{Key: "every_uses", Value: bson.D{{Key: "$gt", Value: 0}}}})
	if err != nil {
		return 0, err
	}
	n := 0
	var errs []error
	try := func(pl Plan, reason string) {
		if err := s.open(ctx, pl, reason); err != nil {
			errs = append(errs, err)
			return
		}
		n++
	}
	opened := map[string]bool{}
	for _, pl := range byDate {
		opened[pl.ID] = true
		try(pl, ReasonDays)
	}
	for _, pl := range byUses {
		if opened[pl.ID] {
			continue
		}
		it, err := s.Items.Load(ctx, pl.ItemID)
		if err != nil {
			errs = append(errs, err)
			continue
		}
		if it.UseCount-pl.LastDoneUses >= int64(pl.EveryUses) {
			try(pl, ReasonUses)
		}
	}
	return n, errors.Join(errs...)
}

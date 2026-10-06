package maintenance

import (
	"context"
	"errors"

	"go.mongodb.org/mongo-driver/v2/bson"
	"go.mongodb.org/mongo-driver/v2/mongo/options"

	"github.com/Atelier-Epita/intranet/pkg/eventstore"
	"github.com/Atelier-Epita/intranet/pkg/ids"
	"github.com/Atelier-Epita/intranet/pkg/mongox"
	"github.com/Atelier-Epita/intranet/pkg/principal"
	"github.com/Atelier-Epita/intranet/pkg/problem"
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

// View returns the open task of a plan.
func (pl Plan) View() TaskView {
	return TaskView{Task: *pl.OpenTask, PlanID: pl.ID, ItemID: pl.ItemID, SiteID: pl.SiteID, Title: pl.Title,
		AssigneeID: pl.AssigneeID}
}

// Tasks returns up to limit open tasks after the given task ID (ascending task ID).
func (s *Service) Tasks(ctx context.Context, f Filter, after string, limit int) ([]TaskView, error) {
	cond := bson.D{{Key: "$exists", Value: true}}
	if after != "" {
		cond = append(cond, bson.E{Key: "$gt", Value: after})
	}
	d := append(f.bson(), bson.E{Key: "open_task.id", Value: cond})
	cur, err := s.Store.Plans.Find(ctx, d, options.Find().SetSort(bson.D{{Key: "open_task.id", Value: 1}}).SetLimit(int64(limit)))
	if err != nil {
		return nil, unavailable(err)
	}
	var pls []Plan
	if err := cur.All(ctx, &pls); err != nil {
		return nil, unavailable(err)
	}
	out := make([]TaskView, 0, len(pls))
	for _, pl := range pls {
		out = append(out, pl.View())
	}
	return out, nil
}

// PlanOfTask returns the plan holding an open task.
func (s *Service) PlanOfTask(ctx context.Context, taskID string) (Plan, error) {
	pl, found, err := store.FindOne[Plan](ctx, s.Store.Plans, bson.D{{Key: "open_task.id", Value: taskID}})
	switch {
	case err != nil:
		return pl, unavailable(err)
	case !found:
		return pl, errTaskNotFound
	}
	return pl, nil
}

// Complete closes an open task; the plan restarts from now and the current use count.
func (s *Service) Complete(ctx context.Context, taskID, notes string) (Plan, error) {
	if len([]rune(notes)) > 4000 {
		return Plan{}, problem.Validation(map[string]string{"notes": "max"})
	}
	pl, err := s.PlanOfTask(ctx, taskID)
	if err != nil {
		return pl, err
	}
	it, err := s.Items.Load(ctx, pl.ItemID)
	if err != nil {
		return pl, err
	}
	t := *pl.OpenTask
	expected, now := pl.Version, s.now()
	pl.OpenTask, pl.LastDoneAt, pl.LastDoneUses = nil, &now, it.UseCount
	pl.NextDueAt = pl.nextDue()
	data := TaskData{ItemID: pl.ItemID, TaskID: t.ID, DueAt: t.DueAt, Reason: t.Reason, AssigneeID: pl.AssigneeID,
		CompletedBy: principal.FromContext(ctx).ID, Notes: notes}
	err = s.save(ctx, &pl, expected, "task_complete", eventstore.Change{Type: EventTaskCompleted, Data: data})
	return pl, err
}

// open creates the task of a due plan.
func (s *Service) open(ctx context.Context, pl Plan, reason string) error {
	now := s.now()
	due := now
	if pl.NextDueAt != nil && reason == ReasonDays {
		due = *pl.NextDueAt
	}
	expected := pl.Version
	pl.OpenTask = &Task{ID: ids.New(), DueAt: due, Reason: reason, CreatedAt: now}
	pl.NextDueAt = nil
	data := TaskData{ItemID: pl.ItemID, TaskID: pl.OpenTask.ID, DueAt: due, Reason: reason, AssigneeID: pl.AssigneeID}
	return s.save(ctx, &pl, expected, "task_due", eventstore.Change{Type: EventTaskDue, Data: data})
}

func (s *Service) due(ctx context.Context, filter bson.D) ([]Plan, error) {
	base := bson.D{{Key: "active", Value: true}, {Key: "open_task", Value: nil}, {Key: "deleted_at", Value: nil}}
	cur, err := mongox.Primary(s.Store.Plans).Find(ctx, append(filter, base...), options.Find().SetLimit(1000))
	if err != nil {
		return nil, err
	}
	var out []Plan
	return out, cur.All(ctx, &out)
}

// Generate opens the tasks of plans due by date or by use count; it returns the number opened.
func (s *Service) Generate(ctx context.Context) (int, error) {
	ctx = principal.WithContext(ctx, principal.Principal{ID: "inventory", Kind: principal.KindService})
	byDate, err := s.due(ctx, bson.D{{Key: "next_due_at", Value: bson.D{{Key: "$lte", Value: s.now()}}}})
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

package production

import (
	"context"
	"regexp"
	"slices"
	"strings"

	"github.com/Atelier-Epita/intranet/pkg/docstore"
	"github.com/Atelier-Epita/intranet/pkg/ids"
	"github.com/Atelier-Epita/intranet/pkg/mongox"
	"github.com/Atelier-Epita/intranet/pkg/problem"
	"github.com/Atelier-Epita/intranet/services/projects/internal/store"
)

var userRe = regexp.MustCompile(`^[0-9a-f-]{36}$`)

// settable lists the statuses a task can be set to directly (failures are reported with the
// failure report, which also opens the replacement).
var settable = []string{TaskTodo, TaskInProgress, TaskDone, TaskSkipped}

// task loads a task with its item and returns the one of the working set.
func (c *change) task(ctx context.Context, id string) (*Task, *Item, error) {
	t, err := store.Load[Task](ctx, c.s.Store.Tasks, mongox.ByID(id), taskNotFound())
	if err != nil {
		return nil, nil, err
	}
	if t.ItemID == "" {
		c.keep(nil, []Task{t})
		return c.tasks[""][len(c.tasks[""])-1], nil, nil
	}
	it, err := c.item(ctx, t.ItemID)
	if err != nil {
		return nil, nil, err
	}
	i := slices.IndexFunc(c.tasks[it.ID], func(x *Task) bool { return x.ID == id })
	if i < 0 {
		return nil, nil, taskNotFound()
	}
	return c.tasks[it.ID][i], it, nil
}

// SetStatus sets the status of t. With cascade, the tasks of the same name of the units of a group
// are set too. It returns every task that changed.
func (s *Service) SetStatus(ctx context.Context, t Task, status string, cascade bool) ([]Task, error) {
	if !slices.Contains(settable, status) {
		if status == TaskFailed {
			return nil, problem.Conflict("use_failure_report", "report a failure instead of setting the status")
		}
		return nil, problem.Validation(map[string]string{"status": "oneof"})
	}
	changed := []Task{}
	err := s.write(ctx, t.ProjectID, func(ctx context.Context, c *change) (docstore.Effects, error) {
		changed = changed[:0]
		cur, it, err := c.task(ctx, t.ID)
		if err != nil {
			return docstore.Effects{}, err
		}
		targets := []*Task{cur}
		if it != nil {
			if !it.Live() {
				return docstore.Effects{}, inactive()
			}
			if cascade && it.Kind == KindGroup {
				if targets, err = c.cascade(ctx, it, cur); err != nil {
					return docstore.Effects{}, err
				}
			}
		}
		for _, x := range targets {
			if c.moveTask(x, status) {
				changed = append(changed, *x)
			}
		}
		if len(changed) == 0 {
			return docstore.Effects{}, nil
		}
		return s.taskEffect(ctx, "status_changed", "update_status", *cur, Data{Status: status, Count: len(changed)}), nil
	})
	return changed, err
}

// cascade returns a task of a group and the same-named ones of its live units.
func (c *change) cascade(ctx context.Context, group *Item, t *Task) ([]*Task, error) {
	kids, err := c.members(ctx, group.ID)
	out := []*Task{t}
	for _, k := range kids {
		for _, x := range c.tasks[k.ID] {
			if k.Live() && strings.EqualFold(x.Name, t.Name) && x.Status != TaskFailed {
				out = append(out, x)
			}
		}
	}
	return out, err
}

// TaskPatch holds editable fields of a task; nil fields are kept.
type TaskPatch struct {
	AssigneeID *string   `json:"assignee_id" binding:"omitempty,max=36"`
	Text       *string   `json:"text" binding:"omitempty,max=2000"`
	AssetIDs   *[]string `json:"asset_ids" binding:"omitempty,max=50"`
}

func (in TaskPatch) validate() error {
	f := map[string]string{}
	if in.AssigneeID != nil && *in.AssigneeID != "" && !userRe.MatchString(*in.AssigneeID) {
		f["assignee_id"] = "invalid"
	}
	if in.AssetIDs != nil && slices.ContainsFunc(*in.AssetIDs, func(id string) bool { return !ids.Valid(id) }) {
		f["asset_ids"] = "invalid"
	}
	return problem.Invalid(f)
}

// apply copies the fields on t and returns the detail for the history.
func (in TaskPatch) apply(t *Task) map[string]string {
	detail := map[string]string{"name": t.Name}
	if in.AssigneeID != nil {
		t.AssigneeID = *in.AssigneeID
		detail["assignee_id"] = t.AssigneeID
	}
	if in.Text != nil {
		t.Text = strings.TrimSpace(*in.Text)
		detail["text"] = "changed"
	}
	if in.AssetIDs != nil {
		t.AssetIDs = append([]string{}, *in.AssetIDs...)
		detail["assets"] = "changed"
	}
	return detail
}

// Update changes the assignee, text or assets of a task.
func (s *Service) Update(ctx context.Context, t Task, in TaskPatch) (Task, error) {
	if err := in.validate(); err != nil {
		return t, err
	}
	var out *Task
	err := s.write(ctx, t.ProjectID, func(ctx context.Context, c *change) (docstore.Effects, error) {
		cur, _, err := c.task(ctx, t.ID)
		if err != nil {
			return docstore.Effects{}, err
		}
		out = cur
		detail := in.apply(cur)
		c.touchTask(cur)
		c.log(cur.ItemID, cur.ID, ActTaskUpdate, detail)
		return s.taskEffect(ctx, "updated", "update", *cur, Data{Status: cur.Status}), nil
	})
	if err != nil {
		return t, err
	}
	return *out, nil
}

// TaskInput is a task added by hand to an item.
type TaskInput struct {
	Name       string `json:"name" binding:"required,max=200"`
	Text       string `json:"text" binding:"max=2000"`
	AssigneeID string `json:"assignee_id" binding:"max=36"`
}

// AddTask adds a task to a live item, after its others.
func (s *Service) AddTask(ctx context.Context, it Item, in TaskInput) (Task, error) {
	in.Name = strings.TrimSpace(in.Name)
	if in.Name == "" {
		return Task{}, problem.Validation(map[string]string{"name": "required"})
	}
	if err := (TaskPatch{AssigneeID: &in.AssigneeID}).validate(); err != nil {
		return Task{}, err
	}
	var out Task
	err := s.write(ctx, it.ProjectID, func(ctx context.Context, c *change) (docstore.Effects, error) {
		cur, err := c.item(ctx, it.ID)
		if err != nil {
			return docstore.Effects{}, err
		}
		if !cur.Live() {
			return docstore.Effects{}, inactive()
		}
		pos := 0
		for _, x := range c.tasks[cur.ID] {
			pos = max(pos, x.Position+1)
		}
		out = *c.addTask(Task{ItemID: cur.ID, LineID: cur.LineID, ProductID: cur.ProductID, Name: in.Name, Mode: TaskPerUnit,
			Position: pos, AssigneeID: in.AssigneeID, Text: strings.TrimSpace(in.Text)})
		c.log(cur.ID, out.ID, ActTaskAdded, map[string]string{"name": out.Name})
		return s.taskEffect(ctx, "created", "create", out, Data{}), nil
	})
	return out, err
}

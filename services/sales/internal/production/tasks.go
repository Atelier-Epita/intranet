package production

import (
	"context"
	"regexp"
	"slices"
	"strings"

	"go.mongodb.org/mongo-driver/v2/bson"

	"github.com/Atelier-Epita/intranet/pkg/ids"
	"github.com/Atelier-Epita/intranet/pkg/problem"
	"github.com/Atelier-Epita/intranet/services/sales/internal/catalog"
	"github.com/Atelier-Epita/intranet/services/sales/internal/order"
	"github.com/Atelier-Epita/intranet/services/sales/internal/store"
)

var userRe = regexp.MustCompile(`^[0-9a-f-]{36}$`)

// settable lists the statuses a task can be set to directly (failures are reported with the
// failure report, which also opens the replacement).
var settable = []string{TaskTodo, TaskInProgress, TaskDone, TaskSkipped}

// editable checks that the order of a production document still accepts changes.
func (s *Service) editable(ctx context.Context, orderID string) (order.Order, error) {
	o, err := s.Orders.Load(ctx, orderID)
	if err != nil {
		return o, err
	}
	if o.Status == order.StatusClosed || o.Status == order.StatusCancelled {
		return o, problem.Conflict("order_locked", "closed or cancelled orders cannot change")
	}
	return o, nil
}

// SetStatus sets the status of t. With cascade, the tasks of the same name of the children of a
// group are set too. It returns every task that changed.
func (s *Service) SetStatus(ctx context.Context, t Task, status string, cascade bool) ([]Task, error) {
	if !slices.Contains(settable, status) {
		if status == TaskFailed {
			return nil, problem.Conflict("use_failure_report", "report a failure instead of setting the status")
		}
		return nil, problem.Validation(map[string]string{"status": "oneof"})
	}
	if _, err := s.editable(ctx, t.OrderID); err != nil {
		return nil, err
	}
	var changed []Task
	err := s.write(ctx, "task", func(ctx context.Context) (store.Effects, error) {
		changed = changed[:0]
		targets, err := s.targets(ctx, t, cascade)
		if err != nil {
			return store.Effects{}, err
		}
		now := s.now()
		var evs []Event
		touched := map[string]bool{}
		for _, x := range targets {
			if x.Status == status {
				continue
			}
			prev := x.Status
			x.Status, x.UpdatedAt = status, now
			if status != TaskTodo && x.StartedAt == nil {
				x.StartedAt = &now
			}
			x.DoneAt = nil
			if status == TaskDone {
				x.DoneAt = &now
			}
			x.Version++
			if err := store.Put(ctx, s.Store.Tasks, x.ID, x.Version, x); err != nil {
				return store.Effects{}, err
			}
			changed = append(changed, x)
			touched[x.ItemID] = true
			evs = append(evs, s.event(ctx, x.OrderID, x.ItemID, x.ID, ActTaskStatus,
				map[string]string{"name": x.Name, "from": prev, "to": status}))
		}
		if len(changed) == 0 {
			return store.Effects{}, nil
		}
		if err := s.refresh(ctx, touched); err != nil {
			return store.Effects{}, err
		}
		if err := s.insertEvents(ctx, evs); err != nil {
			return store.Effects{}, err
		}
		return store.Effects{
			Events: []store.Event{{Type: "sales.task.status_changed", Subject: t.ID, Site: t.SiteID, Data: Data{OrderID: t.OrderID,
				SiteID: t.SiteID, ProjectID: t.ProjectID, ItemID: t.ItemID, TaskID: t.ID, Status: status, Count: len(changed)}}},
			Audit: audits(ctx, "sales.task.update_status", t.ARN().String()),
		}, nil
	})
	return changed, err
}

// targets returns t (reloaded) and, with cascade on a group, the same-named tasks of its children.
func (s *Service) targets(ctx context.Context, t Task, cascade bool) ([]Task, error) {
	cur, err := s.Task(ctx, t.ID)
	if err != nil {
		return nil, err
	}
	if cur.ItemID != "" {
		it, err := s.Item(ctx, cur.ItemID)
		if err != nil {
			return nil, err
		}
		if !it.Live() {
			return nil, problem.Conflict("item_inactive", "the item is failed or cancelled")
		}
		if cascade && it.Kind == KindGroup {
			kids, err := store.Find[Item](ctx, s.Store.Items, bson.D{{Key: "parent_id", Value: it.ID}})
			if err != nil {
				return nil, store.Unavailable(err)
			}
			kidIDs := []string{}
			for _, k := range kids {
				if k.Live() {
					kidIDs = append(kidIDs, k.ID)
				}
			}
			more, err := store.Find[Task](ctx, s.Store.Tasks, bson.D{{Key: "item_id", Value: bson.D{{Key: "$in", Value: kidIDs}}}})
			if err != nil {
				return nil, store.Unavailable(err)
			}
			out := []Task{cur}
			for _, m := range more {
				if strings.EqualFold(m.Name, cur.Name) && m.Status != TaskFailed {
					out = append(out, m)
				}
			}
			return out, nil
		}
	}
	return []Task{cur}, nil
}

// refresh recomputes the status of the items whose tasks changed, then of their groups (a group
// depends on its children, which therefore go first).
func (s *Service) refresh(ctx context.Context, touched map[string]bool) error {
	var units, groups []Item
	groupSeen := map[string]bool{}
	for id := range touched {
		if id == "" {
			continue
		}
		it, err := s.Item(ctx, id)
		if err != nil {
			return err
		}
		if it.Kind == KindGroup {
			groups, groupSeen[id] = append(groups, it), true
			continue
		}
		units = append(units, it)
	}
	for _, it := range units {
		if err := s.restatus(ctx, it); err != nil {
			return err
		}
		if it.ParentID != "" && !groupSeen[it.ParentID] {
			g, err := s.Item(ctx, it.ParentID)
			if err != nil {
				return err
			}
			groups, groupSeen[g.ID] = append(groups, g), true
		}
	}
	for _, g := range groups {
		if err := s.restatus(ctx, g); err != nil {
			return err
		}
	}
	return nil
}

// restatus stores the derived status of it when it changed.
func (s *Service) restatus(ctx context.Context, it Item) error {
	next, err := s.derive(ctx, it)
	if err != nil || next == it.Status {
		return err
	}
	it.Status, it.UpdatedAt = next, s.now()
	it.Version++
	return store.Put(ctx, s.Store.Items, it.ID, it.Version, it)
}

// derive returns the status of an item from its tasks and, for a group, from its children.
func (s *Service) derive(ctx context.Context, it Item) (string, error) {
	tasks, err := store.Find[Task](ctx, s.Store.Tasks, bson.D{{Key: "item_id", Value: it.ID}})
	if err != nil {
		return "", store.Unavailable(err)
	}
	if it.Kind == KindGroup {
		kids, err := store.Find[Item](ctx, s.Store.Items, bson.D{{Key: "parent_id", Value: it.ID}})
		if err != nil {
			return "", store.Unavailable(err)
		}
		for _, k := range kids {
			if k.Live() {
				tasks = append(tasks, Task{Status: k.Status})
			}
		}
	}
	return Derive(it.Status, tasks), nil
}

// TaskPatch holds editable fields of a task; nil fields are kept.
type TaskPatch struct {
	AssigneeID *string   `json:"assignee_id" binding:"omitempty,max=36"`
	Text       *string   `json:"text" binding:"omitempty,max=2000"`
	AssetIDs   *[]string `json:"asset_ids" binding:"omitempty,max=50"`
}

// Update changes the assignee, text or assets of a task.
func (s *Service) Update(ctx context.Context, t Task, in TaskPatch) (Task, error) {
	if _, err := s.editable(ctx, t.OrderID); err != nil {
		return t, err
	}
	f := map[string]string{}
	detail := map[string]string{"name": t.Name}
	if in.AssigneeID != nil {
		if *in.AssigneeID != "" && !userRe.MatchString(*in.AssigneeID) {
			f["assignee_id"] = "invalid"
		}
		t.AssigneeID = *in.AssigneeID
		detail["assignee_id"] = t.AssigneeID
	}
	if in.Text != nil {
		t.Text = strings.TrimSpace(*in.Text)
		if len([]rune(t.Text)) > MaxText {
			f["text"] = "max"
		}
		detail["text"] = "changed"
	}
	if in.AssetIDs != nil {
		t.AssetIDs = slices.Clone(*in.AssetIDs)
		if len(t.AssetIDs) > MaxTaskAssets || slices.ContainsFunc(t.AssetIDs, func(id string) bool { return !ids.Valid(id) }) {
			f["asset_ids"] = "invalid"
		}
		detail["assets"] = "changed"
	}
	if len(f) > 0 {
		return t, problem.Validation(f)
	}
	t.UpdatedAt = s.now()
	t.Version++
	err := s.write(ctx, "task", func(ctx context.Context) (store.Effects, error) {
		if err := store.Put(ctx, s.Store.Tasks, t.ID, t.Version, t); err != nil {
			return store.Effects{}, err
		}
		if err := s.insertEvents(ctx, []Event{s.event(ctx, t.OrderID, t.ItemID, t.ID, ActTaskUpdate, detail)}); err != nil {
			return store.Effects{}, err
		}
		return store.Effects{
			Events: []store.Event{{Type: "sales.task.updated", Subject: t.ID, Site: t.SiteID, Data: Data{OrderID: t.OrderID,
				SiteID: t.SiteID, ProjectID: t.ProjectID, ItemID: t.ItemID, TaskID: t.ID, Status: t.Status}}},
			Audit: audits(ctx, "sales.task.update", t.ARN().String()),
		}, nil
	})
	return t, err
}

// TaskInput is a task added by hand to an item.
type TaskInput struct {
	Name       string `json:"name" binding:"required,max=200"`
	Text       string `json:"text" binding:"max=2000"`
	AssigneeID string `json:"assignee_id" binding:"max=36"`
}

// AddTask adds a task to a live item, after its others.
func (s *Service) AddTask(ctx context.Context, it Item, in TaskInput) (Task, error) {
	if _, err := s.editable(ctx, it.OrderID); err != nil {
		return Task{}, err
	}
	in.Name, in.Text = strings.TrimSpace(in.Name), strings.TrimSpace(in.Text)
	f := map[string]string{}
	if in.Name == "" || len([]rune(in.Name)) > MaxName {
		f["name"] = "required"
	}
	if in.AssigneeID != "" && !userRe.MatchString(in.AssigneeID) {
		f["assignee_id"] = "invalid"
	}
	if len(f) > 0 {
		return Task{}, problem.Validation(f)
	}
	if !it.Live() {
		return Task{}, problem.Conflict("item_inactive", "the item is failed or cancelled")
	}
	var t Task
	err := s.write(ctx, "task", func(ctx context.Context) (store.Effects, error) {
		existing, err := store.Find[Task](ctx, s.Store.Tasks, bson.D{{Key: "item_id", Value: it.ID}})
		if err != nil {
			return store.Effects{}, store.Unavailable(err)
		}
		pos := 0
		for _, x := range existing {
			pos = max(pos, x.Position+1)
		}
		now := s.now()
		t = Task{ID: ids.New(), Version: 1, OrderID: it.OrderID, SiteID: it.SiteID, ProjectID: it.ProjectID, ItemID: it.ID,
			LineID: it.LineID, ProductID: it.ProductID, Name: in.Name, Mode: catalog.TaskPerUnit, Position: pos, Status: TaskTodo,
			AssigneeID: in.AssigneeID, AssetIDs: []string{}, Text: in.Text, CreatedAt: now, UpdatedAt: now}
		if err := s.insertItems(ctx, nil, []Task{t}); err != nil {
			return store.Effects{}, err
		}
		cur, err := s.Item(ctx, it.ID)
		if err != nil {
			return store.Effects{}, err
		}
		if err := s.refresh(ctx, map[string]bool{cur.ID: true}); err != nil {
			return store.Effects{}, err
		}
		if err := s.insertEvents(ctx, []Event{s.event(ctx, it.OrderID, it.ID, t.ID, ActTaskAdded, map[string]string{"name": t.Name})}); err != nil {
			return store.Effects{}, err
		}
		return store.Effects{
			Events: []store.Event{{Type: "sales.task.created", Subject: t.ID, Site: t.SiteID, Data: Data{OrderID: t.OrderID,
				SiteID: t.SiteID, ProjectID: t.ProjectID, ItemID: it.ID, TaskID: t.ID}}},
			Audit: audits(ctx, "sales.task.create", t.ARN().String()),
		}, nil
	})
	return t, err
}

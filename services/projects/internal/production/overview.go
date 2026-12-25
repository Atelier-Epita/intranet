package production

import (
	"cmp"
	"context"
	"slices"
	"time"

	"go.mongodb.org/mongo-driver/v2/bson"
	"go.mongodb.org/mongo-driver/v2/mongo/options"

	"github.com/Atelier-Epita/intranet/services/projects/internal/project"
	"github.com/Atelier-Epita/intranet/services/projects/internal/store"
)

// activitySize is the number of recent events shown on the dashboard.
const activitySize = 30

// Progress summarises the production of a project. Items are the units and options neither failed
// nor cancelled; a unit is done when its options are too.
type Progress struct {
	Items      int            `json:"items"`
	Done       int            `json:"done"`
	Percent    int            `json:"percent"`
	Units      int            `json:"units"`
	UnitsDone  int            `json:"units_done"`
	TasksTotal int            `json:"tasks_total"`
	Tasks      map[string]int `json:"tasks"`
	Statuses   map[string]int `json:"statuses"`
}

// Counts are the items of a line by status; Total leaves the failed ones out.
type Counts struct {
	Total      int `json:"total"`
	Todo       int `json:"todo"`
	Waiting    int `json:"waiting"`
	InProgress int `json:"in_progress"`
	Done       int `json:"done"`
	Failed     int `json:"failed"`
}

func (c *Counts) add(status string, n int) {
	switch status {
	case ItemTodo:
		c.Todo += n
	case ItemWaiting:
		c.Waiting += n
	case ItemInProgress:
		c.InProgress += n
	case ItemDone:
		c.Done += n
	case ItemFailed:
		c.Failed += n
	}
	if live(status) {
		c.Total += n
	}
}

// LineView is a line of the last sync with the progress of its items.
type LineView struct {
	Line
	Counts Counts `json:"counts"`
}

// Load is the open work of one assignee (empty for the unassigned tasks).
type Load struct {
	Assignee   string `json:"assignee,omitempty"`
	Todo       int    `json:"todo"`
	InProgress int    `json:"in_progress"`
}

// Overview is the completion dashboard of a project.
type Overview struct {
	// Order is absent when the project was not made from one.
	Order          *Order `json:"order,omitempty"`
	SyncedRevision int    `json:"synced_revision"`
	// Outdated asks for a sync: the order changed since the last one, or there was none.
	Outdated bool `json:"outdated"`
	// Locked is set when the order is closed or cancelled.
	Locked   bool       `json:"locked"`
	Late     bool       `json:"late"`
	Progress Progress   `json:"progress"`
	Lines    []LineView `json:"lines"`
	Workload []Load     `json:"workload"`
	// Blocked counts the failed items that nothing replaces.
	Blocked int `json:"blocked"`
	// OpenTasks counts the unfinished tasks of the whole order and of the groups.
	OpenTasks int     `json:"open_tasks"`
	Activity  []Event `json:"activity"`
}

// Overview computes the completion dashboard of p.
func (s *Service) Overview(ctx context.Context, p project.Project) (Overview, error) {
	st, err := s.state(ctx, p)
	if err != nil {
		return Overview{}, err
	}
	if st.unread() {
		st.Order = Order{ID: p.OrderID}
	}
	out := Overview{SyncedRevision: st.SyncedRevision, Outdated: p.OrderID != "" && st.Outdated(), Locked: st.Locked(),
		Lines: []LineView{}, Workload: []Load{}}
	if p.OrderID != "" {
		out.Order = &st.Order
	}
	ts, err := s.tallies(ctx, p.ID)
	if err != nil {
		return out, err
	}
	counts := map[string]*Counts{}
	out.Progress = Progress{Tasks: zeroes(TaskStatuses), Statuses: zeroes(ItemStatuses)}
	for _, t := range ts {
		if counts[t.Key.Line] == nil {
			counts[t.Key.Line] = &Counts{}
		}
		counts[t.Key.Line].add(t.Key.Status, t.N)
		out.count(t)
	}
	out.Progress.Percent = percent(out.Progress.Done, out.Progress.Items)
	for _, l := range st.Lines {
		v := LineView{Line: l.normalize()}
		if c := counts[l.LineID]; c != nil {
			v.Counts = *c
		}
		out.Lines = append(out.Lines, v)
	}
	if out.OpenTasks, err = s.openTasks(ctx, p.ID); err != nil {
		return out, err
	}
	complete := out.Progress.Percent == 100 && out.Blocked == 0 && out.OpenTasks == 0
	out.Late = !out.Locked && st.Order.Status != orderDelivered && st.Order.DeliveryDate != "" &&
		st.Order.DeliveryDate < s.Clock.Now().Format(time.DateOnly) && !complete
	if err := s.work(ctx, p.ID, &out); err != nil {
		return out, err
	}
	out.Activity, err = store.Find[Event](ctx, s.Store.ItemEvents, store.By("project_id", p.ID),
		options.Find().SetSort(store.By("_id", -1)).SetLimit(activitySize))
	return out, err
}

func zeroes(keys []string) map[string]int {
	out := map[string]int{}
	for _, k := range keys {
		out[k] = 0
	}
	return out
}

func (o *Overview) count(t tally) {
	p := &o.Progress
	p.Statuses[t.Key.Status] += t.N
	if t.Key.Blocked {
		o.Blocked += t.N
	}
	if !live(t.Key.Status) {
		return
	}
	p.Items += t.N
	if t.Key.Status == ItemDone {
		p.Done += t.N
	}
	if t.Key.Unit {
		p.Units += t.N
		if t.Key.Overall {
			p.UnitsDone += t.N
		}
	}
}

// work counts the tasks by status, and the open ones by assignee, the busiest first.
func (s *Service) work(ctx context.Context, projectID string, out *Overview) error {
	rows, err := store.Aggregate[struct {
		Key struct {
			Assignee string `bson:"assignee"`
			Status   string `bson:"status"`
		} `bson:"_id"`
		N int `bson:"n"`
	}](ctx, s.Store.Tasks, bson.A{
		store.By("$match", bson.D{{Key: "project_id", Value: projectID}, {Key: "closed", Value: store.By("$ne", true)}}),
		store.By("$group", bson.D{{Key: "_id", Value: bson.D{
			{Key: "assignee", Value: store.By("$ifNull", bson.A{"$assignee_id", ""})}, {Key: "status", Value: "$status"},
		}}, {Key: "n", Value: store.By("$sum", 1)}}),
	})
	by := map[string]Load{}
	for _, r := range rows {
		out.Progress.TasksTotal += r.N
		out.Progress.Tasks[r.Key.Status] += r.N
		l := by[r.Key.Assignee]
		l.Assignee = r.Key.Assignee
		switch r.Key.Status {
		case TaskTodo:
			l.Todo += r.N
		case TaskInProgress:
			l.InProgress += r.N
		default:
			continue
		}
		by[r.Key.Assignee] = l
	}
	for _, l := range by {
		out.Workload = append(out.Workload, l)
	}
	slices.SortFunc(out.Workload, func(a, b Load) int {
		return cmp.Or(cmp.Compare(b.Todo+b.InProgress, a.Todo+a.InProgress), cmp.Compare(a.Assignee, b.Assignee))
	})
	return err
}

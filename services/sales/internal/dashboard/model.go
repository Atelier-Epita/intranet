// Package dashboard summarises the orders, production and purchasing of the sites a manager
// oversees: completion, late orders, failures, workload, activity and margins.
package dashboard

import (
	"slices"
	"sort"

	"github.com/Atelier-Epita/intranet/services/sales/internal/order"
	"github.com/Atelier-Epita/intranet/services/sales/internal/production"
	"github.com/Atelier-Epita/intranet/services/sales/internal/purchasing"
)

// Limits keep one dashboard bounded.
const (
	// MaxOrders is the number of live orders read.
	MaxOrders = 1000
	// MaxRows is the number of active orders detailed.
	MaxRows = 100
	// ActivitySize is the number of recent events returned.
	ActivitySize = 30
)

// Row is one active order: its completion, its failures and its margin.
type Row struct {
	OrderID      string `json:"order_id"`
	Number       string `json:"number"`
	Subject      string `json:"subject,omitempty"`
	Status       string `json:"status"`
	DeliveryDate string `json:"delivery_date,omitempty"`
	Late         bool   `json:"late"`
	// Blocked counts the open items with a failed task.
	Blocked int `json:"blocked"`
	Items   int `json:"items"`
	Done    int `json:"done"`
	Percent int `json:"percent"`
	Failed  int `json:"failed_units"`
	// ReworkBP is the share of failed units among the sold units, in basis points.
	ReworkBP    int   `json:"rework_bp"`
	RevenueCent int64 `json:"revenue_cents"`
	MarginCents int64 `json:"margin_cents"`
	MarginBP    int   `json:"margin_bp"`
}

// Load is the open work of one assignee (empty for the unassigned tasks).
type Load struct {
	Assignee   string `json:"assignee,omitempty"`
	Todo       int    `json:"todo"`
	InProgress int    `json:"in_progress"`
}

// Overview is the manager's dashboard.
type Overview struct {
	// Orders counts the live orders by status.
	Orders map[string]int `json:"orders"`
	// Progress is the production progress of the active orders.
	Progress production.Progress `json:"progress"`
	Late     int                 `json:"late"`
	Blocked  int                 `json:"blocked"`
	Failed   int                 `json:"failed_units"`
	Units    int                 `json:"units"`
	ReworkBP int                 `json:"rework_bp"`
	// Rows lists the active orders, the most urgent first.
	Rows     []Row              `json:"rows"`
	Workload []Load             `json:"workload"`
	Activity []production.Event `json:"activity"`
}

// Data is what an overview is computed from.
type Data struct {
	Orders []order.Order
	Items  []production.Item
	Tasks  []production.Task
	Links  []purchasing.Link
	Events []production.Event
	// Today is the current day as YYYY-MM-DD.
	Today string
}

// Active reports whether an order is being worked on.
func Active(o order.Order) bool {
	return o.Status == order.StatusConfirmed || o.Status == order.StatusInProduction || o.Status == order.StatusReady
}

// Build computes the overview of d.
func Build(d Data) Overview {
	ov := Overview{Orders: map[string]int{}, Rows: []Row{}, Workload: []Load{}, Activity: []production.Event{}}
	for _, s := range order.Statuses {
		ov.Orders[s] = 0
	}
	items, tasks, links := map[string][]production.Item{}, map[string][]production.Task{}, map[string][]purchasing.Link{}
	for _, it := range d.Items {
		items[it.OrderID] = append(items[it.OrderID], it)
	}
	for _, t := range d.Tasks {
		tasks[t.OrderID] = append(tasks[t.OrderID], t)
	}
	for _, l := range d.Links {
		links[l.OrderID] = append(links[l.OrderID], l)
	}
	var all []production.Item
	var allTasks []production.Task
	for _, o := range d.Orders {
		ov.Orders[o.Status]++
		if !Active(o) {
			continue
		}
		r := row(o, items[o.ID], tasks[o.ID], links[o.ID], d.Today)
		ov.Rows = append(ov.Rows, r)
		ov.Late += b2i(r.Late)
		ov.Blocked += r.Blocked
		ov.Failed += r.Failed
		ov.Units += units(items[o.ID])
		all, allTasks = append(all, items[o.ID]...), append(allTasks, tasks[o.ID]...)
	}
	ov.Progress = production.Summarize(slices.DeleteFunc(all, func(i production.Item) bool { return i.Status == production.ItemCancelled }), allTasks)
	if ov.Units > 0 {
		ov.ReworkBP = ov.Failed * 10000 / ov.Units
	}
	sort.SliceStable(ov.Rows, func(i, j int) bool { return urgent(ov.Rows[i], ov.Rows[j]) })
	ov.Rows = ov.Rows[:min(len(ov.Rows), MaxRows)]
	ov.Workload = workload(allTasks)
	ov.Activity = append(ov.Activity, d.Events[:min(len(d.Events), ActivitySize)]...)
	return ov
}

func units(items []production.Item) int {
	n := 0
	for _, it := range items {
		if it.Kind == production.KindUnit && it.ReplacesID == "" && it.Status != production.ItemCancelled {
			n++
		}
	}
	return n
}

func row(o order.Order, items []production.Item, tasks []production.Task, links []purchasing.Link, today string) Row {
	p := production.Summarize(slices.DeleteFunc(slices.Clone(items), func(i production.Item) bool { return i.Status == production.ItemCancelled }), tasks)
	m := purchasing.Compute(o, items, links)
	r := Row{OrderID: o.ID, Number: o.Number, Subject: o.Subject, Status: o.Status, DeliveryDate: o.DeliveryDate,
		Items: p.Items, Done: p.Done, Percent: p.Percent, Failed: m.Failed, ReworkBP: m.ReworkBP,
		RevenueCent: m.RevenueCents, MarginCents: m.MarginCents, MarginBP: m.MarginBP}
	r.Late = o.DeliveryDate != "" && o.DeliveryDate < today && p.Percent < 100
	failedTask := map[string]bool{}
	for _, t := range tasks {
		if t.Status == production.TaskFailed && t.ItemID != "" {
			failedTask[t.ItemID] = true
		}
	}
	for _, it := range items {
		if failedTask[it.ID] && it.Live() && it.Status != production.ItemDone {
			r.Blocked++
		}
	}
	return r
}

// urgent orders late orders first, then by delivery date (undated last), then by number.
func urgent(a, b Row) bool {
	if a.Late != b.Late {
		return a.Late
	}
	if (a.DeliveryDate == "") != (b.DeliveryDate == "") {
		return a.DeliveryDate != ""
	}
	if a.DeliveryDate != b.DeliveryDate {
		return a.DeliveryDate < b.DeliveryDate
	}
	return a.Number < b.Number
}

func workload(tasks []production.Task) []Load {
	by := map[string]*Load{}
	for _, t := range tasks {
		if t.Status != production.TaskTodo && t.Status != production.TaskInProgress {
			continue
		}
		l := by[t.AssigneeID]
		if l == nil {
			l = &Load{Assignee: t.AssigneeID}
			by[t.AssigneeID] = l
		}
		if t.Status == production.TaskTodo {
			l.Todo++
		} else {
			l.InProgress++
		}
	}
	out := make([]Load, 0, len(by))
	for _, l := range by {
		out = append(out, *l)
	}
	sort.Slice(out, func(i, j int) bool {
		if a, b := out[i].Todo+out[i].InProgress, out[j].Todo+out[j].InProgress; a != b {
			return a > b
		}
		return out[i].Assignee < out[j].Assignee
	})
	return out
}

func b2i(b bool) int {
	if b {
		return 1
	}
	return 0
}

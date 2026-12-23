// Package dashboard summarises the orders and the purchasing of the sites a manager oversees:
// completion mirrored from the projects, late orders, failures and margins.
package dashboard

import (
	"sort"

	"github.com/Atelier-Epita/intranet/services/sales/internal/order"
	"github.com/Atelier-Epita/intranet/services/sales/internal/purchasing"
)

// Limits keep one dashboard bounded.
const (
	// MaxOrders is the number of live orders read.
	MaxOrders = 1000
	// MaxRows is the number of active orders detailed.
	MaxRows = 100
)

// Row is one active order: its completion, its failures and its margin.
type Row struct {
	OrderID      string `json:"order_id"`
	ProjectID    string `json:"project_id,omitempty"`
	Number       string `json:"number"`
	Subject      string `json:"subject,omitempty"`
	Status       string `json:"status"`
	DeliveryDate string `json:"delivery_date,omitempty"`
	Late         bool   `json:"late"`
	Progress
	// ReworkBP is the share of failed items among the items to produce, in basis points.
	ReworkBP    int   `json:"rework_bp"`
	RevenueCent int64 `json:"revenue_cents"`
	MarginCents int64 `json:"margin_cents"`
	MarginBP    int   `json:"margin_bp"`
}

// Progress counts production items, as last sent by the projects.
type Progress struct {
	Items      int `json:"items"`
	Done       int `json:"done"`
	Percent    int `json:"percent"`
	Waiting    int `json:"waiting"`
	InProgress int `json:"in_progress"`
	Failed     int `json:"failed_units"`
}

// Overview is the manager's dashboard.
type Overview struct {
	// Orders counts the live orders by status.
	Orders map[string]int `json:"orders"`
	// Progress is the production progress of the active orders.
	Progress Progress `json:"progress"`
	Late     int      `json:"late"`
	Waiting  int      `json:"waiting"`
	Failed   int      `json:"failed_units"`
	Units    int      `json:"units"`
	ReworkBP int      `json:"rework_bp"`
	// Rows lists the active orders, the most urgent first.
	Rows []Row `json:"rows"`
}

// Data is what an overview is computed from.
type Data struct {
	Orders []order.Order
	Links  []purchasing.Link
	// Today is the current day as YYYY-MM-DD.
	Today string
}

// Build computes the overview of d.
func Build(d Data) Overview {
	ov := Overview{Orders: map[string]int{}, Rows: []Row{}}
	for _, s := range order.Statuses {
		ov.Orders[s] = 0
	}
	links := map[string][]purchasing.Link{}
	for _, l := range d.Links {
		links[l.OrderID] = append(links[l.OrderID], l)
	}
	p := &ov.Progress
	for _, o := range d.Orders {
		ov.Orders[o.Status]++
		if !o.CanProduce() {
			continue
		}
		r := row(o, links[o.ID], d.Today)
		ov.Rows = append(ov.Rows, r)
		if r.Late {
			ov.Late++
		}
		p.Items, p.Done, p.Failed = p.Items+r.Items, p.Done+r.Done, p.Failed+r.Failed
		p.Waiting, p.InProgress = p.Waiting+r.Waiting, p.InProgress+r.InProgress
	}
	if p.Items > 0 {
		p.Percent, ov.ReworkBP = p.Done*100/p.Items, p.Failed*10000/p.Items
	}
	ov.Waiting, ov.Failed, ov.Units = p.Waiting, p.Failed, p.Items
	sort.SliceStable(ov.Rows, func(i, j int) bool { return urgent(ov.Rows[i], ov.Rows[j]) })
	ov.Rows = ov.Rows[:min(len(ov.Rows), MaxRows)]
	return ov
}

func row(o order.Order, links []purchasing.Link, today string) Row {
	m := purchasing.Compute(o, links)
	r := Row{OrderID: o.ID, ProjectID: o.ProjectID, Number: o.Number, Subject: o.Subject, Status: o.Status, DeliveryDate: o.DeliveryDate,
		ReworkBP: m.ReworkBP, RevenueCent: m.RevenueCents, MarginCents: m.MarginCents, MarginBP: m.MarginBP}
	if p := o.Mirror(); p != nil {
		r.Progress = Progress{Items: p.Items, Done: p.Done, Percent: p.Percent, Waiting: p.Waiting, InProgress: p.InProgress, Failed: p.Failed}
	}
	r.Late = o.DeliveryDate != "" && o.DeliveryDate < today && r.Percent < 100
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

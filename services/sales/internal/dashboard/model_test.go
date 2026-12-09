package dashboard_test

import (
	"testing"

	"github.com/Atelier-Epita/intranet/services/sales/internal/dashboard"
	"github.com/Atelier-Epita/intranet/services/sales/internal/order"
	"github.com/Atelier-Epita/intranet/services/sales/internal/pricing"
	"github.com/Atelier-Epita/intranet/services/sales/internal/production"
	"github.com/Atelier-Epita/intranet/services/sales/internal/purchasing"
)

func sample() dashboard.Data {
	unit := func(id, order, status string) production.Item {
		return production.Item{ID: id, OrderID: order, Kind: production.KindUnit, Status: status}
	}
	task := func(id, item, status, who string) production.Task {
		return production.Task{ID: id, OrderID: "O1", ItemID: item, Status: status, AssigneeID: who}
	}
	return dashboard.Data{
		Today: "2026-12-09",
		Orders: []order.Order{
			{ID: "O1", Number: "C-1", Status: order.StatusInProduction, DeliveryDate: "2026-12-01", Totals: pricing.Totals{NetCents: 10_000}},
			{ID: "O2", Number: "C-2", Status: order.StatusConfirmed, DeliveryDate: "2026-12-20"},
			{ID: "O3", Number: "C-3", Status: order.StatusConfirmed},
			{ID: "O4", Number: "C-4", Status: order.StatusDraft},
			{ID: "O5", Number: "C-5", Status: order.StatusClosed, DeliveryDate: "2026-01-01"},
		},
		Items: []production.Item{
			unit("I1", "O1", production.ItemDone), unit("I2", "O1", production.ItemTodo),
			unit("I3", "O1", production.ItemFailed), unit("I4", "O1", production.ItemCancelled),
			{ID: "I5", OrderID: "O1", Kind: production.KindUnit, Status: production.ItemTodo, ReplacesID: "I3"},
			{ID: "G", OrderID: "O1", Kind: production.KindGroup, Status: production.ItemTodo},
		},
		Tasks: []production.Task{
			task("T1", "I2", production.TaskTodo, "A"), task("T2", "I5", production.TaskInProgress, "A"),
			task("T3", "I2", production.TaskFailed, "B"), task("T4", "I2", production.TaskTodo, ""),
			task("T5", "I1", production.TaskDone, "B"),
		},
		Links:  []purchasing.Link{{OrderID: "O1", Kind: purchasing.KindPurchase, Status: "paid", AmountCents: 4_000}},
		Events: []production.Event{{ID: "E3"}, {ID: "E2"}, {ID: "E1"}},
	}
}

func TestBuildSummarisesTheActiveOrders(t *testing.T) {
	ov := dashboard.Build(sample())
	if ov.Orders[order.StatusConfirmed] != 2 || ov.Orders[order.StatusDraft] != 1 || ov.Orders[order.StatusClosed] != 1 {
		t.Fatalf("orders %v", ov.Orders)
	}
	if len(ov.Rows) != 3 || ov.Rows[0].OrderID != "O1" || ov.Rows[1].OrderID != "O2" || ov.Rows[2].OrderID != "O3" {
		t.Fatalf("rows %+v", ov.Rows)
	}
	r := ov.Rows[0]
	// I1 done, I2 and the replacement I5 still to do; the failed and cancelled units do not count.
	if !r.Late || r.Blocked != 1 || r.Items != 3 || r.Done != 1 || r.Percent != 33 || r.Failed != 1 {
		t.Fatalf("row %+v", r)
	}
	if r.RevenueCent != 10_000 || r.MarginCents != 6_000 || r.MarginBP != 6000 || r.ReworkBP != 3333 {
		t.Fatalf("margin of the row %+v", r)
	}
	if ov.Late != 1 || ov.Blocked != 1 || ov.Failed != 1 || ov.Units != 3 || ov.ReworkBP != 3333 {
		t.Fatalf("overview %+v", ov)
	}
	if ov.Progress.Items != 3 || ov.Progress.Tasks[production.TaskFailed] != 1 || ov.Progress.TasksTotal != 5 {
		t.Fatalf("progress %+v", ov.Progress)
	}
}

func TestBuildWorkloadAndActivity(t *testing.T) {
	d := sample()
	d.Events = make([]production.Event, 50)
	ov := dashboard.Build(d)
	want := []dashboard.Load{{Assignee: "A", Todo: 1, InProgress: 1}, {Assignee: "", Todo: 1}}
	if len(ov.Workload) != 2 || ov.Workload[0] != want[0] || ov.Workload[1] != want[1] {
		t.Fatalf("workload %+v", ov.Workload)
	}
	if len(ov.Activity) != dashboard.ActivitySize {
		t.Fatalf("activity %d", len(ov.Activity))
	}
	empty := dashboard.Build(dashboard.Data{})
	if empty.Rows == nil || empty.Workload == nil || empty.Activity == nil || empty.ReworkBP != 0 {
		t.Fatalf("empty %+v", empty)
	}
}

func TestUrgentOrdering(t *testing.T) {
	d := dashboard.Data{Today: "2026-12-09", Orders: []order.Order{
		{ID: "A", Number: "9", Status: order.StatusReady},
		{ID: "B", Number: "2", Status: order.StatusReady, DeliveryDate: "2027-01-01"},
		{ID: "C", Number: "1", Status: order.StatusReady, DeliveryDate: "2027-01-01"},
		{ID: "D", Number: "5", Status: order.StatusReady, DeliveryDate: "2026-12-01"},
		{ID: "E", Number: "6", Status: order.StatusReady, DeliveryDate: "2026-12-30"},
	}}
	var got string
	for _, r := range dashboard.Build(d).Rows {
		got += r.OrderID
	}
	// D has no progress and is overdue; then by delivery date, undated last.
	if got != "DECBA" {
		t.Fatalf("order %s", got)
	}
}

package dashboard_test

import (
	"testing"

	"github.com/Atelier-Epita/intranet/services/sales/internal/dashboard"
	"github.com/Atelier-Epita/intranet/services/sales/internal/order"
	"github.com/Atelier-Epita/intranet/services/sales/internal/pricing"
	"github.com/Atelier-Epita/intranet/services/sales/internal/purchasing"
)

func TestBuildSummarisesTheActiveOrders(t *testing.T) {
	mirror := &order.Production{Items: 3, Done: 1, Percent: 33, Waiting: 1, InProgress: 1, Failed: 1}
	ov := dashboard.Build(dashboard.Data{
		Today: "2026-12-09",
		Orders: []order.Order{
			{ID: "O1", Number: "C-1", ProjectID: "P1", Status: order.StatusInProduction, DeliveryDate: "2026-12-01",
				Totals: pricing.Totals{NetCents: 10_000}, Production: mirror},
			{ID: "O2", Number: "C-2", Status: order.StatusConfirmed, DeliveryDate: "2026-12-20"},
			// The project of this one is not known yet: its production is not shown.
			{ID: "O3", Number: "C-3", Status: order.StatusConfirmed, Production: mirror},
			{ID: "O4", Number: "C-4", Status: order.StatusDraft},
			{ID: "O5", Number: "C-5", Status: order.StatusClosed, DeliveryDate: "2026-01-01"},
		},
		Links: []purchasing.Link{{OrderID: "O1", Kind: purchasing.KindPurchase, Status: "paid", AmountCents: 4_000}},
	})
	if ov.Orders[order.StatusConfirmed] != 2 || ov.Orders[order.StatusDraft] != 1 || ov.Orders[order.StatusClosed] != 1 {
		t.Fatalf("orders %v", ov.Orders)
	}
	if len(ov.Rows) != 3 || ov.Rows[0].OrderID != "O1" || ov.Rows[1].OrderID != "O2" || ov.Rows[2].OrderID != "O3" {
		t.Fatalf("rows %+v", ov.Rows)
	}
	want := dashboard.Progress{Items: 3, Done: 1, Percent: 33, Waiting: 1, InProgress: 1, Failed: 1}
	r := ov.Rows[0]
	if !r.Late || r.Progress != want || r.ProjectID != "P1" || ov.Rows[2].Items != 0 {
		t.Fatalf("row %+v", r)
	}
	if r.RevenueCent != 10_000 || r.MarginCents != 6_000 || r.MarginBP != 6000 || r.ReworkBP != 3333 {
		t.Fatalf("margin of the row %+v", r)
	}
	if ov.Late != 1 || ov.Waiting != 1 || ov.Failed != 1 || ov.Units != 3 || ov.ReworkBP != 3333 || ov.Progress != want {
		t.Fatalf("overview %+v", ov)
	}
	if empty := dashboard.Build(dashboard.Data{}); empty.Rows == nil || empty.ReworkBP != 0 {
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

package stock_test

import (
	"testing"
	"time"

	"github.com/Atelier-Epita/intranet/services/sales/internal/order"
	"github.com/Atelier-Epita/intranet/services/sales/internal/stock"
)

func lines() []order.Line {
	return []order.Line{
		{ID: "L1", Sourcing: order.SourcingResold, InventoryItemID: "I1", Quantity: 5, Description: "Sweat"},
		{ID: "L2", Sourcing: order.SourcingCustomerSupplied, InventoryItemID: "I2", Quantity: 5},
		{ID: "L3", Sourcing: order.SourcingResold, Quantity: 5},
		{ID: "L4", Sourcing: order.SourcingResold, InventoryItemID: "I4", Quantity: 0},
		{ID: "L5", Sourcing: order.SourcingResold, InventoryItemID: "I5", Quantity: 2},
	}
}

func ops(steps []stock.Step) string {
	var s string
	for _, st := range steps {
		l := st.Rec.LineID
		if st.Op == stock.OpReserve {
			l = st.Want.LineID
		}
		s += st.Op[:3] + ":" + l + " "
	}
	return s
}

func TestWantedKeepsTheResoldLinesWithAnItem(t *testing.T) {
	ws := stock.Wanted(order.Order{Lines: lines()})
	if len(ws) != 2 || ws[0].LineID != "L1" || ws[0].ItemID != "I1" || ws[0].Quantity != 5 || ws[1].LineID != "L5" {
		t.Fatalf("wanted %+v", ws)
	}
	if stock.Key("O1", "L1") != "sales:order/O1/line/L1" {
		t.Fatal(stock.Key("O1", "L1"))
	}
}

func TestPlanFollowsTheOrder(t *testing.T) {
	o := order.Order{ID: "O1", Status: order.StatusConfirmed, Lines: lines()}
	if got := ops(stock.Plan(o, nil)); got != "res:L1 res:L5 " {
		t.Fatalf("confirmed: %q", got)
	}
	recs := []stock.Reservation{
		{LineID: "L1", ItemID: "I1", Status: stock.Short},
		{LineID: "L5", ItemID: "OLD", Status: stock.Reserved},
		{LineID: "L9", ItemID: "I9", Status: stock.Reserved},
		{LineID: "L8", ItemID: "I8", Status: stock.Released},
	}
	// L5 changed item (released then reserved again), L9 has no line any more, L8 is already over.
	if got := ops(stock.Plan(o, recs)); got != "rel:L5 rel:L9 res:L1 res:L5 " {
		t.Fatalf("amended: %q", got)
	}
	for _, st := range []string{order.StatusInProduction, order.StatusReady} {
		o.Status = st
		if !stock.Active(st) || len(stock.Plan(o, nil)) != 2 {
			t.Fatalf("%s does not hold stock", st)
		}
	}
	o.Status = order.StatusDelivered
	if got := ops(stock.Plan(o, recs)); got != "con:L1 con:L5 con:L9 " || stock.Active(o.Status) {
		t.Fatalf("delivered: %q", got)
	}
	o.Status = order.StatusClosed
	if got := ops(stock.Plan(o, []stock.Reservation{{LineID: "L1", Status: stock.Consumed}})); got != "" {
		t.Fatalf("closed: %q", got)
	}
	for _, st := range []string{order.StatusCancelled, order.StatusDraft} {
		o.Status = st
		if got := ops(stock.Plan(o, recs)); got != "rel:L1 rel:L5 rel:L9 " {
			t.Fatalf("%s: %q", st, got)
		}
	}
	// A failed record is open: it is retried (reserve) or released.
	o.Status = order.StatusConfirmed
	if got := ops(stock.Plan(o, []stock.Reservation{{LineID: "L1", ItemID: "I1", Status: stock.Failed}})); got != "res:L1 res:L5 " {
		t.Fatalf("retry: %q", got)
	}
}

func TestPlanLeavesAConsumedLineAlone(t *testing.T) {
	o := order.Order{Status: order.StatusReady, Lines: lines()}
	got := ops(stock.Plan(o, []stock.Reservation{{LineID: "L1", ItemID: "I1", Status: stock.Consumed}}))
	if got != "res:L5 " {
		t.Fatalf("plan %q", got)
	}
}

func TestPlanReleasesADeletedOrder(t *testing.T) {
	now := time.Now()
	o := order.Order{Status: order.StatusConfirmed, DeletedAt: &now, Lines: lines()}
	if got := ops(stock.Plan(o, []stock.Reservation{{LineID: "L1", Status: stock.Reserved}})); got != "rel:L1 " {
		t.Fatalf("plan %q", got)
	}
}

func TestSummarize(t *testing.T) {
	s := stock.Summarize([]stock.Reservation{
		{Status: stock.Reserved, Held: 5}, {Status: stock.Short, Held: 2, Missing: 3}, {Status: stock.Failed},
		{Status: stock.Released, Held: 9}, {Status: stock.Consumed, Held: 1},
	})
	if s.Lines != 4 || s.Held != 8 || s.Missing != 3 || s.Failed != 1 {
		t.Fatalf("summary %+v", s)
	}
	if !(stock.Reservation{Status: stock.Failed}).Open() || (stock.Reservation{Status: stock.Consumed}).Open() {
		t.Fatal("open")
	}
}

package purchasing_test

import (
	"testing"

	"github.com/Atelier-Epita/intranet/services/sales/internal/order"
	"github.com/Atelier-Epita/intranet/services/sales/internal/pricing"
	"github.com/Atelier-Epita/intranet/services/sales/internal/production"
	"github.com/Atelier-Epita/intranet/services/sales/internal/purchasing"
)

func sample() (order.Order, []production.Item, []purchasing.Link) {
	o := order.Order{ID: "O", Totals: pricing.Totals{NetCents: 100_000},
		Lines:     []order.Line{{ID: "L1", Description: "Hoodie", NetCents: 80_000}, {ID: "L2", Description: "Broderie", NetCents: 20_000}},
		Documents: []order.Document{{ID: "F1", Kind: order.DocInvoice, Number: "F-1", Status: "issued"}, {ID: "F2", Kind: order.DocQuote, Deleted: true}}}
	items := []production.Item{
		{ID: "I1", LineID: "L1", Kind: production.KindUnit, Code: "P-1", Status: production.ItemDone},
		{ID: "I2", LineID: "L1", Kind: production.KindUnit, Code: "P-2", Status: production.ItemFailed, FailureReason: "trou"},
		{ID: "I3", LineID: "L1", Kind: production.KindUnit, Code: "P-3", Status: production.ItemTodo, ReplacesID: "I2"},
		{ID: "I4", LineID: "L1", Kind: production.KindUnit, Code: "P-4", Status: production.ItemCancelled},
		{ID: "G1", LineID: "L1", Kind: production.KindGroup, Code: "P-5", Status: production.ItemTodo},
	}
	links := []purchasing.Link{
		{ID: "K1", Kind: purchasing.KindPurchase, Status: "paid", AmountCents: 30_000, LineID: "L1"},
		{ID: "K2", Kind: purchasing.KindPurchase, Status: "ordered", AmountCents: 5_000, ItemID: "I3"},
		{ID: "K3", Kind: purchasing.KindPurchase, Status: "cancelled", AmountCents: 9_999},
		{ID: "K4", Kind: purchasing.KindNeed},
	}
	return o, items, links
}

func TestBuildFollowsTheChain(t *testing.T) {
	o, items, links := sample()
	tr := purchasing.Build(o, items, links)
	if len(tr.Documents) != 1 || tr.Documents[0].Number != "F-1" || len(tr.Lines) != 2 {
		t.Fatalf("trace %+v", tr)
	}
	l1 := tr.Lines[0]
	if len(l1.Items) != 4 || l1.Failed != 1 || l1.Items[1].Reason != "trou" || l1.Items[2].ReplacesID != "I2" {
		t.Fatalf("line 1 %+v", l1)
	}
	// A purchase linked to an item belongs to the line of the item; the others stay at order level.
	if len(l1.Purchases) != 2 || l1.Purchases[1].ID != "K2" || len(tr.Lines[1].Purchases) != 0 || len(tr.Unassigned) != 2 {
		t.Fatalf("purchases %+v / %+v", l1.Purchases, tr.Unassigned)
	}
}

func TestComputeTheMargin(t *testing.T) {
	o, items, links := sample()
	m := purchasing.Compute(o, items, links)
	want := purchasing.Margin{RevenueCents: 100_000, PurchasesCents: 35_000, MarginCents: 65_000, MarginBP: 6500, Units: 2, Failed: 1,
		ReworkBP: 5000, Links: 4, Pending: 2}
	if m != want {
		t.Fatalf("margin %+v, want %+v", m, want)
	}
	empty := purchasing.Compute(order.Order{}, nil, nil)
	if empty.MarginBP != 0 || empty.ReworkBP != 0 || empty.MarginCents != 0 {
		t.Fatalf("empty %+v", empty)
	}
	if !purchasing.Counted("paid") || purchasing.Counted("rejected") || purchasing.Counted("cancelled") {
		t.Fatal("counted")
	}
}

package item_test

import (
	"testing"

	"github.com/Atelier-Epita/intranet/services/inventory/internal/item"
	"github.com/Atelier-Epita/intranet/services/inventory/internal/testenv"
)

func TestReceive(t *testing.T) {
	e := testenv.New(t)
	ctx := testenv.Ctx()
	in := consumable("Fil PLA", 10) // 10 m at 0.50 €
	in.LowStockThreshold = ptr(12.0)
	c := mustCreate(t, e, in)
	r := item.Receipt{PurchaseID: "01J9ZQ3V5W6X7Y8Z9A0B1C2D3E", LineID: "1", ProjectID: "p1", Quantity: 30, UnitCost: ptr(0.7)}
	cases := []struct {
		name    string
		id      string
		r       item.Receipt
		applied bool
		qty     float64
		cost    float64
	}{
		// (10 × 0.50 + 30 × 0.70) / 40 = 0.65
		{"first receipt", c.ID, r, true, 40, 0.65},
		{"redelivered", c.ID, r, false, 40, 0.65},
		{"other line without cost", c.ID, item.Receipt{PurchaseID: r.PurchaseID, LineID: "2", Quantity: 2.5}, true, 42.5, 0.65},
		{"invalid quantity", c.ID, item.Receipt{PurchaseID: r.PurchaseID, LineID: "3", Quantity: 0}, false, 42.5, 0.65},
		{"unknown item", "01J9ZQ3V5W6X7Y8Z9A0B1C2D3F", r, false, 42.5, 0.65},
	}
	for _, tc := range cases {
		applied, err := e.Items.Receive(ctx, tc.id, tc.r)
		if err != nil || applied != tc.applied {
			t.Fatalf("%s: applied %v err %v", tc.name, applied, err)
		}
		it, _ := e.Items.Load(ctx, c.ID)
		if *it.Quantity != tc.qty || *it.UnitCost != tc.cost {
			t.Fatalf("%s: quantity %v cost %v", tc.name, *it.Quantity, *it.UnitCost)
		}
		if it.LowStock {
			t.Fatalf("%s: still low", tc.name)
		}
	}
	tl := mustCreate(t, e, tool("Perceuse"))
	if applied, err := e.Items.Receive(ctx, tl.ID, r); applied || err != nil {
		t.Fatal("tool received stock")
	}
	empty := mustCreate(t, e, item.Input{Fields: item.Fields{Kind: item.KindConsumable, Name: "Vis", SiteID: "paris", Unit: "piece"}})
	if applied, err := e.Items.Receive(ctx, empty.ID, r); !applied || err != nil {
		t.Fatal(err)
	}
	if it, _ := e.Items.Load(ctx, empty.ID); *it.UnitCost != 0.7 || *it.Quantity != 30 {
		t.Fatalf("first cost %v", *it.UnitCost)
	}
	if item.ReceiptReference("p", "l", 0) != "purchase:p:l" || item.ReceiptReference("p", "l", 2) != "purchase:p:l:2" {
		t.Fatal("reference")
	}
	// Second partial receipt of the same line is applied once.
	second := item.Receipt{PurchaseID: r.PurchaseID, LineID: "1", Quantity: 5, Seq: 2}
	for i, want := range []bool{true, false} {
		if applied, err := e.Items.Receive(ctx, c.ID, second); applied != want || err != nil {
			t.Fatalf("second receipt %d: %v %v", i, applied, err)
		}
	}
	if it, _ := e.Items.Load(ctx, c.ID); *it.Quantity != 47.5 {
		t.Fatalf("after second receipt %v", *it.Quantity)
	}
}

func TestParseReceiptReference(t *testing.T) {
	cases := []struct {
		ref, purchase, line string
		seq                 int
		ok                  bool
	}{
		{"purchase:p:l", "p", "l", 0, true},
		{"purchase:p:l:3", "p", "l", 3, true},
		{"purchase:p:l:0", "", "", 0, false},
		{"purchase:p:l:x", "", "", 0, false},
		{"purchase:p", "", "", 0, false},
		{"loan:p:l", "", "", 0, false},
		{"purchase:p:l:1:2", "", "", 0, false},
	}
	for _, tc := range cases {
		p, l, s, ok := item.ParseReceiptReference(tc.ref)
		if p != tc.purchase || l != tc.line || s != tc.seq || ok != tc.ok {
			t.Fatalf("%s: %s %s %d %v", tc.ref, p, l, s, ok)
		}
	}
}

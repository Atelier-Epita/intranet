package purchases_test

import (
	"testing"

	"github.com/Atelier-Epita/intranet/pkg/testkit"
	"github.com/Atelier-Epita/intranet/services/inventory/internal/item"
	"github.com/Atelier-Epita/intranet/services/inventory/internal/purchases"
	"github.com/Atelier-Epita/intranet/services/inventory/internal/testenv"
)

const purchase = "01J9ZQ3V5W6X7Y8Z9A0B1C2D3E"

func TestHandler(t *testing.T) {
	e := testenv.New(t)
	h, ctx := purchases.Handler(e.Items, testkit.Logger()), testenv.Ctx()
	it, err := e.Create(item.Input{Fields: item.Fields{Kind: item.KindConsumable, Name: "Planche", SiteID: "paris", Unit: "m"}})
	if err != nil {
		t.Fatal(err)
	}
	lines := []map[string]any{
		{"line_id": "1", "item_id": it.ID, "quantity": 2.5, "quantity_milli": 2500, "unit_cost_cents": 1799},
		{"item_id": it.ID, "quantity": 1},
		{"line_id": "3", "item_id": "not-an-id", "quantity": 1},
	}
	received := map[string]any{"purchase_id": purchase, "project_id": "p", "lines": lines}
	for _, tc := range []struct {
		name string
		typ  string
		data map[string]any
		qty  float64
	}{
		{"other event", "finance.purchase.approved", received, 0},
		{"bad purchase", purchases.EventReceived, map[string]any{"purchase_id": "bad", "lines": lines}, 0},
		{"bad sequence", purchases.EventReceived, map[string]any{"purchase_id": purchase, "receipt_seq": -1, "lines": lines}, 0},
		{"received", purchases.EventReceived, received, 3.5},
		{"redelivered", purchases.EventReceived, received, 3.5},
		{"second receipt of a line", purchases.EventReceived, map[string]any{"purchase_id": purchase, "receipt_seq": 2,
			"lines": []map[string]any{{"line_id": "1", "item_id": it.ID, "quantity_milli": 500}}}, 4},
	} {
		if err := h(ctx, testenv.Event(t, tc.typ, tc.data)); err != nil {
			t.Fatalf("%s: %v", tc.name, err)
		}
		if got, _ := e.Items.Load(ctx, it.ID); *got.Quantity != tc.qty {
			t.Fatalf("%s: stock %v, want %v", tc.name, *got.Quantity, tc.qty)
		}
	}
	if got, _ := e.Items.Load(ctx, it.ID); got.UnitCost == nil || *got.UnitCost != 17.99 {
		t.Fatalf("unit cost %v", got.UnitCost)
	}
	ms, err := e.Items.Movements(ctx, it.ID, "", 10)
	if err != nil || len(ms) != 3 {
		t.Fatalf("movements %+v %v", ms, err)
	}
	for i, want := range []string{item.ReceiptReference(purchase, "1", 2), item.ReceiptReference(purchase, "2", 0), item.ReceiptReference(purchase, "1", 0)} {
		if ms[i].Reference != want {
			t.Errorf("movement %d: reference %s, want %s", i, ms[i].Reference, want)
		}
	}
	if ms[2].ProjectID != "p" {
		t.Errorf("project %q", ms[2].ProjectID)
	}
	if err := e.Store.Client.Disconnect(ctx); err != nil {
		t.Fatal(err)
	}
	if err := h(ctx, testenv.Event(t, purchases.EventReceived, received)); err == nil {
		t.Fatal("store error swallowed")
	}
}

package custody_test

import (
	"testing"

	"github.com/Atelier-Epita/intranet/pkg/testkit"
	"github.com/Atelier-Epita/intranet/services/inventory/internal/custody"
	"github.com/Atelier-Epita/intranet/services/inventory/internal/item"
	"github.com/Atelier-Epita/intranet/services/inventory/internal/testenv"
)

func TestHandler(t *testing.T) {
	e := testenv.New(t)
	h, ctx := custody.Handler(e.Items, testkit.Logger()), testenv.Ctx()
	var ids [2]string
	for i := range ids {
		it, err := e.Create(item.Input{Fields: item.Fields{Kind: item.KindTool, Name: "Perceuse", SiteID: "paris"}})
		if err != nil {
			t.Fatal(err)
		}
		ids[i] = it.ID
	}
	out := testenv.Event(t, custody.EventCheckedOut, map[string]any{"sheet_id": "s1", "site_id": "paris", "item_ids": []string{ids[0], "unknown", ids[1]}, "extra": 1})
	// Versions show the writes: 1 after the creation, one more per applied event.
	for _, tc := range []struct {
		name     string
		typ      string
		data     map[string]any
		versions [2]int64
		status   string // of the first item
	}{
		{"other event", "borrowing.sheet.created", map[string]any{"sheet_id": "s1", "item_ids": ids}, [2]int64{1, 1}, item.StatusAvailable},
		{"missing sheet", custody.EventCheckedOut, map[string]any{"item_ids": ids}, [2]int64{1, 1}, item.StatusAvailable},
		{"checkout", "", nil, [2]int64{2, 2}, item.StatusBorrowed},
		{"redelivered", "", nil, [2]int64{2, 2}, item.StatusBorrowed},
		{"return", custody.EventItemsReturned, map[string]any{"sheet_id": "s1", "item_ids": ids[:1]}, [2]int64{3, 2}, item.StatusAvailable},
	} {
		ev := out
		if tc.typ != "" {
			ev = testenv.Event(t, tc.typ, tc.data)
		}
		if err := h(ctx, ev); err != nil {
			t.Fatalf("%s: %v", tc.name, err)
		}
		a, _ := e.Items.Load(ctx, ids[0])
		b, _ := e.Items.Load(ctx, ids[1])
		if a.Version != tc.versions[0] || b.Version != tc.versions[1] || a.Status != tc.status {
			t.Fatalf("%s: %s %d %d", tc.name, a.Status, a.Version, b.Version)
		}
	}
	if err := e.Store.Client.Disconnect(ctx); err != nil {
		t.Fatal(err)
	}
	if err := h(ctx, out); err == nil {
		t.Fatal("store error swallowed")
	}
}

package history

import "testing"

func TestKindOf(t *testing.T) {
	cases := map[string]string{
		"inventory.maintenance.task_due": KindMaintenance, "inventory.issue.reported": KindIssue,
		"inventory.stock.moved": KindStock, "inventory.item.moved": KindMove, "inventory.item.updated": KindEdit,
		"inventory.item.status_changed": KindStatus, "inventory.item.created": KindLifecycle, "weird": KindLifecycle,
	}
	for typ, want := range cases {
		if got := kindOf(typ, map[string]any{}); got != want {
			t.Errorf("kindOf(%s) = %s, want %s", typ, got, want)
		}
	}
	if kindOf("inventory.item.status_changed", map[string]any{"sheet_id": "s"}) != KindBorrow {
		t.Fatal("custody change is not a borrow")
	}
	if m, err := decode(nil); err != nil || len(m) != 0 {
		t.Fatal(m, err)
	}
}

package production_test

import (
	"testing"

	"github.com/Atelier-Epita/intranet/services/sales/internal/production"
)

func TestDesignMatchesItsScope(t *testing.T) {
	unit := func(id, line, status string) production.Item {
		return production.Item{ID: id, OrderID: "O", LineID: line, Kind: production.KindUnit, Status: status}
	}
	group := production.Item{ID: "G", OrderID: "O", Kind: production.KindGroup, Status: production.ItemTodo}
	other := production.Item{ID: "X", OrderID: "Other", LineID: "L1", Kind: production.KindUnit, Status: production.ItemTodo}
	for _, c := range []struct {
		name   string
		design production.Design
		item   production.Item
		want   bool
	}{
		{"order scope takes every live unit", production.Design{OrderID: "O", Scope: production.ScopeOrder}, unit("A", "L1", production.ItemTodo), true},
		{"order scope skips groups", production.Design{OrderID: "O", Scope: production.ScopeOrder}, group, false},
		{"order scope skips failed units", production.Design{OrderID: "O", Scope: production.ScopeOrder}, unit("A", "L1", production.ItemFailed), false},
		{"order scope skips cancelled units", production.Design{OrderID: "O", Scope: production.ScopeOrder}, unit("A", "L1", production.ItemCancelled), false},
		{"order scope skips other orders", production.Design{OrderID: "O", Scope: production.ScopeOrder}, other, false},
		{"line scope takes its line", production.Design{OrderID: "O", Scope: production.ScopeLine, LineID: "L1"}, unit("A", "L1", production.ItemDone), true},
		{"line scope skips other lines", production.Design{OrderID: "O", Scope: production.ScopeLine, LineID: "L1"}, unit("A", "L2", production.ItemDone), false},
		{"selection takes its items", production.Design{OrderID: "O", Scope: production.ScopeItems, ItemIDs: []string{"A", "G"}}, unit("A", "L1", production.ItemTodo), true},
		{"selection can hold a group", production.Design{OrderID: "O", Scope: production.ScopeItems, ItemIDs: []string{"A", "G"}}, group, true},
		{"selection skips the others", production.Design{OrderID: "O", Scope: production.ScopeItems, ItemIDs: []string{"A"}}, unit("B", "L1", production.ItemTodo), false},
	} {
		if got := c.design.Match(c.item); got != c.want {
			t.Errorf("%s: %v, want %v", c.name, got, c.want)
		}
	}
}

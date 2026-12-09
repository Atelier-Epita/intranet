package production

import (
	"testing"

	"github.com/Atelier-Epita/intranet/pkg/problem"
)

func TestScopeErrors(t *testing.T) {
	line := "01JCQSTM0R0000000000000001"
	for _, c := range []struct {
		scope, line string
		items       []string
		key         string
	}{
		{ScopeOrder, "", nil, ""},
		{ScopeLine, line, nil, ""},
		{ScopeLine, "", nil, "line_id"},
		{ScopeItems, "", []string{"A"}, ""},
		{ScopeItems, "", nil, "item_ids"},
	} {
		f := scopeErrors(c.scope, c.line, c.items)
		if (c.key == "") != (len(f) == 0) || (c.key != "" && f[c.key] != "required") {
			t.Errorf("%s %q %v: %v", c.scope, c.line, c.items, f)
		}
	}
}

func TestMappedDesigns(t *testing.T) {
	items := []Item{
		{ID: "A", Code: "P-00000001", Status: ItemTodo}, {ID: "B", Code: "P-00000002", Status: ItemTodo},
		{ID: "C", Code: "P-00000003", Status: ItemFailed},
	}
	base := Design{OrderID: "O"}
	ds, err := mappedDesigns(base, items, []MapEntry{
		{Code: "p-00000001", AssetID: "x"}, {Code: "P-00000002", AssetID: "y"}, {Code: "P-00000001", AssetID: "x"}, {Code: "P-00000002", AssetID: "x"},
	})
	if err != nil || len(ds) != 2 || ds[0].AssetID != "x" || len(ds[0].ItemIDs) != 2 || ds[0].Scope != ScopeItems || ds[1].AssetID != "y" ||
		ds[0].OrderID != "O" {
		t.Fatalf("designs %+v %v", ds, err)
	}
	for i, m := range [][]MapEntry{{{Code: "P-00000009", AssetID: "x"}}, {{Code: "P-00000003", AssetID: "x"}}} {
		if _, err := mappedDesigns(base, items, m); problem.From(err).Fields["mapping[0].code"] != "unknown" {
			t.Errorf("case %d: %v", i, err)
		}
	}
}

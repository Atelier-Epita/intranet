package api

import (
	"net/http"
	"testing"

	"github.com/Atelier-Epita/intranet/pkg/pagination"
	"github.com/Atelier-Epita/intranet/services/inventory/internal/item"
)

func TestSortedItems(t *testing.T) {
	e := newAPI(t)
	for _, in := range []map[string]any{
		{"kind": "tool", "name": "scie", "site_id": "paris"},
		{"kind": "consumable", "name": "Écrou", "site_id": "lyon", "unit": "piece", "quantity": 3},
		{"kind": "consumable", "name": "Vis", "site_id": "paris", "unit": "piece", "quantity": 10},
	} {
		e.id("/v1/inventory/items", in)
	}
	for sort, want := range map[string]string{"name": "Écrou scie Vis ", "-name": "Vis scie Écrou ", "-quantity": "Vis Écrou scie "} {
		got, cursor := "", ""
		for range 3 {
			var p pagination.Page[item.Item]
			e.expect(http.StatusOK, http.MethodGet, "/v1/inventory/items?limit=1&sort="+sort+"&cursor="+cursor, nil).json(&p)
			for _, it := range p.Items {
				got += it.Name + " "
			}
			cursor = p.NextCursor
		}
		if got != want || cursor != "" {
			t.Errorf("%s: %s, want %s", sort, got, want)
		}
	}
	for name := range item.Sorts {
		e.expect(http.StatusOK, http.MethodGet, "/v1/inventory/items?sort="+name, nil)
	}
}

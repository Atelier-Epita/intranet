package api

import (
	"net/http"
	"slices"
	"testing"
	"time"

	"github.com/Atelier-Epita/intranet/pkg/authzclient"
	"github.com/Atelier-Epita/intranet/pkg/pagination"
	"github.com/Atelier-Epita/intranet/services/inventory/internal/item"
	"github.com/Atelier-Epita/intranet/services/inventory/internal/testenv"
)

func TestRecentUsagePagination(t *testing.T) {
	e := newAPI(t)
	create := func(name, site string) string {
		return e.id("/v1/inventory/items", map[string]any{"kind": "consumable", "name": name, "site_id": site, "unit": "g", "quantity": 10})
	}
	unused := []string{create("Unused A", "paris"), create("Unused B", "paris")}
	old := create("Old use", "paris")
	tied := []string{create("Recent A", "paris"), create("Recent B", "paris")}
	other := create("Other site", "strasbourg")
	consume := func(id string) {
		e.expect(http.StatusCreated, http.MethodPost, "/v1/inventory/items/"+id+"/movements", map[string]any{"type": "out", "quantity": 1})
	}
	consume(old)
	e.Clock.Add(time.Hour)
	for _, id := range tied {
		consume(id)
	}
	e.Clock.Add(time.Hour)
	consume(other)
	// Restocking or editing is not tool usage.
	e.expect(http.StatusCreated, http.MethodPost, "/v1/inventory/items/"+unused[0]+"/movements", map[string]any{"type": "in", "quantity": 2})
	e.expect(http.StatusOK, http.MethodPatch, "/v1/inventory/items/"+unused[0], map[string]any{"name": "Edited unused"})
	e.authz.Scopes[PermRead] = authzclient.Scope{Sites: []string{"paris"}}
	var got []string
	cursor := ""
	for range 8 {
		var p pagination.Page[item.Item]
		e.expect(http.StatusOK, http.MethodGet, "/v1/inventory/items?sort=recent_usage&status=available&limit=1&cursor="+cursor, nil).json(&p)
		for _, it := range p.Items {
			got = append(got, it.ID)
		}
		if p.NextCursor == "" {
			break
		}
		cursor = p.NextCursor
	}
	slices.Sort(tied)
	slices.Reverse(tied)
	slices.Sort(unused)
	slices.Reverse(unused)
	want := append(append(tied, old), unused...)
	if !slices.Equal(got, want) {
		t.Fatalf("recent pages = %v, want %v", got, want)
	}
	e.expect(http.StatusBadRequest, http.MethodGet, "/v1/inventory/items?cursor="+cursor, nil)
	plain := (pagination.Cursor{ID: old}).Encode()
	e.expect(http.StatusBadRequest, http.MethodGet, "/v1/inventory/items?sort=recent_usage&cursor="+plain, nil)
	e.expect(http.StatusUnprocessableEntity, http.MethodGet, "/v1/inventory/items?sort=unknown", nil)
	e.authz.Scopes[PermRead] = authzclient.Scope{}
	e.expect(http.StatusForbidden, http.MethodGet, "/v1/inventory/items?sort=recent_usage", nil)
}

func TestBorrowingUsageTimestamp(t *testing.T) {
	e := newAPI(t)
	id := e.id("/v1/inventory/items", map[string]any{"kind": "tool", "name": "Drill", "site_id": "paris"})
	ctx := testenv.Ctx()
	if err := e.Items.CheckOut(ctx, id, "sheet"); err != nil {
		t.Fatal(err)
	}
	e.Clock.Add(time.Hour)
	if err := e.Items.Return(ctx, id, "sheet"); err != nil {
		t.Fatal(err)
	}
	var returned item.Item
	e.expect(http.StatusOK, http.MethodGet, "/v1/inventory/items/"+id, nil).json(&returned)
	if returned.LastUsedAt == nil || !returned.LastUsedAt.Equal(e.Clock.Now()) {
		t.Fatal("return did not update usage")
	}
	e.Clock.Add(time.Hour)
	if err := e.Items.Return(ctx, id, "sheet"); err != nil {
		t.Fatal(err)
	}
	var replayed item.Item
	e.expect(http.StatusOK, http.MethodGet, "/v1/inventory/items/"+id, nil).json(&replayed)
	if replayed.LastUsedAt == nil || !replayed.LastUsedAt.Equal(*returned.LastUsedAt) {
		t.Fatal("duplicate return changed usage time")
	}
}

package api

import (
	"net/http"
	"strings"
	"testing"
)

type bulkReply struct {
	Results []bulkResult `json:"results"`
}

func (e *apiEnv) bulk(body map[string]any) []bulkResult {
	e.t.Helper()
	var r bulkReply
	e.expect(http.StatusOK, http.MethodPost, "/v1/inventory/items/bulk", body).json(&r)
	return r.Results
}

func errorsOf(rs []bulkResult) string {
	out := make([]string, len(rs))
	for i, r := range rs {
		out[i] = r.Error
	}
	return strings.Join(out, ",")
}

func TestBulk(t *testing.T) {
	e := newAPI(t)
	a := e.id("/v1/inventory/items", map[string]any{"kind": "tool", "name": "A", "site_id": "paris"})
	b := e.id("/v1/inventory/items", map[string]any{"kind": "tool", "name": "B", "site_id": "paris"})
	loc := e.id("/v1/inventory/locations", map[string]any{"site_id": "strasbourg", "type": "salle", "name": "Fablab"})
	ids := []string{a, b, "missing"}

	rs := e.bulk(map[string]any{"ids": ids, "action": "update", "patch": map[string]any{"category": "coupe", "project_id": "p1"}})
	if errorsOf(rs) != ",,item_not_found" || !rs[0].OK {
		t.Fatalf("update %+v", rs)
	}
	rs = e.bulk(map[string]any{"ids": ids[:2], "action": "move", "site_id": "strasbourg", "location_id": loc})
	if errorsOf(rs) != "," {
		t.Fatalf("move %+v", rs)
	}
	rs = e.bulk(map[string]any{"ids": ids[:2], "action": "status", "status": "perdu", "reason": "inventaire"})
	if errorsOf(rs) != "," {
		t.Fatalf("status %+v", rs)
	}
	rs = e.bulk(map[string]any{"ids": ids[:2], "action": "delete"})
	if errorsOf(rs) != "," {
		t.Fatalf("delete %+v", rs)
	}
	rs = e.bulk(map[string]any{"ids": ids[:1], "action": "restore"})
	if errorsOf(rs) != "" || !rs[0].OK {
		t.Fatalf("restore %+v", rs)
	}
	e.expect(http.StatusForbidden, http.MethodPost, "/v1/inventory/items/bulk", map[string]any{"ids": ids, "action": "delete", "force": true})
	e.user.AdminMode = true
	rs = e.bulk(map[string]any{"ids": ids[1:2], "action": "delete", "force": true})
	if !rs[0].OK {
		t.Fatalf("force delete %+v", rs)
	}
	got := e.expect(http.StatusOK, http.MethodGet, "/v1/inventory/items/"+a, nil).m()
	if got["category"] != "coupe" || got["status"] != "perdu" || got["location_id"] != loc {
		t.Fatalf("item %v", got)
	}

	for _, body := range []map[string]any{
		{"ids": ids, "action": "update"},
		{"ids": ids, "action": "update", "patch": map[string]any{"version": 1}},
		{"ids": ids, "action": "update", "patch": map[string]any{"name": ""}},
		{"ids": ids, "action": "status"},
	} {
		e.expect(http.StatusUnprocessableEntity, http.MethodPost, "/v1/inventory/items/bulk", body)
	}
	e.expect(http.StatusUnprocessableEntity, http.MethodPost, "/v1/inventory/items/bulk", map[string]any{"ids": []string{}, "action": "delete"})

	e.authz.DenyParents["atl:projects:strasbourg:project/p2"] = true
	rs = e.bulk(map[string]any{"ids": []string{a}, "action": "update", "patch": map[string]any{"project_id": "p2"}})
	if rs[0].OK {
		t.Fatalf("project change without permission %+v", rs)
	}
	e.authz.Targets[PermCreate] = []string{"none"}
	rs = e.bulk(map[string]any{"ids": []string{a}, "action": "move", "site_id": "paris"})
	if rs[0].Error != "forbidden" {
		t.Fatalf("cross-site move %+v", rs)
	}
	e.authz.Set()
	if rs = e.bulk(map[string]any{"ids": []string{a}, "action": "delete"}); rs[0].Error != "forbidden" {
		t.Fatalf("denied %+v", rs)
	}
}

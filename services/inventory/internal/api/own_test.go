package api

import (
	"net/http"
	"strings"
	"testing"

	"github.com/Atelier-Epita/intranet/services/inventory/internal/testenv"
)

// TestMyActivity: users read what they did and the issues they reported, without any permission, nor
// the costs and references hidden from plain readers.
func TestMyActivity(t *testing.T) {
	e := newAPI(t)
	id := e.id(itemsURL, map[string]any{"kind": "consumable", "name": "Sweat", "site_id": "paris", "unit": "piece", "quantity": 100,
		"unit_cost": 3.57, "purchase": map[string]any{"price": 12.34, "supplier": "SECRET"}})
	e.expect(http.StatusCreated, http.MethodPost, itemsURL+"/"+id+"/movements", map[string]any{"type": "out", "quantity": 2, "reason": "SECRET", "reference": "SECRET"})
	mine := e.id("/v1/inventory/issues", map[string]any{"item_id": id, "title": "Déchiré", "description": "À la couture"})
	e.user = other
	e.expect(http.StatusCreated, http.MethodPost, itemsURL+"/"+id+"/movements", map[string]any{"type": "out", "quantity": 7})
	e.id("/v1/inventory/issues", map[string]any{"item_id": id, "title": "AUTRE"})
	e.expect(http.StatusOK, http.MethodPatch, "/v1/inventory/issues/"+mine, map[string]any{"assignee_id": other})
	e.expect(http.StatusOK, http.MethodPut, "/v1/inventory/issues/"+mine+"/status", map[string]any{"status": "resolved", "resolution": "SECRET"})
	e.grant()

	issues, activity := e.Own("/v1/inventory/me/issues", testenv.User), e.Own("/v1/inventory/me/activity", testenv.User)
	if len(issues) != 1 || !strings.Contains(string(issues[0]), "À la couture") || !strings.Contains(string(issues[0]), "resolved_at") {
		t.Errorf("issues %s", issues)
	}
	types := ""
	for _, a := range activity {
		types += string(a)
	}
	for _, want := range []string{"inventory.item.created", "inventory.stock.moved", `"quantity":2,"unit":"piece"`, "inventory.issue.reported"} {
		if !strings.Contains(types, want) {
			t.Errorf("no %s in %s", want, types)
		}
	}
	if strings.Count(types, id) < 3 {
		t.Errorf("the item is not named: %s", types)
	}
	for _, v := range append(issues, activity...) {
		for _, hidden := range []string{other, "AUTRE", "SECRET", "3.57", "12.34", `"quantity":7`, "issue.status_changed"} {
			if strings.Contains(string(v), hidden) {
				t.Errorf("%s in %s", hidden, v)
			}
		}
	}
	const stranger = "00000000-0000-4000-8000-0000000000c3"
	if a, i := e.Own("/v1/inventory/me/activity", stranger), e.Own("/v1/inventory/me/issues", stranger); len(a)+len(i) != 0 {
		t.Errorf("a stranger reads %s %s", a, i)
	}
}

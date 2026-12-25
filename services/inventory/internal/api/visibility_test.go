package api

import (
	"net/http"
	"strings"
	"testing"

	"github.com/Atelier-Epita/intranet/services/inventory/internal/item"
	"github.com/Atelier-Epita/intranet/services/inventory/internal/testenv"
)

// TestReadersDoNotSeeCostsNorOrders: reading an item gives neither its costs nor what its stock is for,
// on any route.
func TestReadersDoNotSeeCostsNorOrders(t *testing.T) {
	const reader = other
	e := newAPI(t)
	id := e.id(itemsURL, map[string]any{"kind": "consumable", "name": "Sweat", "site_id": "paris", "unit": "piece", "quantity": 100,
		"unit_cost": 3.57, "purchase": map[string]any{"price": 12.34, "supplier": "Fournisseur"}})
	base := itemsURL + "/" + id
	e.expect(http.StatusOK, http.MethodPatch, base, map[string]any{"unit_cost": 4.56, "purchase": map[string]any{"price": 23.45, "supplier": "Fournisseur"}})
	for _, key := range []string{"order/A", "order/B", "order/C"} {
		e.expect(http.StatusOK, http.MethodPost, base+"/reservations", map[string]any{"key": key, "quantity": 7, "reason": "Commande A"})
	}
	e.expect(http.StatusOK, http.MethodPost, base+"/reservations/consume", map[string]any{"key": "order/A", "reason": "Commande A"})
	e.expect(http.StatusOK, http.MethodPost, base+"/reservations/release", map[string]any{"key": "order/B"})
	e.expect(http.StatusCreated, http.MethodPost, base+"/movements", map[string]any{"type": "out", "quantity": 2, "project_id": "p1"})
	code := e.expect(http.StatusOK, http.MethodGet, base, nil).m()["short_code"].(string)

	reads := []string{itemsURL, itemsURL + "?sort=recent_usage", base, base + "/history", base + "/movements", base + "/reservations",
		"/v1/inventory/resolve/" + code, "/v1/inventory/projects/p1/costs", "/v1/inventory/consumables/export.csv"}
	secrets := []string{"3.57", "4.56", "12.34", "23.45", "Fournisseur", "order/", "Commande"}
	seen := map[string]bool{}
	look := func(body string) {
		for _, s := range secrets {
			seen[s] = seen[s] || strings.Contains(body, s)
		}
	}
	e.grant(PermRead)
	e.authz.Grant(testenv.User, PermUpdate, onSite("paris"))
	e.authz.Grant(testenv.User, PermStockReserve, onSite("paris"))
	for _, path := range reads {
		look(e.expect(http.StatusOK, http.MethodGet, path, nil).Body.String())
	}
	for _, s := range secrets {
		if !seen[s] {
			t.Errorf("%s not shown to those who may see it", s)
		}
	}
	costs := func() item.Costs {
		var c item.Costs
		e.expect(http.StatusOK, http.MethodGet, "/v1/inventory/projects/p1/costs", nil).json(&c)
		return c
	}
	if c := costs(); len(c.Lines) != 1 || c.Lines[0].Cost == nil || *c.Lines[0].Cost != 9.12 {
		t.Fatalf("costs %+v", c)
	}

	e.user = reader
	e.authz.Grant(reader, PermUpdate, onSite("strasbourg"))
	e.authz.Grant(reader, PermStockAdjust, onProject("p1"))
	for _, path := range reads {
		body := e.expect(http.StatusOK, http.MethodGet, path, nil).Body.String()
		for _, s := range secrets {
			if strings.Contains(body, s) {
				t.Errorf("GET %s shows %s: %s", path, s, body)
			}
		}
	}
	if c := costs(); len(c.Lines) != 1 || c.Lines[0].Cost != nil || c.Lines[0].Quantity != 2 || c.Total != 9.12 {
		t.Fatalf("costs of a reader %+v", c)
	}
	if got := e.expect(http.StatusOK, http.MethodGet, base, nil).m(); got["reserved"] != float64(7) || got["quantity"] != float64(91) {
		t.Fatalf("stock hidden %v", got)
	}

	// Reading the costs needs no right to edit, and does not show who takes the stock.
	e.user = "treasurer"
	e.authz.Grant(e.user, PermReadCost, onSite("paris"))
	for _, path := range reads {
		body := e.expect(http.StatusOK, http.MethodGet, path, nil).Body.String()
		for _, s := range []string{"order/", "Commande"} {
			if strings.Contains(body, s) {
				t.Errorf("GET %s shows %s with the costs", path, s)
			}
		}
	}
	if body := e.expect(http.StatusOK, http.MethodGet, base, nil).Body.String(); !strings.Contains(body, "4.56") || !strings.Contains(body, "Fournisseur") {
		t.Fatalf("costs hidden from the treasurer: %s", body)
	}
	if c := costs(); len(c.Lines) != 1 || c.Lines[0].Cost == nil {
		t.Fatalf("project costs of the treasurer %+v", c)
	}
	e.expect(http.StatusForbidden, http.MethodPatch, base, map[string]any{"name": "x"})
	e.user = reader

	// Writes do not return them either.
	e.authz.Grant(reader, PermDelete, onSite("paris"))
	e.authz.Grant(reader, PermStockAdjust, onSite("paris"))
	body := e.expect(http.StatusCreated, http.MethodPost, base+"/movements", map[string]any{"type": "in", "quantity": 1, "reason": "Retour"}).Body.String()
	if strings.Contains(body, "4.56") || strings.Contains(body, "Fournisseur") || !strings.Contains(body, "Retour") || !strings.Contains(body, "order/C") {
		t.Fatalf("movement %s", body)
	}
	e.authz.Grant(reader, PermStockAdjust, onSite("strasbourg"))
	if body := e.expect(http.StatusOK, http.MethodDelete, base, nil).Body.String(); strings.Contains(body, "Fournisseur") || strings.Contains(body, "order/C") {
		t.Fatalf("deletion %s", body)
	}
}

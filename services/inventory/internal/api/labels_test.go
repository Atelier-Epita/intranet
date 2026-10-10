package api

import (
	"net/http"
	"strings"
	"testing"

	"github.com/Atelier-Epita/intranet/pkg/pagination"
	"github.com/Atelier-Epita/intranet/services/inventory/internal/item"
	"github.com/Atelier-Epita/intranet/services/inventory/internal/label"
)

func TestLabelTemplatesAndPrinting(t *testing.T) {
	e := newAPI(t)
	location := e.id("/v1/inventory/locations", map[string]any{"site_id": "paris", "type": "room", "name": "Salle A"})
	id := e.id("/v1/inventory/items", map[string]any{"kind": "tool", "name": "Perceuse", "site_id": "paris", "location_id": location, "serial": "SN-12345"})
	var first, second pagination.Page[label.Template]
	e.expect(http.StatusOK, http.MethodGet, "/v1/inventory/label-templates?limit=2", nil).json(&first)
	e.expect(http.StatusOK, http.MethodGet, "/v1/inventory/label-templates?limit=2&cursor="+first.NextCursor, nil).json(&second)
	if len(first.Items) != 2 || len(second.Items) != 2 || second.Items[1].ID != "large" || second.NextCursor != "" {
		t.Fatal("catalogue pagination")
	}
	for _, format := range append(first.Items, second.Items...) {
		preview := e.expect(http.StatusOK, http.MethodGet, "/v1/inventory/items/"+id+"/label.svg?template="+format.ID, nil)
		if !strings.Contains(preview.Body.String(), `data-template="`+format.ID+`"`) {
			t.Fatal("incorrect preview template")
		}
		var queued item.LabelPrintData
		e.expect(http.StatusAccepted, http.MethodPost, "/v1/inventory/items/"+id+"/print-label", map[string]any{"template": format.ID, "copies": 2}).json(&queued)
		if queued.Template != format.ID || queued.Copies != 2 {
			t.Fatal("print template or copy count lost")
		}
	}
	large := e.expect(http.StatusOK, http.MethodGet, "/v1/inventory/items/"+id+"/label.svg?template=large", nil)
	if !strings.Contains(large.Body.String(), "Salle A") || !strings.Contains(large.Body.String(), "SN-12345") {
		t.Fatal("large label details missing")
	}
	e.expect(http.StatusUnprocessableEntity, http.MethodGet, "/v1/inventory/items/"+id+"/label.svg?template=unknown", nil)
	e.expect(http.StatusUnprocessableEntity, http.MethodPost, "/v1/inventory/items/"+id+"/print-label", map[string]any{"template": "unknown"})
	if len(e.EventTypes(t, "inventory.label.v1")) != 4 {
		t.Fatal("invalid template was queued")
	}
	e.authz.Set()
	e.expect(http.StatusForbidden, http.MethodGet, "/v1/inventory/label-templates", nil)
	e.expect(http.StatusForbidden, http.MethodGet, "/v1/inventory/items/"+id+"/label.svg?template=small", nil)
}

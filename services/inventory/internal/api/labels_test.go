package api

import (
	"net/http"
	"strings"
	"testing"

	"github.com/Atelier-Epita/intranet/pkg/label"
	"github.com/Atelier-Epita/intranet/pkg/pagination"
	"github.com/Atelier-Epita/intranet/services/inventory/internal/item"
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
	e.grant()
	e.expect(http.StatusForbidden, http.MethodGet, "/v1/inventory/label-templates", nil)
	e.expect(http.StatusForbidden, http.MethodGet, "/v1/inventory/items/"+id+"/label.svg?template=small", nil)
}

func TestLocationLabels(t *testing.T) {
	e := newAPI(t)
	const base = "/v1/inventory/locations"
	room := e.id(base, map[string]any{"site_id": "paris", "type": "room", "name": "Salle A"})
	shelf := e.id(base, map[string]any{"site_id": "paris", "type": "shelf", "name": "Étagère 2", "parent_id": room})
	code := e.expect(http.StatusOK, http.MethodGet, base+"/"+shelf, nil).m()["short_code"].(string)

	found := e.expect(http.StatusOK, http.MethodGet, base+"/by-code/"+strings.ToLower(code), nil).m()
	if found["id"] != shelf || len(found["ancestors"].([]any)) != 1 {
		t.Fatalf("by code %v", found)
	}
	e.expect(http.StatusNotFound, http.MethodGet, base+"/by-code/L-ZZZZZZZZ", nil)
	// The code of a location is never read as an item: checkout photos rely on it.
	e.expect(http.StatusNotFound, http.MethodGet, "/v1/inventory/resolve/"+code, nil)

	svg := e.expect(http.StatusOK, http.MethodGet, base+"/"+shelf+"/label.svg?template=large", nil).Body.String()
	if !strings.Contains(svg, code) || !strings.Contains(svg, "Étagère 2") || !strings.Contains(svg, "Salle A") {
		t.Fatal("label details missing")
	}
	e.expect(http.StatusOK, http.MethodGet, base+"/"+room+"/label.svg", nil)
	e.expect(http.StatusNotFound, http.MethodGet, base+"/missing/label.svg", nil)
	e.expect(http.StatusUnprocessableEntity, http.MethodGet, base+"/"+shelf+"/label.svg?template=unknown", nil)

	var queued item.LabelPrintData
	e.expect(http.StatusAccepted, http.MethodPost, base+"/"+shelf+"/print-label", map[string]any{"template": "small", "copies": 3}).json(&queued)
	if queued.Source != item.SourceLocation || queued.ItemID != shelf || queued.Copies != 3 || queued.QRURL != "https://atelier.test/q/"+code {
		t.Fatalf("queued %+v", queued)
	}
	e.expect(http.StatusUnprocessableEntity, http.MethodPost, base+"/"+shelf+"/print-label", map[string]any{"template": "unknown"})
	e.expect(http.StatusBadRequest, http.MethodPost, base+"/"+shelf+"/print-label", "{")
	e.expect(http.StatusNotFound, http.MethodPost, base+"/missing/print-label", nil)
	if len(e.EventTypes(t, "inventory.label.v1")) != 1 {
		t.Fatal("a rejected label was queued")
	}

	e.grant(PermRead)
	e.expect(http.StatusForbidden, http.MethodGet, base+"/by-code/"+code, nil)
	e.expect(http.StatusForbidden, http.MethodGet, base+"/"+shelf+"/label.svg", nil)
	e.expect(http.StatusForbidden, http.MethodPost, base+"/"+shelf+"/print-label", nil)
}

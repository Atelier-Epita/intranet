package api

import (
	"net/http"
	"strings"
	"testing"

	"github.com/Atelier-Epita/intranet/pkg/authzclient"
	"github.com/Atelier-Epita/intranet/services/inventory/internal/location"
)

type locationPage struct {
	Items      []location.Location `json:"items"`
	NextCursor string              `json:"next_cursor"`
}

func TestLocationsTree(t *testing.T) {
	e := newAPI(t)
	const base = "/v1/inventory/locations"
	roomID := e.id(base, map[string]any{"site_id": "paris", "type": "room", "name": "Salle A"})
	furnitureID := e.id(base, map[string]any{"site_id": "paris", "type": "furniture", "name": "Armoire", "parent_id": roomID})
	binID := e.id(base, map[string]any{"site_id": "paris", "type": "bin", "name": "Bac vis", "parent_id": furnitureID})
	other := e.id(base, map[string]any{"site_id": "paris", "type": "room", "name": "Salle B"})
	e.expect(http.StatusConflict, http.MethodPost, base, map[string]any{"site_id": "paris", "type": "room", "name": "salle a"})
	e.expect(http.StatusUnprocessableEntity, http.MethodPost, base, map[string]any{"site_id": "Paris!", "type": "room", "name": "x"})
	e.expect(http.StatusUnprocessableEntity, http.MethodPost, base, map[string]any{"site_id": "paris", "type": "zz", "name": "x"})
	e.expect(http.StatusBadRequest, http.MethodPost, base, "{")

	v := e.expect(http.StatusOK, http.MethodGet, base+"/"+binID, nil).m()
	if anc := v["ancestors"].([]any); len(anc) != 2 {
		t.Fatalf("view %v", v)
	}
	e.expect(http.StatusNotFound, http.MethodGet, base+"/missing", nil)

	var page locationPage
	e.expect(http.StatusOK, http.MethodGet, base+"?site=paris&parent=root", nil).json(&page)
	if len(page.Items) != 2 {
		t.Fatalf("roots %+v", page)
	}
	e.expect(http.StatusOK, http.MethodGet, base+"?under="+roomID, nil).json(&page)
	if len(page.Items) != 2 {
		t.Fatalf("subtree %+v", page)
	}
	e.expect(http.StatusOK, http.MethodGet, base+"?q=armoire&limit=1", nil).json(&page)
	if len(page.Items) != 1 || page.Items[0].ID != furnitureID {
		t.Fatalf("search %+v", page)
	}
	e.expect(http.StatusBadRequest, http.MethodGet, base+"?limit=0", nil)

	up := e.expect(http.StatusOK, http.MethodPatch, base+"/"+furnitureID, map[string]any{"name": "Armoire 1", "description": "métal"}).m()
	if up["name"] != "Armoire 1" {
		t.Fatal(up)
	}
	e.expect(http.StatusBadRequest, http.MethodPatch, base+"/"+furnitureID, "[")
	mv := e.expect(http.StatusOK, http.MethodPost, base+"/"+furnitureID+"/move", map[string]any{"parent_id": other}).m()
	if mv["parent_id"] != other {
		t.Fatal(mv)
	}
	e.expect(http.StatusUnprocessableEntity, http.MethodPost, base+"/"+furnitureID+"/move", map[string]any{"parent_id": binID})
	e.expect(http.StatusBadRequest, http.MethodPost, base+"/"+furnitureID+"/move", "x")

	e.expect(http.StatusConflict, http.MethodDelete, base+"/"+furnitureID, nil)
	e.expect(http.StatusNoContent, http.MethodDelete, base+"/"+binID, nil)
	e.expect(http.StatusNotFound, http.MethodDelete, base+"/"+binID, nil)

	e.authz.Set(PermLocationRead)
	e.expect(http.StatusForbidden, http.MethodPatch, base+"/"+furnitureID, map[string]any{"name": "x"})
	e.expect(http.StatusForbidden, http.MethodPost, base, map[string]any{"site_id": "paris", "type": "room", "name": "C"})
	e.authz.Scopes[PermLocationRead] = authzclient.Scope{Sites: []string{"strasbourg"}}
	e.expect(http.StatusOK, http.MethodGet, base, nil).json(&page)
	if len(page.Items) != 0 {
		t.Fatalf("scope ignored %+v", page)
	}
	e.authz.Set()
	e.authz.Scopes = map[string]authzclient.Scope{}
	e.expect(http.StatusForbidden, http.MethodGet, base, nil)
	e.expect(http.StatusUnprocessableEntity, http.MethodGet, base+"?q="+strings.Repeat("a", 200), nil)
}

func TestLocationTypes(t *testing.T) {
	e := newAPI(t)
	var types struct {
		Items []location.Type `json:"items"`
	}
	e.expect(http.StatusOK, http.MethodGet, "/v1/inventory/sites/paris/location-types", nil).json(&types)
	if len(types.Items) < 4 {
		t.Fatalf("types %+v", types)
	}
	e.expect(http.StatusUnprocessableEntity, http.MethodGet, "/v1/inventory/sites/Bad!/location-types", nil)
	id := e.id("/v1/inventory/sites/paris/location-types", map[string]any{"key": "drawer", "name": "Tiroir", "order": 50})
	e.expect(http.StatusConflict, http.MethodPost, "/v1/inventory/sites/paris/location-types", map[string]any{"key": "drawer", "name": "Tiroir"})
	e.expect(http.StatusUnprocessableEntity, http.MethodPost, "/v1/inventory/sites/paris/location-types", map[string]any{"key": ""})
	up := e.expect(http.StatusOK, http.MethodPatch, "/v1/inventory/location-types/"+id, map[string]any{"name": "Tiroirs", "order": 60}).m()
	if up["name"] != "Tiroirs" || up["key"] != "drawer" {
		t.Fatal(up)
	}
	e.expect(http.StatusNotFound, http.MethodPatch, "/v1/inventory/location-types/missing", map[string]any{"name": "x"})
	loc := e.id("/v1/inventory/locations", map[string]any{"site_id": "paris", "type": "drawer", "name": "T1"})
	e.expect(http.StatusConflict, http.MethodDelete, "/v1/inventory/location-types/"+id, nil)
	e.expect(http.StatusNoContent, http.MethodDelete, "/v1/inventory/locations/"+loc, nil)
	e.authz.Set(PermLocationRead)
	e.expect(http.StatusForbidden, http.MethodDelete, "/v1/inventory/location-types/"+id, nil)
	e.expect(http.StatusForbidden, http.MethodPost, "/v1/inventory/sites/paris/location-types", map[string]any{"key": "x", "name": "X"})
	e.authz.Set(PermLocationUpdate)
	e.expect(http.StatusNoContent, http.MethodDelete, "/v1/inventory/location-types/"+id, nil)
	e.expect(http.StatusNotFound, http.MethodDelete, "/v1/inventory/location-types/"+id, nil)
	e.expect(http.StatusForbidden, http.MethodGet, "/v1/inventory/sites/paris/location-types", nil)
}

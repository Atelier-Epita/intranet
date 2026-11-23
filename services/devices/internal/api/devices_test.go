package api

import (
	"net/http"
	"strings"
	"testing"

	"github.com/Atelier-Epita/intranet/pkg/authzclient"
	"github.com/Atelier-Epita/intranet/pkg/problem"
	"github.com/Atelier-Epita/intranet/services/devices/internal/model"
	"github.com/Atelier-Epita/intranet/services/devices/internal/testenv"
)

const (
	manager  = testenv.Manager
	member   = testenv.Member
	stranger = testenv.Stranger
)

func TestDeviceRoutes(t *testing.T) {
	x := newHarness(t)
	x.authz.Grant(manager, PermCreate, authzclient.Scope{Sites: []string{"paris"}})
	x.authz.Grant(manager, PermRead, all)
	x.authz.Grant(manager, PermUpdate, all)
	x.authz.Grant(manager, PermDelete, all)
	x.authz.Grant(member, PermRead, authzclient.Scope{Sites: []string{"paris"}})

	x.expect(x.call(http.MethodPost, "/v1/devices", "", map[string]any{}), http.StatusUnauthorized, nil)
	x.expect(x.call(http.MethodPost, "/v1/devices", manager, map[string]any{"kind": "cutter", "name": "x"}), http.StatusUnprocessableEntity, nil)
	x.expect(x.call(http.MethodPost, "/v1/devices", member, map[string]any{"kind": "cutter", "name": "x", "site_id": "paris"}), http.StatusForbidden, nil)
	x.expect(x.call(http.MethodPost, "/v1/devices", manager, map[string]any{"kind": "cutter", "name": "x", "site_id": "lyon"}), http.StatusForbidden, nil)
	var created credentials
	x.expect(x.call(http.MethodPost, "/v1/devices", manager, map[string]any{"kind": "printer_3d", "name": "Voron", "site_id": "paris"}), http.StatusCreated, &created)
	if created.APIKey == "" || created.Device.KeyPrefix == "" {
		t.Fatalf("credentials %+v", created)
	}
	id := created.Device.ID
	lyon := x.env.Register(t, model.KindCutter, "lyon")

	var page listPage[model.Device]
	x.expect(x.call(http.MethodGet, "/v1/devices?kind=printer_3d", member, nil), http.StatusOK, &page)
	if len(page.Items) != 1 {
		t.Fatalf("member list: %+v", page)
	}
	x.expect(x.call(http.MethodGet, "/v1/devices?limit=1", manager, nil), http.StatusOK, &page)
	if len(page.Items) != 1 || page.NextCursor == "" {
		t.Fatalf("manager page: %+v", page)
	}
	x.expect(x.call(http.MethodGet, "/v1/devices?kind=robot", manager, nil), http.StatusUnprocessableEntity, nil)
	x.expect(x.call(http.MethodGet, "/v1/devices?limit=0", manager, nil), http.StatusBadRequest, nil)
	x.expect(x.call(http.MethodGet, "/v1/devices/"+lyon.ID, member, nil), http.StatusNotFound, nil)
	x.expect(x.call(http.MethodGet, "/v1/devices/"+id, member, nil), http.StatusOK, nil)
	x.expect(x.call(http.MethodPatch, "/v1/devices/"+id, member, map[string]any{"name": "y"}), http.StatusForbidden, nil)
	var d model.Device
	x.expect(x.call(http.MethodPatch, "/v1/devices/"+id, manager, map[string]any{"name": "Voron 2.4", "version": 1}), http.StatusOK, &d)
	if d.Name != "Voron 2.4" || d.Version != 2 {
		t.Fatalf("patch %+v", d)
	}
	x.expect(x.call(http.MethodPatch, "/v1/devices/"+id, manager, map[string]any{"version": 1}), http.StatusConflict, nil)

	m := testenv.NewMoonraker(t)
	x.expect(x.call(http.MethodPut, "/v1/devices/"+id+"/moonraker", manager, map[string]any{"url": "nope"}), http.StatusUnprocessableEntity, nil)
	x.expect(x.call(http.MethodPut, "/v1/devices/"+id+"/moonraker", manager, map[string]any{"url": m.URL, "enabled": true, "api_key": "s3cret"}), http.StatusOK, &d)
	if !d.Moonraker.HasAPIKey || x.call(http.MethodGet, "/v1/devices/"+id, manager, nil).Body.String() == "" {
		t.Fatalf("moonraker %+v", d.Moonraker)
	}
	if body := x.call(http.MethodGet, "/v1/devices/"+id, manager, nil).Body.String(); strings.Contains(body, "s3cret") || strings.Contains(body, `"api_key"`) {
		t.Fatalf("secret leaked: %s", body)
	}
	var synced map[string]int
	x.expect(x.call(http.MethodPost, "/v1/devices/"+id+"/sync", manager, nil), http.StatusOK, &synced)
	m.Fail = http.StatusInternalServerError
	x.expect(x.call(http.MethodPost, "/v1/devices/"+id+"/sync", manager, nil), http.StatusBadGateway, nil)

	var rotated credentials
	x.expect(x.call(http.MethodPost, "/v1/devices/"+id+"/credentials/rotate", manager, nil), http.StatusOK, &rotated)
	if rotated.APIKey == "" || rotated.APIKey == created.APIKey {
		t.Fatal("rotate")
	}
	x.expect(x.call(http.MethodDelete, "/v1/devices/"+id, member, nil), http.StatusForbidden, nil)
	x.expect(x.call(http.MethodDelete, "/v1/devices/"+id, manager, nil), http.StatusNoContent, nil)
	x.expect(x.call(http.MethodGet, "/v1/devices/"+id, manager, nil), http.StatusNotFound, nil)
	if x.env.Keys.Active(id) != 0 {
		t.Fatal("keys not revoked")
	}
	x.authz.Fail = true
	x.expect(x.call(http.MethodGet, "/v1/devices", manager, nil), http.StatusServiceUnavailable, nil)
}

func TestDeviceCredentialRoutesSurfaceKeyFailures(t *testing.T) {
	x := newHarness(t)
	x.authz.Grant(manager, PermRead, all)
	x.authz.Grant(manager, PermUpdate, all)
	x.authz.Grant(manager, PermDelete, all)
	d := x.env.Register(t, model.KindCutter, "paris")
	unknown := "/v1/devices/01JAAAAAAAAAAAAAAAAAAAAAAA"

	x.expect(x.call(http.MethodPost, unknown+"/credentials/rotate", manager, nil), http.StatusNotFound, nil)
	x.expect(x.call(http.MethodDelete, unknown, manager, nil), http.StatusNotFound, nil)
	x.env.Keys.RotateErr = problem.Unavailable("authz down")
	x.expect(x.call(http.MethodPost, "/v1/devices/"+d.ID+"/credentials/rotate", manager, nil), http.StatusServiceUnavailable, nil)
	x.env.Keys.Err = problem.Unavailable("authz down")
	x.expect(x.call(http.MethodDelete, "/v1/devices/"+d.ID, manager, nil), http.StatusServiceUnavailable, nil)
	if got := x.env.Reload(t, d.ID); got.DeletedAt != nil {
		t.Fatalf("device deleted although its keys were not revoked: %+v", got)
	}
}

package api_test

import (
	"net/http"
	"testing"

	"github.com/Atelier-Epita/intranet/pkg/principal"
)

func TestDeviceKeyRoutes(t *testing.T) {
	c, _ := setup(t)
	devices := &principal.Principal{ID: "devices", Kind: principal.KindService}
	other := &principal.Principal{ID: "projects", Kind: principal.KindService}
	base := "/internal/v1/devices/01DEV/api-keys"
	for _, p := range []*principal.Principal{nil, adminX, other, someKey} {
		if code, _ := c.do(p, http.MethodPost, base, map[string]any{"name": "pi"}); code != http.StatusForbidden && code != http.StatusUnauthorized {
			t.Fatalf("%v issued a device key: %d", p, code)
		}
	}
	if code, _ := c.do(devices, http.MethodPost, "/internal/v1/devices/bad%20id/api-keys", map[string]any{"name": "pi"}); code != http.StatusNotFound {
		t.Fatalf("bad device id: %d", code)
	}
	code, out := c.do(devices, http.MethodPost, base, map[string]any{"name": "pi"})
	if code != http.StatusCreated || out["key"] == nil || out["owner_kind"] != "device" {
		t.Fatalf("create: %d %v", code, out)
	}
	id := out["id"].(string)
	if code, out := c.do(devices, http.MethodGet, base, nil); code != http.StatusOK || len(items(out)) != 1 {
		t.Fatalf("list: %d %v", code, out)
	}
	if code, out := c.do(devices, http.MethodPost, base+"/"+id+"/rotate", nil); code != http.StatusOK || out["key"] == nil {
		t.Fatalf("rotate: %d", code)
	}
	if code, _ := c.do(devices, http.MethodDelete, "/internal/v1/devices/01OTHER/api-keys/"+id, nil); code != http.StatusNotFound {
		t.Fatalf("foreign device key: %d", code)
	}
	if code, _ := c.do(devices, http.MethodDelete, base+"/"+id, nil); code != http.StatusNoContent {
		t.Fatalf("revoke: %d", code)
	}
	c.do(devices, http.MethodPost, base, map[string]any{"name": "pi2"})
	if code, _ := c.do(devices, http.MethodDelete, base, nil); code != http.StatusNoContent {
		t.Fatalf("revoke all: %d", code)
	}
	if code, out := c.do(adminX, http.MethodGet, "/v1/authz/api-keys?owner_kind=device", nil); code != http.StatusOK || len(items(out)) != 2 {
		t.Fatalf("admin list: %d %v", code, out)
	}
}

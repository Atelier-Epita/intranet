package apikeys_test

import (
	"errors"
	"net/http"
	"testing"

	"github.com/Atelier-Epita/intranet/pkg/principal"
	"github.com/Atelier-Epita/intranet/services/authz/internal/apikeys"
	"github.com/Atelier-Epita/intranet/services/authz/internal/model"
	"github.com/Atelier-Epita/intranet/services/authz/internal/testenv"
)

func TestDeviceKeys(t *testing.T) {
	e := testenv.New(t, "")
	devices := testenv.As(apikeys.DeviceIssuer, principal.KindService)
	if _, _, err := e.Keys.Create(testenv.Admin(), principal.OwnerDevice, "d1", apikeys.Input{Name: "pi"}); status(err) != http.StatusForbidden {
		t.Fatalf("user issued a device key: %v", err)
	}
	other := testenv.As("projects", principal.KindService)
	if _, _, err := e.Keys.Create(other, principal.OwnerDevice, "d1", apikeys.Input{Name: "pi"}); status(err) != http.StatusForbidden {
		t.Fatalf("other service issued a device key: %v", err)
	}
	grants := []model.Grant{{Permission: "inventory.item.read", Resource: "atl:inventory:*:item/*"}}
	if _, _, err := e.Keys.Create(devices, principal.OwnerDevice, "d1", apikeys.Input{Name: "pi", Grants: grants}); status(err) != http.StatusUnprocessableEntity {
		t.Fatalf("device key with grants: %v", err)
	}
	k, raw, err := e.Keys.Create(devices, principal.OwnerDevice, "d1", apikeys.Input{Name: "pi"})
	if err != nil || k.OwnerKind != principal.OwnerDevice || len(k.Grants) != 0 {
		t.Fatalf("create: %+v %v", k, err)
	}
	if got, err := e.Keys.Authenticate(devices, raw); err != nil || got.OwnerID != "d1" {
		t.Fatalf("authenticate: %+v %v", got, err)
	}
	if err := e.Keys.RevokeOwner(devices, principal.OwnerDevice, "d1"); err != nil {
		t.Fatal(err)
	}
	if _, err := e.Keys.Authenticate(devices, raw); !errors.Is(err, apikeys.ErrInvalid) {
		t.Fatal("revoked device key accepted")
	}
}

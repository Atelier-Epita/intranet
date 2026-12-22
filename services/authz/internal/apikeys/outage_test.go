package apikeys_test

import (
	"context"
	"errors"
	"strings"
	"testing"

	"github.com/Atelier-Epita/intranet/pkg/principal"
	"github.com/Atelier-Epita/intranet/services/authz/internal/apikeys"
	"github.com/Atelier-Epita/intranet/services/authz/internal/testenv"
)

// TestStoreOutage checks that an outage is neither a success nor an invalid key.
func TestStoreOutage(t *testing.T) {
	e := testenv.New(t, "")
	ctx := testenv.Admin()
	if err := e.Mongo.Disconnect(context.Background()); err != nil {
		t.Fatal(err)
	}
	if _, err := e.Keys.Authenticate(ctx, "atl_abcdefgh_"+strings.Repeat("a", 40)); err == nil || errors.Is(err, apikeys.ErrInvalid) {
		t.Errorf("authenticate: %v", err)
	}
	if err := e.Keys.RevokeOwner(ctx, principal.OwnerUser, "u1"); err == nil {
		t.Error("revoke owner: no error during outage")
	}
}

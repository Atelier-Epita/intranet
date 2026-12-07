package apikeys_test

import (
	"context"
	"testing"

	"github.com/Atelier-Epita/intranet/pkg/principal"
	"github.com/Atelier-Epita/intranet/services/authz/internal/apikeys"
	"github.com/Atelier-Epita/intranet/services/authz/internal/store"
	"github.com/Atelier-Epita/intranet/services/authz/internal/testenv"
)

// TestStoreOutage checks that every operation reports a database outage.
func TestStoreOutage(t *testing.T) {
	e := testenv.New(t, "")
	ctx := testenv.Admin()
	if err := e.Mongo.Disconnect(context.Background()); err != nil {
		t.Fatal(err)
	}
	for name, call := range map[string]func() error{
		"create": func() error {
			_, _, err := e.Keys.Create(ctx, principal.OwnerUser, "u1", apikeys.Input{Name: "k"})
			return err
		},
		"get":          func() error { _, err := e.Keys.Get(ctx, "k1"); return err },
		"rotate":       func() error { _, _, err := e.Keys.Rotate(ctx, "k1"); return err },
		"revoke":       func() error { _, err := e.Keys.Revoke(ctx, "k1"); return err },
		"revoke owner": func() error { return e.Keys.RevokeOwner(ctx, principal.OwnerUser, "u1") },
		"list":         func() error { _, err := e.Keys.List(ctx, store.KeyFilter{}, "", 5); return err },
		"authenticate": func() error { _, err := e.Keys.Authenticate(ctx, "atl_nope"); return err },
	} {
		if err := call(); err == nil {
			t.Errorf("%s: no error during outage", name)
		}
	}
}

// Package testenv wires the authz services on MongoDB and Permify for integration tests.
package testenv

import (
	"context"
	"io"
	"log/slog"
	"testing"

	"github.com/Atelier-Epita/intranet/pkg/mongox/mongotest"
	"github.com/Atelier-Epita/intranet/pkg/principal"
	"github.com/Atelier-Epita/intranet/services/authz/internal/apikeys"
	"github.com/Atelier-Epita/intranet/services/authz/internal/authorizer"
	"github.com/Atelier-Epita/intranet/services/authz/internal/permify"
	"github.com/Atelier-Epita/intranet/services/authz/internal/permify/permifytest"
	"github.com/Atelier-Epita/intranet/services/authz/internal/roles"
	"github.com/Atelier-Epita/intranet/services/authz/internal/store"
	"github.com/Atelier-Epita/intranet/services/authz/internal/tuples"
)

// Pepper is the API key pepper used in tests.
const Pepper = "test-pepper"

// Env holds wired services.
type Env struct {
	Store   *store.Store
	Permify *permify.Client
	Sync    *tuples.Syncer
	Roles   *roles.Service
	Keys    *apikeys.Service
	Authz   *authorizer.Authorizer
	Log     *slog.Logger
}

// New starts MongoDB and Permify (or uses MONGO_TEST_URI / PERMIFY_TEST_ADDR) and wires
// the services; defaultRole is the DEFAULT_ROLE_FOR_USERS setting. It skips in -short mode.
func New(t testing.TB, defaultRole string) *Env {
	t.Helper()
	client, db := mongotest.Start(t)
	st := store.New(client, db)
	if err := st.EnsureIndexes(context.Background()); err != nil {
		t.Fatal(err)
	}
	pc := permifytest.Start(t)
	log := slog.New(slog.NewTextHandler(io.Discard, nil))
	sync := tuples.New(pc, st, log)
	rs := roles.New(st, sync)
	return &Env{
		Store: st, Permify: pc, Sync: sync, Roles: rs, Keys: apikeys.New(st, sync, rs, Pepper),
		Authz: authorizer.New(st, pc, authorizer.Options{DefaultRole: defaultRole}), Log: log,
	}
}

// As returns a context acting as the given principal.
func As(id string, kind principal.Kind) context.Context {
	return principal.WithContext(context.Background(), principal.Principal{ID: id, Kind: kind})
}

// Admin returns a context acting as a user.
func Admin() context.Context { return As("admin", principal.KindUser) }

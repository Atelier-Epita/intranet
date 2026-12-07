// Package testenv wires the authz services on MongoDB and Permify for integration tests.
package testenv

import (
	"context"
	"io"
	"log/slog"
	"testing"

	"go.mongodb.org/mongo-driver/v2/mongo"

	"github.com/Atelier-Epita/intranet/pkg/cryptox"
	"github.com/Atelier-Epita/intranet/pkg/mongox/mongotest"
	"github.com/Atelier-Epita/intranet/pkg/principal"
	"github.com/Atelier-Epita/intranet/services/authz/internal/apikeys"
	"github.com/Atelier-Epita/intranet/services/authz/internal/authorizer"
	"github.com/Atelier-Epita/intranet/services/authz/internal/mfa"
	"github.com/Atelier-Epita/intranet/services/authz/internal/permify"
	"github.com/Atelier-Epita/intranet/services/authz/internal/permify/permifytest"
	"github.com/Atelier-Epita/intranet/services/authz/internal/roles"
	"github.com/Atelier-Epita/intranet/services/authz/internal/store"
	"github.com/Atelier-Epita/intranet/services/authz/internal/tuples"
)

// Test settings.
const (
	// Pepper is the API key pepper.
	Pepper = "test-pepper"
	// RPID and Origin are the WebAuthn relying party.
	RPID   = "localhost"
	Origin = "http://localhost:3000"
)

// Env holds wired services.
type Env struct {
	// Mongo is the database client; tests disconnect it to simulate an outage.
	Mongo   *mongo.Client
	Store   *store.Store
	Permify *permify.Client
	Sync    *tuples.Syncer
	Roles   *roles.Service
	Keys    *apikeys.Service
	Authz   *authorizer.Authorizer
	MFA     *mfa.Service
	Keyring *cryptox.Keyring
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
	kek, err := cryptox.NewAESKEK(make([]byte, 32))
	if err != nil {
		t.Fatal(err)
	}
	keyring := cryptox.NewKeyring(db, kek)
	m, err := mfa.New(st, keyring, mfa.Config{RPID: RPID, RPName: "L'Atelier", Origins: []string{Origin}})
	if err != nil {
		t.Fatal(err)
	}
	return &Env{
		Mongo: client, Store: st, Permify: pc, Sync: sync, Roles: rs, Keys: apikeys.New(st, sync, rs, Pepper),
		Authz: authorizer.New(st, pc, authorizer.Options{DefaultRole: defaultRole}), MFA: m, Keyring: keyring, Log: log,
	}
}

// As returns a context acting as the given principal.
func As(id string, kind principal.Kind) context.Context {
	return principal.WithContext(context.Background(), principal.Principal{ID: id, Kind: kind})
}

// Admin returns a context acting as a user.
func Admin() context.Context { return As("admin", principal.KindUser) }

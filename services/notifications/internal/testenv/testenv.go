// Package testenv builds a notifications environment on a test MongoDB.
package testenv

import (
	"context"
	"testing"
	"time"

	"go.mongodb.org/mongo-driver/v2/bson"
	"go.mongodb.org/mongo-driver/v2/mongo"

	"github.com/Atelier-Epita/intranet/pkg/cryptox"
	"github.com/Atelier-Epita/intranet/pkg/mongox/mongotest"
	"github.com/Atelier-Epita/intranet/pkg/principal"
	"github.com/Atelier-Epita/intranet/pkg/testkit"
	"github.com/Atelier-Epita/intranet/services/notifications/internal/broadcasts"
	"github.com/Atelier-Epita/intranet/services/notifications/internal/dispatch"
	"github.com/Atelier-Epita/intranet/services/notifications/internal/inbox"
	"github.com/Atelier-Epita/intranet/services/notifications/internal/model"
	"github.com/Atelier-Epita/intranet/services/notifications/internal/prefs"
	"github.com/Atelier-Epita/intranet/services/notifications/internal/store"
	"github.com/Atelier-Epita/intranet/services/notifications/internal/webhooks"
)

// Test users (Keycloak IDs).
const (
	Alice = "00000000-0000-4000-8000-0000000000a1"
	Bob   = "00000000-0000-4000-8000-0000000000b2"
	Carol = "00000000-0000-4000-8000-0000000000c3"
)

// testKEK is a base64 32-byte key for tests only.
const testKEK = "dGVzdC1vbmx5LWtleS1lbmNyeXB0aW9uLWtleS0zMmI="

// Env groups the services wired on a fresh database.
type Env struct {
	testkit.Outbox
	Store      *store.Store
	Keys       *cryptox.Keyring
	Clock      *testkit.Clock
	Prefs      *prefs.Service
	Dispatcher *dispatch.Dispatcher
	Webhooks   *webhooks.Service
	Inbox      *inbox.Service
	Broadcasts *broadcasts.Service
}

// New starts MongoDB (skipped with -short) and wires the services.
func New(t testing.TB) *Env {
	t.Helper()
	client, db := mongotest.Start(t)
	st := store.New(client, db)
	if err := st.EnsureIndexes(context.Background()); err != nil {
		t.Fatal(err)
	}
	kek, err := cryptox.NewAESKEKFromBase64(testKEK)
	if err != nil {
		t.Fatal(err)
	}
	clock := testkit.NewClock(time.Date(2026, 10, 7, 10, 0, 0, 0, time.UTC))
	keys := cryptox.NewKeyring(db, kek)
	p := &prefs.Service{Store: st, Clock: clock.Now}
	return &Env{
		Outbox: testkit.Outbox{DB: db}, Store: st, Keys: keys, Clock: clock, Prefs: p,
		Dispatcher: &dispatch.Dispatcher{Store: st, Prefs: p, Clock: clock.Now},
		Webhooks:   &webhooks.Service{Store: st, Keys: keys, Clock: clock.Now, AllowHTTP: true},
		Inbox:      &inbox.Service{Store: st, Clock: clock.Now},
		Broadcasts: &broadcasts.Service{Store: st, Clock: clock.Now},
	}
}

// Service returns ctx carrying the notifications service principal.
func Service() context.Context { return principal.ServiceContext(context.Background(), model.Service) }

// Count returns the number of documents of a collection matching filter.
func Count(t testing.TB, c *mongo.Collection, filter bson.D) int64 {
	t.Helper()
	n, err := c.CountDocuments(context.Background(), filter)
	if err != nil {
		t.Fatal(err)
	}
	return n
}

// Package testenv builds a bank-sync environment on a test MongoDB with the mock provider and a
// scriptable fake one.
package testenv

import (
	"context"
	"testing"
	"time"

	"go.mongodb.org/mongo-driver/v2/bson"

	"github.com/Atelier-Epita/intranet/pkg/cryptox"
	"github.com/Atelier-Epita/intranet/pkg/mongox"
	"github.com/Atelier-Epita/intranet/pkg/mongox/mongotest"
	"github.com/Atelier-Epita/intranet/pkg/outbox"
	"github.com/Atelier-Epita/intranet/pkg/principal"
	"github.com/Atelier-Epita/intranet/pkg/testkit"
	"github.com/Atelier-Epita/intranet/services/bank-sync/internal/bank"
	"github.com/Atelier-Epita/intranet/services/bank-sync/internal/provider"
	"github.com/Atelier-Epita/intranet/services/bank-sync/internal/provider/mock"
	"github.com/Atelier-Epita/intranet/services/bank-sync/internal/store"
)

// Test users (Keycloak IDs).
const (
	Treasurer = "00000000-0000-4000-8000-0000000000a1"
	Reader    = "00000000-0000-4000-8000-0000000000b2"
	Stranger  = "00000000-0000-4000-8000-0000000000c3"
)

// testKEK is a base64 32-byte key for tests only.
const testKEK = "dGVzdC1vbmx5LWtleS1lbmNyeXB0aW9uLWtleS0zMmI="

// Env groups the services wired on a fresh database.
type Env struct {
	testkit.Outbox
	Store *store.Store
	Bank  *bank.Service
	Keys  *cryptox.Keyring
	KEK   cryptox.KEK
	Fake  *Fake
	Clock *testkit.Clock
}

// Settings are the synchronisation settings of the environment.
var Settings = bank.Settings{
	RedirectURL: "http://localhost:3000/finance/bank/callback", ConsentDuration: 90 * 24 * time.Hour,
	Lookback: 30 * 24 * time.Hour, Overlap: 3 * 24 * time.Hour, ExpiringNotice: 7 * 24 * time.Hour, StateTTL: time.Hour,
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
	fake := &Fake{Txs: map[string][]provider.Transaction{}, SessionSecret: "session-secret"}
	keys := cryptox.NewKeyring(db, kek)
	return &Env{
		Outbox: testkit.Outbox{DB: db}, Store: st, Keys: keys, KEK: kek, Fake: fake, Clock: clock,
		Bank: &bank.Service{Store: st, Keys: keys, KEK: kek, Providers: provider.NewRegistry(&mock.Mock{Clock: clock.Now}, fake), Settings: Settings,
			Log: testkit.Logger(), Clock: clock.Now},
	}
}

// Service returns ctx carrying the bank-sync service principal.
func Service() context.Context { return principal.ServiceContext(context.Background(), store.Service) }

// Connect creates an active mock connection in site.
func (e *Env) Connect(t testing.TB, site string) bank.Connection {
	t.Helper()
	c, err := e.Bank.Create(testkit.As(Treasurer), bank.Input{SiteID: site, Provider: mock.Name, Name: "Banque " + site})
	if err != nil {
		t.Fatal(err)
	}
	return c
}

// Reload returns the stored connection.
func (e *Env) Reload(t testing.TB, id string) bank.Connection {
	t.Helper()
	c, found, err := mongox.Get[bank.Connection](context.Background(), e.Store.Connections, mongox.ByID(id))
	if err != nil || !found {
		t.Fatalf("reload %s: %v %v", id, found, err)
	}
	return c
}

// Never is a validator no document satisfies: Reject(t, coll, Never) fails every write to coll.
var Never = bson.D{{Key: "$expr", Value: false}}

// Reject makes the writes to an existing collection that do not satisfy validator fail.
func (e *Env) Reject(t testing.TB, collection string, validator bson.D) {
	t.Helper()
	cmd := bson.D{{Key: "collMod", Value: collection}, {Key: "validator", Value: validator}, {Key: "validationAction", Value: "error"}}
	if err := e.Store.DB.RunCommand(context.Background(), cmd).Err(); err != nil {
		t.Fatal(err)
	}
}

// RejectTopic makes the outbox refuse the messages of topic.
func (e *Env) RejectTopic(t testing.TB, topic string) {
	t.Helper()
	e.Reject(t, outbox.Collection, bson.D{{Key: "topic", Value: bson.D{{Key: "$ne", Value: topic}}}})
}

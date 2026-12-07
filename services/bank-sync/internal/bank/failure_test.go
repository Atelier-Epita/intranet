package bank_test

import (
	"context"
	"errors"
	"testing"
	"time"

	"github.com/Atelier-Epita/intranet/pkg/cryptox"
	"github.com/Atelier-Epita/intranet/services/bank-sync/internal/bank"
	"github.com/Atelier-Epita/intranet/services/bank-sync/internal/provider"
	"github.com/Atelier-Epita/intranet/services/bank-sync/internal/testenv"
)

var errDown = errors.New("down")

// flakyKeys fails the selected keyring operations.
type flakyKeys struct {
	*cryptox.Keyring
	seal, open, shred bool
}

func (k flakyKeys) SealString(ctx context.Context, subject, s string) (string, error) {
	if k.seal {
		return "", errDown
	}
	return k.Keyring.SealString(ctx, subject, s)
}

func (k flakyKeys) OpenString(ctx context.Context, subject, sealed string) (string, error) {
	if k.open {
		return "", errDown
	}
	return k.Keyring.OpenString(ctx, subject, sealed)
}

func (k flakyKeys) Shred(ctx context.Context, subject string) error {
	if k.shred {
		return errDown
	}
	return k.Keyring.Shred(ctx, subject)
}

func pending(t *testing.T, e *testenv.Env) bank.Connection {
	t.Helper()
	c, err := e.Bank.Create(testenv.As(testenv.Treasurer), bank.Input{SiteID: "paris", Provider: testenv.FakeName, Name: "LCL",
		Institution: &provider.Institution{Name: "LCL", Country: "FR"}})
	if err != nil {
		t.Fatal(err)
	}
	return c
}

func TestKeyringFailures(t *testing.T) {
	e := testenv.New(t)
	ctx := testenv.As(testenv.Treasurer)
	active := e.Connect(t, "paris")
	waiting := pending(t, e)
	state := e.Fake.LastStart.State

	e.Bank.Keys = flakyKeys{Keyring: e.Keys, seal: true}
	if _, err := e.Bank.Create(ctx, bank.Input{SiteID: "paris", Provider: "mock", Name: "x"}); status(err) != 503 {
		t.Fatalf("create: %v", err)
	}
	if _, err := e.Bank.Callback(ctx, waiting, "ok", state); status(err) != 503 {
		t.Fatalf("callback: %v", err)
	}

	e.Bank.Keys = flakyKeys{Keyring: e.Keys, open: true}
	if _, err := e.Bank.Sync(ctx, active); status(err) != 503 {
		t.Fatalf("sync: %v", err)
	}

	e.Bank.Keys = flakyKeys{Keyring: e.Keys, shred: true}
	if err := e.Bank.Delete(ctx, active); status(err) != 503 {
		t.Fatalf("delete: %v", err)
	}
}

func TestStoreDown(t *testing.T) {
	e := testenv.New(t)
	active := e.Connect(t, "paris")
	ctx := testenv.Service()
	if err := e.Store.Client.Disconnect(ctx); err != nil {
		t.Fatal(err)
	}
	const id = "01M4B54TZCHB99WWN4Z6EG29Y4"
	if _, err := e.Bank.Connection(ctx, id); status(err) != 503 {
		t.Fatalf("connection: %v", err)
	}
	if _, err := e.Bank.Account(ctx, id); status(err) != 503 {
		t.Fatalf("account: %v", err)
	}
	if _, err := e.Bank.Connections(ctx, bank.ConnectionFilter{Scope: all}, "", 10); status(err) != 503 {
		t.Fatalf("connections: %v", err)
	}
	if _, err := e.Bank.Accounts(ctx, bank.AccountFilter{Scope: all}, "", 10); status(err) != 503 {
		t.Fatalf("accounts: %v", err)
	}
	if _, err := e.Bank.Transactions(ctx, bank.TxFilter{Scope: all}, nil, 10); status(err) != 503 {
		t.Fatalf("transactions: %v", err)
	}
	if _, err := e.Bank.Sync(ctx, active); status(err) != 503 {
		t.Fatalf("sync: %v", err)
	}
	if _, err := e.Bank.CheckConsents(ctx); status(err) != 503 {
		t.Fatalf("consents: %v", err)
	}
	if _, err := e.Bank.SyncDue(ctx); status(err) != 503 {
		t.Fatalf("sync due: %v", err)
	}
}

func TestSyncWriteFailures(t *testing.T) {
	account := []provider.Account{{Ref: "a1", Name: "Courant", Currency: "EUR"}}
	day := time.Date(2026, 10, 1, 0, 0, 0, 0, time.UTC)
	cases := []struct {
		name   string
		status int
		setup  func(*testing.T, *testenv.Env)
	}{
		{"accounts", 503, func(t *testing.T, e *testenv.Env) { e.Reject(t, e.Store.Accounts.Name(), testenv.Never) }},
		{"transactions", 503, func(t *testing.T, e *testenv.Env) { e.Reject(t, e.Store.Transactions.Name(), testenv.Never) }},
		{"events", 503, func(t *testing.T, e *testenv.Env) { e.RejectTopic(t, bank.TransactionTopic) }},
		{"provider", 502, func(_ *testing.T, e *testenv.Env) { e.Fake.TxErr = errDown }},
		{"outcome", 503, func(t *testing.T, e *testenv.Env) { e.Reject(t, e.Store.Connections.Name(), testenv.Never) }},
	}
	for _, tc := range cases {
		t.Run(tc.name, func(t *testing.T) {
			e := testenv.New(t)
			c := fakeConnection(t, e)
			e.Fake.Accs = account
			e.Fake.Txs["a1"] = []provider.Transaction{{ID: "T1", BookingDate: day, AmountCents: 100, Currency: "EUR"}}
			tc.setup(t, e)
			if _, err := e.Bank.Sync(testenv.Service(), c); status(err) != tc.status {
				t.Fatalf("sync: %v", err)
			}
		})
	}
}

func TestSyncDueOutcomeFailure(t *testing.T) {
	e := testenv.New(t)
	e.Connect(t, "paris")
	e.Reject(t, e.Store.Connections.Name(), testenv.Never)
	if _, err := e.Bank.SyncDue(testenv.Service()); status(err) != 503 {
		t.Fatalf("sync due: %v", err)
	}
}

func TestConsentChecks(t *testing.T) {
	e := testenv.New(t)
	fakeConnection(t, e)
	if n, err := e.Bank.CheckConsents(testenv.Service()); err != nil || n != 0 {
		t.Fatalf("connection without expiry: %d %v", n, err)
	}
	e.Connect(t, "paris")
	e.Clock.Advance(100 * 24 * time.Hour)
	e.Reject(t, e.Store.Connections.Name(), testenv.Never)
	if _, err := e.Bank.CheckConsents(testenv.Service()); status(err) != 503 {
		t.Fatalf("expire: %v", err)
	}
}

func TestCreateFailsWhenEventRejected(t *testing.T) {
	e := testenv.New(t)
	e.Connect(t, "paris")
	e.RejectTopic(t, bank.ConnectionTopic)
	if _, err := e.Bank.Create(testenv.As(testenv.Treasurer), bank.Input{SiteID: "paris", Provider: "mock", Name: "x"}); status(err) != 503 {
		t.Fatalf("create: %v", err)
	}
}

func TestCallbackFailsWhenEventRejected(t *testing.T) {
	e := testenv.New(t)
	c := pending(t, e)
	e.RejectTopic(t, bank.ConnectionTopic)
	if _, err := e.Bank.Callback(testenv.As(testenv.Treasurer), c, "ok", e.Fake.LastStart.State); status(err) != 503 {
		t.Fatalf("callback: %v", err)
	}
}

func TestCallbackKeepsServingWhenOldSessionNotRevoked(t *testing.T) {
	e := testenv.New(t)
	ctx := testenv.As(testenv.Treasurer)
	c, err := e.Bank.Callback(ctx, pending(t, e), "ok", e.Fake.LastStart.State)
	if err != nil {
		t.Fatal(err)
	}
	re, err := e.Bank.Reconnect(ctx, c)
	if err != nil {
		t.Fatal(err)
	}
	e.Fake.SessionSecret, e.Fake.RevokeErr = "renewed-secret", errDown
	if _, err := e.Bank.Callback(ctx, re, "ok", e.Fake.LastStart.State); err != nil {
		t.Fatalf("callback: %v", err)
	}
	if len(e.Fake.Revoked) != 1 || e.Fake.Revoked[0] != "session-secret" {
		t.Fatalf("revoked %v", e.Fake.Revoked)
	}
}

func TestReconnectFailures(t *testing.T) {
	e := testenv.New(t)
	ctx := testenv.As(testenv.Treasurer)
	c := pending(t, e)
	gone := c
	gone.Provider = "gone"
	if _, err := e.Bank.Reconnect(ctx, gone); status(err) != 409 {
		t.Fatalf("disabled: %v", err)
	}
	e.Fake.StartErr = errDown
	if _, err := e.Bank.Reconnect(ctx, c); status(err) != 502 {
		t.Fatalf("provider: %v", err)
	}
}

func TestSystemClock(t *testing.T) {
	e := testenv.New(t)
	e.Bank.Now = nil
	if c := e.Connect(t, "paris"); time.Since(c.CreatedAt) > time.Minute {
		t.Fatalf("created at %v", c.CreatedAt)
	}
}

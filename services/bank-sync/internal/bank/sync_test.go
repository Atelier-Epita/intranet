package bank_test

import (
	"context"
	"encoding/json"
	"errors"
	"fmt"
	"testing"
	"time"

	"github.com/Atelier-Epita/intranet/pkg/authzclient"
	"github.com/Atelier-Epita/intranet/pkg/lease"
	"github.com/Atelier-Epita/intranet/pkg/problem"
	"github.com/Atelier-Epita/intranet/pkg/testkit"
	"github.com/Atelier-Epita/intranet/services/bank-sync/internal/bank"
	"github.com/Atelier-Epita/intranet/services/bank-sync/internal/provider"
	"github.com/Atelier-Epita/intranet/services/bank-sync/internal/testenv"
)

var all = authzclient.Scope{All: true}

func TestSyncMock(t *testing.T) {
	e := testenv.New(t)
	c := e.Connect(t, "paris")
	ctx := testenv.Service()
	res, err := e.Bank.Sync(ctx, c)
	if err != nil || res.Accounts != 2 || res.Imported == 0 {
		t.Fatalf("sync %+v %v", res, err)
	}
	evs := e.Published(t, bank.TransactionTopic, bank.EventTxImported)
	if len(evs) != res.Imported {
		t.Fatalf("events %d, imported %d", len(evs), res.Imported)
	}
	var data map[string]any
	if err := json.Unmarshal(evs[0].Data, &data); err != nil {
		t.Fatal(err)
	}
	for _, k := range []string{"transaction_id", "account_id", "site_id", "amount_cents", "currency", "booking_date", "counterparty", "remittance"} {
		if _, ok := data[k]; !ok {
			t.Fatalf("missing %s in %v", k, data)
		}
	}
	if len(data) != 8 || evs[0].Site != "paris" || evs[0].Subject != data["transaction_id"] {
		t.Fatalf("payload %v", data)
	}
	again, err := e.Bank.Sync(ctx, c)
	if err != nil || again.Imported != 0 {
		t.Fatalf("dedup %+v %v", again, err)
	}
	e.Clock.Advance(5 * 24 * time.Hour)
	later, _ := e.Bank.Sync(ctx, c)
	accs, _ := e.Bank.Accounts(ctx, bank.AccountFilter{Scope: all}, "", 10)
	if len(accs) != 2 || accs[0].IBANMasked == "" || len([]rune(accs[0].IBANMasked)) != 9 || accs[0].Balance == nil ||
		accs[0].SyncedUntil.Format(time.DateOnly) != "2026-10-12" {
		t.Fatalf("accounts %+v", accs)
	}
	total := len(e.Published(t, bank.TransactionTopic, bank.EventTxImported))
	if total != res.Imported+later.Imported || len(e.Audits(t, "bank.connection.sync")) != 3 || len(e.Audits(t, "bank.account.sync")) != 6 {
		t.Fatalf("total %d", total)
	}
	if r := e.Reload(t, c.ID); r.LastSyncAt == nil || r.LastSyncError != "" {
		t.Fatalf("connection %+v", r)
	}
}

func fakeConnection(t *testing.T, e *testenv.Env) bank.Connection {
	t.Helper()
	ctx := testkit.As(testenv.Treasurer)
	c, err := e.Bank.Create(ctx, bank.Input{SiteID: "lyon", Provider: testenv.FakeName, Name: "LCL"})
	if err != nil {
		t.Fatal(err)
	}
	c, err = e.Bank.Callback(ctx, c, "ok", e.Fake.LastStart.State)
	if err != nil {
		t.Fatal(err)
	}
	return c
}

func TestSyncWindowsAndBatches(t *testing.T) {
	e := testenv.New(t)
	c := fakeConnection(t, e)
	day := time.Date(2026, 10, 1, 0, 0, 0, 0, time.UTC)
	vd := day.AddDate(0, 0, 1)
	e.Fake.Accs = []provider.Account{{Ref: "a1", Name: "Courant", IBAN: "FR7630002005500000157845Z02", Currency: "EUR",
		Balance: &provider.Balance{AmountCents: 100, Currency: "EUR", Type: "CLBD", At: day}}}
	txs := make([]provider.Transaction, 0, 502)
	for i := range 501 {
		txs = append(txs, provider.Transaction{ID: fmt.Sprintf("T%03d", i), BookingDate: day.AddDate(0, 0, -(i % 20)), AmountCents: int64(i + 1), Currency: "EUR"})
	}
	txs = append(txs, provider.Transaction{ID: "T000", BookingDate: day}, provider.Transaction{ID: ""})
	txs[0].ValueDate = &vd
	e.Fake.Txs["a1"] = txs
	res, err := e.Bank.Sync(testenv.Service(), c)
	if err != nil || res.Imported != 501 {
		t.Fatalf("sync %+v %v", res, err)
	}
	w := e.Fake.Windows[0]
	if w[1].Format(time.DateOnly) != "2026-10-07" || w[0].Format(time.DateOnly) != "2026-09-07" {
		t.Fatalf("first window %v", w)
	}
	if _, err := e.Bank.Sync(testenv.Service(), c); err != nil {
		t.Fatal(err)
	}
	if w := e.Fake.Windows[1]; w[0].Format(time.DateOnly) != "2026-10-04" {
		t.Fatalf("overlap window %v", w)
	}
	accs, _ := e.Bank.Accounts(context.Background(), bank.AccountFilter{Scope: all}, "", 10)
	if accs[0].IBANMasked != "•••• 5Z02" || accs[0].Balance.AmountCents != 100 {
		t.Fatalf("account %+v", accs[0])
	}
	got, _ := e.Bank.Transactions(context.Background(), bank.TxFilter{Scope: all, From: "2026-10-01", To: "2026-10-01"}, nil, 100)
	if len(got) != 26 || got[len(got)-1].ProviderID != "T000" || got[len(got)-1].ValueDate != "2026-10-02" {
		t.Fatalf("day transactions %d %+v", len(got), got[len(got)-1])
	}
}

func TestSyncErrors(t *testing.T) {
	e := testenv.New(t)
	c := fakeConnection(t, e)
	ctx := testenv.Service()
	l := lease.New(e.Store.DB, "bank-sync-connection-"+c.ID, time.Minute)
	if ok, _ := l.Acquire(context.Background()); !ok {
		t.Fatal("lease")
	}
	if _, err := e.Bank.Sync(ctx, c); problem.From(err).Code != "sync_in_progress" {
		t.Fatalf("lease: %v", err)
	}
	_ = l.Release(context.Background())
	e.Fake.Err = errors.New("timeout")
	if _, err := e.Bank.Sync(ctx, c); status(err) != 502 || e.Reload(t, c.ID).LastSyncError != bank.SyncErrUnavailable {
		t.Fatalf("unavailable: %v", err)
	}
	e.Fake.Err = provider.ErrCredentials
	if _, err := e.Bank.Sync(ctx, c); problem.From(err).Code != "credentials_rejected" || e.Reload(t, c.ID).Status != bank.StatusError {
		t.Fatalf("credentials: %v", err)
	}
	if _, err := e.Bank.Sync(ctx, e.Reload(t, c.ID)); problem.From(err).Code != "not_active" {
		t.Fatalf("not active: %v", err)
	}
	c2 := fakeConnection(t, e)
	e.Fake.Err = provider.ErrConsent
	if _, err := e.Bank.Sync(ctx, c2); problem.From(err).Code != "consent_expired" || e.Reload(t, c2.ID).Status != bank.StatusExpired {
		t.Fatalf("consent: %v", err)
	}
	if len(e.Published(t, bank.ConnectionTopic, bank.EventConsentExpired)) != 1 {
		t.Fatal("expired event")
	}
	c3 := fakeConnection(t, e)
	c3.Provider = "gone"
	if _, err := e.Bank.Sync(ctx, c3); problem.From(err).Code != "provider_disabled" {
		t.Fatalf("disabled: %v", err)
	}
}

func TestConsentsAndSyncDue(t *testing.T) {
	e := testenv.New(t)
	exp := e.Clock.Now().AddDate(0, 0, 10)
	e.Fake.Expires = &exp
	c := fakeConnection(t, e)
	e.Connect(t, "paris")
	ctx := testenv.Service()
	if n, err := e.Bank.CheckConsents(ctx); err != nil || n != 0 {
		t.Fatalf("too early %d %v", n, err)
	}
	e.Clock.Advance(4 * 24 * time.Hour)
	for range 2 {
		if _, err := e.Bank.CheckConsents(ctx); err != nil {
			t.Fatal(err)
		}
	}
	if len(e.Published(t, bank.ConnectionTopic, bank.EventConsentExpiring)) != 1 || e.Reload(t, c.ID).ExpiringNotifiedAt == nil {
		t.Fatal("expiring once")
	}
	n, err := e.Bank.SyncDue(ctx)
	if err != nil || n == 0 {
		t.Fatalf("sync due %d %v", n, err)
	}
	e.Fake.Err = errors.New("down")
	if _, err := e.Bank.SyncDue(ctx); err != nil {
		t.Fatalf("provider failure stops the run: %v", err)
	}
	e.Clock.Advance(7 * 24 * time.Hour)
	if n, _ := e.Bank.CheckConsents(ctx); n != 1 || e.Reload(t, c.ID).Status != bank.StatusExpired {
		t.Fatalf("expired %d", n)
	}
	if len(e.Published(t, bank.ConnectionTopic, bank.EventConsentExpired)) != 1 || len(e.Audits(t, "bank.connection.expire")) != 1 {
		t.Fatal("expired event")
	}
}

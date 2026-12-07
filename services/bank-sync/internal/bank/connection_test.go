package bank_test

import (
	"context"
	"errors"
	"strings"
	"testing"
	"time"

	"github.com/Atelier-Epita/intranet/pkg/cryptox"
	"github.com/Atelier-Epita/intranet/pkg/problem"
	"github.com/Atelier-Epita/intranet/services/bank-sync/internal/bank"
	"github.com/Atelier-Epita/intranet/services/bank-sync/internal/provider"
	"github.com/Atelier-Epita/intranet/services/bank-sync/internal/testenv"
)

func status(err error) int { return problem.From(err).Status }

func TestCreateValidation(t *testing.T) {
	e := testenv.New(t)
	ctx := testenv.As(testenv.Treasurer)
	bad := []bank.Input{
		{SiteID: "Paris!", Provider: "mock", Name: "x"},
		{SiteID: "paris", Provider: "mock", Name: " "},
		{SiteID: "paris", Provider: "nope", Name: "x"},
		{SiteID: "paris", Provider: "mock", Name: "x", Institution: &provider.Institution{Name: "LCL", Country: "FRA"}},
	}
	for _, in := range bad {
		if _, err := e.Bank.Create(ctx, in); status(err) != 422 {
			t.Fatalf("%+v: %v", in, err)
		}
	}
	e.Fake.StartErr = provider.ErrCredentials
	if _, err := e.Bank.Create(ctx, bank.Input{SiteID: "paris", Provider: testenv.FakeName, Name: "x"}); status(err) != 422 {
		t.Fatalf("credentials: %v", err)
	}
	for _, perr := range []error{provider.ErrInput, provider.ErrConsent, errors.New("down")} {
		e.Fake.StartErr = perr
		if _, err := e.Bank.Create(ctx, bank.Input{SiteID: "paris", Provider: testenv.FakeName, Name: "x"}); err == nil {
			t.Fatalf("%v accepted", perr)
		}
	}
}

func TestCreateTokenProvider(t *testing.T) {
	e := testenv.New(t)
	c := e.Connect(t, "paris")
	if c.Status != bank.StatusActive || c.ExpiresAt == nil || c.CreatedBy != testenv.Treasurer || c.AuthURL != "" {
		t.Fatalf("connection %+v", c)
	}
	stored := e.Reload(t, c.ID)
	if !strings.HasPrefix(stored.Secret, "v1:") || strings.Contains(stored.Secret, "mock-") {
		t.Fatalf("secret not sealed: %q", stored.Secret)
	}
	if got, err := e.Keys.OpenString(context.Background(), c.ID, stored.Secret); err != nil || got != "mock-"+c.ID {
		t.Fatalf("open %q %v", got, err)
	}
	evs := e.Published(t, bank.ConnectionTopic, bank.EventCreated)
	if len(evs) != 1 || evs[0].Subject != c.ID || evs[0].Site != "paris" || len(e.Audits(t, "bank.connection.create")) != 1 {
		t.Fatalf("events %+v", evs)
	}
	for _, raw := range e.RawOutbox(t) {
		if strings.Contains(string(raw), "mock-"+c.ID) || strings.Contains(string(raw), stored.Secret) {
			t.Fatal("secret in outbox")
		}
	}
	if c.ARN().String() != "atl:finance:paris:connection/"+c.ID || bank.SiteARN("paris").String() != "atl:settings:paris:site/paris" {
		t.Fatal("arns")
	}
}

func TestRedirectFlow(t *testing.T) {
	e := testenv.New(t)
	ctx := testenv.As(testenv.Treasurer)
	exp := e.Clock.Now().AddDate(0, 0, 90)
	e.Fake.Expires = &exp
	c, err := e.Bank.Create(ctx, bank.Input{SiteID: "paris", Provider: testenv.FakeName, Name: "LCL",
		Institution: &provider.Institution{Name: " LCL ", Country: "fr"}})
	if err != nil || c.Status != bank.StatusPending || c.Institution.Country != "FR" || !strings.HasPrefix(c.AuthURL, "https://bank.example") {
		t.Fatalf("pending %+v %v", c, err)
	}
	st := e.Fake.LastStart
	if !strings.HasPrefix(st.State, c.ID+".") || st.RedirectURL != testenv.Settings.RedirectURL || st.Institution.Name != "LCL" ||
		!st.ValidUntil.Equal(e.Clock.Now().Add(testenv.Settings.ConsentDuration)) {
		t.Fatalf("start %+v", st)
	}
	if _, err := e.Bank.Callback(ctx, c, "ok", st.State+"x"); problem.From(err).Code != "invalid_state" {
		t.Fatalf("bad state: %v", err)
	}
	if _, err := e.Bank.Callback(ctx, c, "ko", st.State); status(err) != 409 {
		t.Fatalf("bad code: %v", err)
	}
	e.Clock.Advance(2 * time.Hour)
	if _, err := e.Bank.Callback(ctx, c, "ok", st.State); problem.From(err).Code != "invalid_state" {
		t.Fatalf("expired state: %v", err)
	}
	e.Clock.Advance(-2 * time.Hour)
	got, err := e.Bank.Callback(ctx, c, "ok", st.State)
	if err != nil || got.Status != bank.StatusActive || !got.ExpiresAt.Equal(exp) || got.AuthURL != "" {
		t.Fatalf("callback %+v %v", got, err)
	}
	if r := e.Reload(t, c.ID); r.StateHash != "" || r.Secret == "" || len(e.Published(t, bank.ConnectionTopic, bank.EventAuthorized)) != 1 {
		t.Fatalf("stored %+v", r)
	}
	if _, err := e.Bank.Callback(ctx, got, "ok", st.State); problem.From(err).Code != "not_pending" {
		t.Fatalf("replay: %v", err)
	}
	gone := c
	gone.Provider = "gone"
	if _, err := e.Bank.Callback(ctx, gone, "ok", st.State); problem.From(err).Code != "provider_disabled" {
		t.Fatalf("disabled: %v", err)
	}
}

func TestReconnect(t *testing.T) {
	e := testenv.New(t)
	ctx := testenv.As(testenv.Treasurer)
	if _, err := e.Bank.Reconnect(ctx, e.Connect(t, "paris")); problem.From(err).Code != "not_renewable" {
		t.Fatalf("token connection: %v", err)
	}
	c, err := e.Bank.Create(ctx, bank.Input{SiteID: "paris", Provider: testenv.FakeName, Name: "LCL",
		Institution: &provider.Institution{Name: "LCL", Country: "FR"}})
	if err != nil {
		t.Fatal(err)
	}
	c, _ = e.Bank.Callback(ctx, c, "ok", e.Fake.LastStart.State)
	e.Fake.Accs = []provider.Account{{Ref: "old", Name: "Compte", IBAN: "FR7630002000000000000001234", Currency: "EUR"}}
	if _, err := e.Bank.Sync(testenv.Service(), c); err != nil {
		t.Fatal(err)
	}
	c = e.Reload(t, c.ID)
	re, err := e.Bank.Reconnect(ctx, c)
	if err != nil || re.Status != bank.StatusActive || !strings.HasPrefix(re.AuthURL, "https://bank.example") {
		t.Fatalf("reconnect %+v %v", re, err)
	}
	if e.Fake.LastStart.Institution.Name != "LCL" || !strings.HasPrefix(e.Fake.LastStart.State, c.ID+".") {
		t.Fatalf("start %+v", e.Fake.LastStart)
	}
	if _, err := e.Bank.Callback(ctx, re, "ok", e.Fake.LastStart.State); err != nil {
		t.Fatal(err)
	}
	e.Fake.Accs[0].Ref = "new"
	if _, err := e.Bank.Sync(testenv.Service(), e.Reload(t, c.ID)); err != nil {
		t.Fatal(err)
	}
	accs, _ := e.Bank.Accounts(ctx, bank.AccountFilter{Scope: all, Connection: c.ID}, "", 10)
	if len(accs) != 1 || len(e.Audits(t, "bank.connection.reconnect")) != 1 {
		t.Fatalf("accounts duplicated: %+v", accs)
	}
}

func TestDelete(t *testing.T) {
	e := testenv.New(t)
	ctx := testenv.As(testenv.Treasurer)
	c, err := e.Bank.Create(ctx, bank.Input{SiteID: "paris", Provider: testenv.FakeName, Name: "LCL"})
	if err != nil {
		t.Fatal(err)
	}
	c, _ = e.Bank.Callback(ctx, c, "ok", e.Fake.LastStart.State)
	e.Fake.Accs = []provider.Account{{Ref: "a", Name: "Compte", Currency: "EUR"}}
	if _, err := e.Bank.Sync(testenv.Service(), c); err != nil {
		t.Fatal(err)
	}
	e.Fake.RevokeErr = errors.New("down")
	if err := e.Bank.Delete(ctx, e.Reload(t, c.ID)); err != nil {
		t.Fatal(err)
	}
	if len(e.Fake.Revoked) != 1 || e.Fake.Revoked[0] != "session-secret" {
		t.Fatalf("revoke %v", e.Fake.Revoked)
	}
	r := e.Reload(t, c.ID)
	if r.DeletedAt == nil || r.Status != bank.StatusDeleted || r.Secret != "" {
		t.Fatalf("deleted %+v", r)
	}
	if _, err := e.Keys.OpenString(context.Background(), c.ID, "v1:AAAA"); !errors.Is(err, cryptox.ErrShredded) {
		t.Fatalf("not shredded: %v", err)
	}
	if _, err := e.Bank.Connection(ctx, c.ID); status(err) != 404 {
		t.Fatal("deleted connection visible")
	}
	accs, _ := e.Bank.Accounts(ctx, bank.AccountFilter{Scope: all, Connection: c.ID}, "", 10)
	if len(accs) != 1 || accs[0].Status != bank.AccountDisconnected {
		t.Fatalf("accounts %+v", accs)
	}
	if len(e.Published(t, bank.ConnectionTopic, bank.EventDeleted)) != 1 || len(e.Audits(t, "bank.connection.delete")) != 1 {
		t.Fatal("delete event")
	}
	if _, err := e.Bank.Connection(ctx, "nope"); status(err) != 404 {
		t.Fatal("invalid id")
	}
	if _, err := e.Bank.Account(ctx, "nope"); status(err) != 404 {
		t.Fatal("invalid account id")
	}
	if _, err := e.Bank.Account(ctx, c.ID); status(err) != 404 {
		t.Fatal("missing account")
	}
}

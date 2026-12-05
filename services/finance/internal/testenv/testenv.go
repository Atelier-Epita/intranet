// Package testenv builds a finance environment on a test MongoDB (testcontainers) with fake
// authz, organisation settings and files service.
package testenv

import (
	"context"
	"encoding/json"
	"io"
	"log/slog"
	"sync"
	"testing"
	"time"

	"go.mongodb.org/mongo-driver/v2/bson"

	"github.com/Atelier-Epita/intranet/pkg/audit"
	"github.com/Atelier-Epita/intranet/pkg/cloudevent"
	"github.com/Atelier-Epita/intranet/pkg/cryptox"
	"github.com/Atelier-Epita/intranet/pkg/mongox/mongotest"
	"github.com/Atelier-Epita/intranet/pkg/outbox"
	"github.com/Atelier-Epita/intranet/pkg/principal"
	"github.com/Atelier-Epita/intranet/services/finance/internal/budget"
	"github.com/Atelier-Epita/intranet/services/finance/internal/category"
	"github.com/Atelier-Epita/intranet/services/finance/internal/clients"
	"github.com/Atelier-Epita/intranet/services/finance/internal/expense"
	"github.com/Atelier-Epita/intranet/services/finance/internal/invoice"
	"github.com/Atelier-Epita/intranet/services/finance/internal/pa"
	"github.com/Atelier-Epita/intranet/services/finance/internal/party"
	"github.com/Atelier-Epita/intranet/services/finance/internal/payment"
	"github.com/Atelier-Epita/intranet/services/finance/internal/purchase"
	"github.com/Atelier-Epita/intranet/services/finance/internal/quote"
	"github.com/Atelier-Epita/intranet/services/finance/internal/search"
	"github.com/Atelier-Epita/intranet/services/finance/internal/settings"
	"github.com/Atelier-Epita/intranet/services/finance/internal/store"
)

// Test users (Keycloak IDs).
const (
	Treasurer = "00000000-0000-4000-8000-0000000000a1"
	Member    = "00000000-0000-4000-8000-0000000000b2"
	Stranger  = "00000000-0000-4000-8000-0000000000c3"
)

// Clock is a settable time source.
type Clock struct {
	mu sync.Mutex
	T  time.Time
}

// Now returns the clock time.
func (c *Clock) Now() time.Time {
	c.mu.Lock()
	defer c.mu.Unlock()
	return c.T
}

// Set moves the clock.
func (c *Clock) Set(t time.Time) {
	c.mu.Lock()
	defer c.mu.Unlock()
	c.T = t
}

// Env groups the services wired on a fresh database.
type Env struct {
	Store      *store.Store
	Keys       *cryptox.Keyring
	Customers  *party.Service
	Suppliers  *party.Service
	Settings   *settings.Service
	Invoices   *invoice.Service
	Quotes     *quote.Service
	Payments   *payment.Service
	Categories *category.Service
	Purchases  *purchase.Service
	Expenses   *expense.Service
	Budgets    *budget.Service
	Org        *Org
	Files      *Files
	Clock      *Clock
	TZ         *time.Location
}

// Logger discards logs.
func Logger() *slog.Logger { return slog.New(slog.NewTextHandler(io.Discard, nil)) }

// New starts MongoDB (skipped with -short) and wires the services.
func New(t testing.TB) *Env {
	t.Helper()
	client, db := mongotest.Start(t)
	st := store.New(client, db)
	if err := st.EnsureIndexes(context.Background()); err != nil {
		t.Fatal(err)
	}
	kek, err := cryptox.NewAESKEK(make([]byte, 32))
	if err != nil {
		t.Fatal(err)
	}
	tz, _ := time.LoadLocation("Europe/Paris")
	clock := &Clock{T: time.Date(2026, 10, 7, 10, 0, 0, 0, time.UTC)}
	keys := cryptox.NewKeyring(db, kek)
	index := search.New(make([]byte, 32))
	st.Index = index
	e := &Env{Store: st, Keys: keys, Clock: clock, TZ: tz, Files: &Files{},
		Org: &Org{Org: clients.Organization{AssociationName: "Atelier", LegalName: "Atelier EPITA", SIRET: "12345678900012",
			Address: "14-16 rue Voltaire 94270 Le Kremlin-Bicêtre", ContactEmail: "tresorerie@example.org"}},
		Settings:  &settings.Service{Store: st, Now: clock.Now},
		Customers: &party.Service{Store: st, Keys: keys, Index: index, Role: party.RoleCustomer, Now: clock.Now},
		Suppliers: &party.Service{Store: st, Keys: keys, Index: index, Role: party.RoleSupplier, Now: clock.Now},
	}
	e.Invoices = &invoice.Service{Store: st, Customers: e.Customers, Keys: keys, Settings: e.Settings, Org: e.Org,
		Files: e.Files, Platform: pa.Noop{}, TZ: tz, Log: Logger(), Now: clock.Now}
	e.Quotes = &quote.Service{Store: st, Invoices: e.Invoices, TZ: tz, Now: clock.Now}
	e.Purchases = &purchase.Service{Store: st, Suppliers: e.Suppliers, Settings: e.Settings, Now: clock.Now}
	e.Expenses = &expense.Service{Store: st, Settings: e.Settings, TZ: tz, Now: clock.Now}
	e.Budgets = &budget.Service{Store: st, Now: clock.Now}
	e.Categories = &category.Service{Store: st, Now: clock.Now}
	if err := e.Categories.Seed(context.Background()); err != nil {
		t.Fatal(err)
	}
	e.Payments = &payment.Service{Store: st, Settings: e.Settings, Categories: e.Categories, TZ: tz, Now: clock.Now, Settlers: map[string]payment.Settler{
		payment.KindInvoice: payment.Invoices{Invoices: e.Invoices}, payment.KindPurchase: e.Purchases, payment.KindExpense: e.Expenses}}
	if _, err := e.Settings.Put(Service(), settings.Settings{VATNumber: "FR12123456789", PaymentTermsDays: 30, IBAN: "FR7630006000011234567890189"}); err != nil {
		t.Fatal(err)
	}
	return e
}

// As returns ctx carrying a user principal and a forwarded token.
func As(userID string) context.Context {
	ctx := principal.WithContext(context.Background(), principal.Principal{ID: userID, Kind: principal.KindUser, RequestID: "req-1"})
	return principal.WithToken(ctx, "token-"+userID)
}

// Service returns ctx carrying the finance service principal.
func Service() context.Context {
	return principal.WithContext(context.Background(), principal.Principal{ID: "finance", Kind: principal.KindService})
}

func (e *Env) outbox(t testing.TB, topic string) [][]byte {
	t.Helper()
	f := bson.D{}
	if topic != "" {
		f = bson.D{{Key: "topic", Value: topic}}
	}
	cur, err := e.Store.DB.Collection(outbox.Collection).Find(context.Background(), f)
	if err != nil {
		t.Fatal(err)
	}
	var msgs []outbox.Message
	if err := cur.All(context.Background(), &msgs); err != nil {
		t.Fatal(err)
	}
	out := make([][]byte, len(msgs))
	for i, m := range msgs {
		out[i] = m.Value
	}
	return out
}

// Audits returns the audit records enqueued with the given action.
func (e *Env) Audits(t testing.TB, action string) []audit.Record {
	t.Helper()
	var out []audit.Record
	for _, v := range e.outbox(t, audit.Topic) {
		var r audit.Record
		if err := json.Unmarshal(v, &r); err != nil {
			t.Fatal(err)
		}
		if r.Action == action {
			out = append(out, r)
		}
	}
	return out
}

// Published returns the CloudEvents enqueued on topic with the given type.
func (e *Env) Published(t testing.TB, topic, typ string) []cloudevent.Event {
	t.Helper()
	var out []cloudevent.Event
	for _, v := range e.outbox(t, topic) {
		var ev cloudevent.Event
		if err := json.Unmarshal(v, &ev); err != nil {
			t.Fatal(err)
		}
		if ev.Type == typ {
			out = append(out, ev)
		}
	}
	return out
}

// RawOutbox returns every outbox payload (to check that no PII leaks in clear).
func (e *Env) RawOutbox(t testing.TB) [][]byte {
	t.Helper()
	return e.outbox(t, "")
}

// Package testenv builds a finance environment on a test MongoDB (testcontainers) with fake
// authz, organisation settings and files service.
package testenv

import (
	"context"
	"testing"
	"time"

	"github.com/Atelier-Epita/intranet/pkg/blindindex"
	"github.com/Atelier-Epita/intranet/pkg/cryptox"
	"github.com/Atelier-Epita/intranet/pkg/mongox/mongotest"
	"github.com/Atelier-Epita/intranet/pkg/principal"
	"github.com/Atelier-Epita/intranet/pkg/signing"
	"github.com/Atelier-Epita/intranet/pkg/signing/signingtest"
	"github.com/Atelier-Epita/intranet/pkg/testkit"
	"github.com/Atelier-Epita/intranet/services/finance/internal/budget"
	"github.com/Atelier-Epita/intranet/services/finance/internal/category"
	"github.com/Atelier-Epita/intranet/services/finance/internal/clients"
	"github.com/Atelier-Epita/intranet/services/finance/internal/einvoice"
	"github.com/Atelier-Epita/intranet/services/finance/internal/esign"
	"github.com/Atelier-Epita/intranet/services/finance/internal/expense"
	"github.com/Atelier-Epita/intranet/services/finance/internal/invoice"
	"github.com/Atelier-Epita/intranet/services/finance/internal/media"
	"github.com/Atelier-Epita/intranet/services/finance/internal/party"
	"github.com/Atelier-Epita/intranet/services/finance/internal/payment"
	"github.com/Atelier-Epita/intranet/services/finance/internal/purchase"
	"github.com/Atelier-Epita/intranet/services/finance/internal/quote"
	"github.com/Atelier-Epita/intranet/services/finance/internal/settings"
	"github.com/Atelier-Epita/intranet/services/finance/internal/store"
	"github.com/Atelier-Epita/intranet/services/finance/internal/template"
)

// Test users (Keycloak IDs).
const (
	Treasurer = "00000000-0000-4000-8000-0000000000a1"
	Member    = "00000000-0000-4000-8000-0000000000b2"
	Stranger  = "00000000-0000-4000-8000-0000000000c3"
)

// Env groups the services wired on a fresh database.
type Env struct {
	testkit.Outbox
	Store      *store.Store
	Keys       *cryptox.Keyring
	KEK        *cryptox.AESKEK
	Customers  *party.Service
	Suppliers  *party.Service
	Settings   *settings.Service
	Invoices   *invoice.Service
	Quotes     *quote.Service
	Templates  *template.Service
	Payments   *payment.Service
	Categories *category.Service
	Purchases  *purchase.Service
	Expenses   *expense.Service
	Budgets    *budget.Service
	Org        *Org
	Files      *Files
	Signatures *signingtest.Server
	// EInvoicing is connected to Platform; set its Client to nil for a deployment without platform.
	EInvoicing *einvoice.Service
	Platform   *Platform
	Clock      *testkit.Clock
}

// New starts MongoDB (skipped with -short) and wires the services.
func New(t testing.TB) *Env {
	t.Helper()
	client, db := mongotest.Start(t)
	st := store.New(client, db, blindindex.New(make([]byte, 32)))
	if err := st.EnsureIndexes(context.Background()); err != nil {
		t.Fatal(err)
	}
	kek, err := cryptox.NewAESKEK(make([]byte, 32))
	if err != nil {
		t.Fatal(err)
	}
	tz, err := time.LoadLocation("Europe/Paris")
	if err != nil {
		t.Fatal(err)
	}
	clock := testkit.NewClock(time.Date(2026, 10, 7, 10, 0, 0, 0, time.UTC))
	keys := cryptox.NewKeyring(db, kek)
	e := &Env{Outbox: testkit.Outbox{DB: db}, Store: st, Keys: keys, KEK: kek, Clock: clock, Files: &Files{},
		Org: &Org{Org: clients.Organization{AssociationName: "Atelier", LegalName: "Atelier EPITA", SIRET: "12345678900012",
			Address: "14-16 rue Voltaire 94270 Le Kremlin-Bicêtre", ContactEmail: "tresorerie@example.org"}},
		Settings:   &settings.Service{Store: st, Clock: clock.Now},
		Customers:  &party.Service{Store: st, Keys: keys, Role: party.RoleCustomer, Clock: clock.Now},
		Suppliers:  &party.Service{Store: st, Keys: keys, Role: party.RoleSupplier, Clock: clock.Now},
		Categories: &category.Service{Store: st, Clock: clock.Now},
	}
	for _, p := range []*party.Service{e.Customers, e.Suppliers} {
		p.Settings, p.Retention = e.Settings, 10
	}
	e.Signatures = signingtest.New(t)
	sign := &esign.Service{Client: signing.New(e.Signatures.URL, "finance", signingtest.Signer(t)), Redirect: "https://intranet.example.org/signed"}
	docFiles := &media.Service{Files: e.Files, Log: testkit.Logger()}
	e.Invoices = &invoice.Service{Store: st, Customers: e.Customers, Keys: keys, Settings: e.Settings, Org: e.Org,
		Files: e.Files, Media: docFiles, TZ: tz, Log: testkit.Logger(), Clock: clock.Now}
	renderer, err := template.NewRenderer("typst")
	if err != nil {
		t.Fatalf("typst is needed to print quotes, see docs/site/docs/dev/quick-start.md: %v", err)
	}
	e.Templates = &template.Service{Store: st, Renderer: renderer, Clock: clock.Now}
	if err := e.Templates.Seed(context.Background()); err != nil {
		t.Fatal(err)
	}
	e.Quotes = &quote.Service{Store: st, Invoices: e.Invoices, Esign: sign, Templates: e.Templates, Media: docFiles, TZ: tz, Clock: clock.Now}
	e.Purchases = &purchase.Service{Store: st, Suppliers: e.Suppliers, Settings: e.Settings, Clock: clock.Now}
	e.Platform = &Platform{Clock: clock}
	e.EInvoicing = &einvoice.Service{Store: st, Client: e.Platform, Invoices: e.Invoices, Suppliers: e.Suppliers, Purchases: e.Purchases,
		Files: e.Files, TZ: tz, Log: testkit.Logger(), Clock: clock.Now}
	e.Invoices.Platform = e.EInvoicing
	e.Expenses = &expense.Service{Store: st, Settings: e.Settings, TZ: tz, Clock: clock.Now}
	e.Budgets = &budget.Service{Store: st, Settings: e.Settings, Clock: clock.Now}
	e.Payments = &payment.Service{Store: st, Settings: e.Settings, Categories: e.Categories, Keys: keys, KEK: kek, Clock: clock.Now, Settlers: map[string]payment.Settler{
		payment.KindInvoice: payment.Invoices{Invoices: e.Invoices}, payment.KindPurchase: e.Purchases, payment.KindExpense: e.Expenses}}
	if err := e.Categories.Seed(context.Background()); err != nil {
		t.Fatal(err)
	}
	if _, err := e.Settings.Put(Service(), settings.Settings{VATNumber: "FR12123456789", PaymentTermsDays: 30, IBAN: "FR7630006000011234567890189"}); err != nil {
		t.Fatal(err)
	}
	return e
}

// As returns ctx carrying a user principal and a forwarded token.
func As(userID string) context.Context { return testkit.As(userID) }

// Service returns ctx carrying the finance service principal.
func Service() context.Context { return principal.ServiceContext(context.Background(), "finance") }

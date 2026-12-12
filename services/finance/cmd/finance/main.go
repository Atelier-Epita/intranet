// Command finance serves the treasury: customers and suppliers, quotes, invoices and credit
// notes (Factur-X), payments and bank matching, purchases, expense claims, budgets and the
// accounting journal (FEC export).
package main

import (
	"context"
	"log/slog"
	"os"
	"os/signal"
	"syscall"
	"time"

	"golang.org/x/sync/errgroup"

	"github.com/Atelier-Epita/intranet/pkg/authzclient"
	"github.com/Atelier-Epita/intranet/pkg/cryptox"
	"github.com/Atelier-Epita/intranet/pkg/cryptox/barbican"
	"github.com/Atelier-Epita/intranet/pkg/httpx"
	"github.com/Atelier-Epita/intranet/pkg/kafkax"
	"github.com/Atelier-Epita/intranet/pkg/lease"
	"github.com/Atelier-Epita/intranet/pkg/logging"
	"github.com/Atelier-Epita/intranet/pkg/mongox"
	"github.com/Atelier-Epita/intranet/pkg/outbox"
	"github.com/Atelier-Epita/intranet/pkg/principal"
	"github.com/Atelier-Epita/intranet/pkg/telemetry"
	"github.com/Atelier-Epita/intranet/services/finance/internal/api"
	"github.com/Atelier-Epita/intranet/services/finance/internal/budget"
	"github.com/Atelier-Epita/intranet/services/finance/internal/category"
	"github.com/Atelier-Epita/intranet/services/finance/internal/clients"
	"github.com/Atelier-Epita/intranet/services/finance/internal/config"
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

func main() {
	ctx, stop := signal.NotifyContext(context.Background(), syscall.SIGINT, syscall.SIGTERM)
	err := run(ctx)
	stop()
	if err != nil {
		slog.Error("finance stopped", "err", err)
		os.Exit(1)
	}
}

func loadKEK(ctx context.Context, s cryptox.KEKSettings) (cryptox.KEK, error) {
	if s.Source == "barbican" {
		return barbican.LoadKEK(ctx, barbican.Config{AuthURL: s.BarbicanAuthURL, CredentialID: s.BarbicanCredID,
			Secret: s.BarbicanSecret, Region: s.BarbicanRegion, SecretID: s.BarbicanSecretID})
	}
	return cryptox.NewAESKEKFromBase64(s.EnvKey)
}

// every runs a counting job under a lease.
func every(ctx context.Context, l *lease.Lease, interval time.Duration, log *slog.Logger, what string, job func(context.Context) (int, error)) {
	lease.RunEvery(ctx, l, interval, log, func(ctx context.Context) error {
		n, err := job(ctx)
		if n > 0 {
			log.InfoContext(ctx, what, "count", n)
		}
		return err
	})
}

func run(ctx context.Context) error {
	cfg, err := config.Load()
	if err != nil {
		return err
	}
	log := logging.New(cfg.Service, cfg.LogLevel)
	shutdown, err := telemetry.Setup(ctx, cfg.Common)
	if err != nil {
		return err
	}
	defer func() { _ = shutdown(context.Background()) }()

	client, db, err := mongox.Connect(ctx, mongox.Config{URI: cfg.MongoURI, Database: cfg.MongoDatabase})
	if err != nil {
		return err
	}
	defer func() { _ = client.Disconnect(context.Background()) }()
	st := store.New(client, db)
	if err := st.EnsureIndexes(ctx); err != nil {
		return err
	}
	categories := &category.Service{Store: st}
	if err := categories.Seed(ctx); err != nil {
		return err
	}
	kek, err := loadKEK(ctx, cfg.KEK)
	if err != nil {
		return err
	}
	verifier, err := principal.NewVerifier(cfg.PrincipalKey)
	if err != nil {
		return err
	}
	signer, err := principal.NewSigner(cfg.SigningKey)
	if err != nil {
		return err
	}
	keys, index := cryptox.NewKeyring(db, kek), search.New(cfg.SearchKey)
	st.Index = index
	if n, err := st.BackfillSearch(ctx); err != nil {
		return err
	} else if n > 0 {
		log.InfoContext(ctx, "search terms backfilled", "count", n)
	}
	hc := clients.NewHTTP(30 * time.Second)
	sets := &settings.Service{Store: st}
	customers := &party.Service{Store: st, Keys: keys, Index: index, Role: party.RoleCustomer}
	suppliers := &party.Service{Store: st, Keys: keys, Index: index, Role: party.RoleSupplier}
	invoices := &invoice.Service{Store: st, Customers: customers, Keys: keys, Settings: sets, TZ: cfg.Timezone, Log: log,
		Org: &clients.Authz{BaseURL: cfg.AuthzURL, HTTP: hc, Signer: signer}, Files: &clients.Files{BaseURL: cfg.FilesURL, HTTP: hc, Signer: signer},
		Platform: pa.Noop{}}
	quotes := &quote.Service{Store: st, Invoices: invoices, TZ: cfg.Timezone}
	purchases := &purchase.Service{Store: st, Suppliers: suppliers, Settings: sets}
	expenses := &expense.Service{Store: st, Settings: sets, TZ: cfg.Timezone}
	payments := &payment.Service{Store: st, Settings: sets, Categories: categories, TZ: cfg.Timezone, Settlers: map[string]payment.Settler{
		payment.KindInvoice: payment.Invoices{Invoices: invoices}, payment.KindPurchase: purchases, payment.KindExpense: expenses}}
	budgets := &budget.Service{Store: st, StartMonth: func(ctx context.Context) int {
		s, err := sets.Get(ctx)
		if err != nil {
			return 1
		}
		return s.FiscalYearStartMonth
	}}

	kcfg := kafkax.Config{Brokers: cfg.KafkaBrokers, ClientID: cfg.Service}
	producer, err := kafkax.NewProducer(kcfg)
	if err != nil {
		return err
	}
	defer producer.Close()
	cons, err := kafkax.NewConsumer(kcfg, payment.Group, []string{cfg.BankTopic}, payment.Handler(payments, log), log)
	if err != nil {
		return err
	}

	srv := httpx.New(cfg.Common, log)
	srv.AddCheck("mongo", mongox.Ping(client))
	srv.AddCheck("kafka", producer.Ping)
	srv.Engine.Use(principal.Middleware(verifier))
	(&api.Handler{Store: st, Settings: sets, Customers: customers, Suppliers: suppliers, Quotes: quotes, Invoices: invoices,
		Payments: payments, Categories: categories, Purchases: purchases, Expenses: expenses, Budgets: budgets, Authz: authzclient.New(cfg.AuthzURL)}).Register(srv.Engine)

	g, ctx := errgroup.WithContext(ctx)
	svc := principal.WithContext(ctx, principal.Principal{ID: clients.ServiceID, Kind: principal.KindService})
	g.Go(func() error { return srv.Run(ctx) })
	g.Go(func() error { return outbox.NewRelay(db, producer, log).Run(ctx) })
	g.Go(func() error { return cons.Run(ctx) })
	g.Go(func() error {
		every(svc, lease.New(db, "finance-archive", 2*cfg.JobInterval), cfg.JobInterval, log, "invoices archived", invoices.ArchivePending)
		return nil
	})
	g.Go(func() error {
		every(svc, lease.New(db, "finance-quotes", 2*cfg.JobInterval), cfg.JobInterval, log, "quotes expired", quotes.ExpireDue)
		return nil
	})
	return g.Wait()
}

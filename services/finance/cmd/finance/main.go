// Command finance serves the treasury: customers and suppliers, quotes, invoices and credit
// notes (Factur-X, sent and received through an approved e-invoicing platform), payments and bank matching, purchases, expense claims, budgets and the
// accounting journal (FEC export).
package main

import (
	"context"
	"time"

	"github.com/Atelier-Epita/intranet/pkg/authzclient"
	"github.com/Atelier-Epita/intranet/pkg/blindindex"
	"github.com/Atelier-Epita/intranet/pkg/cryptox"
	"github.com/Atelier-Epita/intranet/pkg/cryptox/barbican"
	"github.com/Atelier-Epita/intranet/pkg/principal"
	"github.com/Atelier-Epita/intranet/pkg/service"
	"github.com/Atelier-Epita/intranet/pkg/signing"
	"github.com/Atelier-Epita/intranet/services/finance/internal/afnor"
	"github.com/Atelier-Epita/intranet/services/finance/internal/api"
	"github.com/Atelier-Epita/intranet/services/finance/internal/budget"
	"github.com/Atelier-Epita/intranet/services/finance/internal/category"
	"github.com/Atelier-Epita/intranet/services/finance/internal/clients"
	"github.com/Atelier-Epita/intranet/services/finance/internal/config"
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

// purgeInterval is the period of the erasure of deleted individuals.
const purgeInterval = time.Hour

func main() { service.Main("finance", run) }

func run(ctx context.Context) error {
	cfg, err := config.Load()
	if err != nil {
		return err
	}
	kek, err := barbican.Load(ctx, cfg.KEK)
	if err != nil {
		return err
	}
	signer, err := principal.NewSigner(cfg.SigningKey)
	if err != nil {
		return err
	}
	app, err := service.Start(ctx, cfg.Backend)
	if err != nil {
		return err
	}
	defer app.Close()

	st := store.New(app.Mongo, app.DB, blindindex.New(cfg.SearchKey))
	if err := st.EnsureIndexes(ctx); err != nil {
		return err
	}
	categories := &category.Service{Store: st}
	if err := categories.Seed(ctx); err != nil {
		return err
	}
	if n, err := st.BackfillSearch(ctx); err != nil {
		return err
	} else if n > 0 {
		app.Log.InfoContext(ctx, "search terms backfilled", "count", n)
	}

	keys, tz := cryptox.NewKeyring(app.DB, kek), cfg.Timezone
	sets := &settings.Service{Store: st}
	customers := &party.Service{Store: st, Keys: keys, Role: party.RoleCustomer, Settings: sets, Retention: cfg.RetentionYears}
	suppliers := &party.Service{Store: st, Keys: keys, Role: party.RoleSupplier, Settings: sets, Retention: cfg.RetentionYears}
	for _, p := range []*party.Service{customers, suppliers} {
		if n, err := p.SealNotes(ctx); err != nil {
			return err
		} else if n > 0 {
			app.Log.InfoContext(ctx, "notes sealed", "count", n)
		}
	}
	sign := &esign.Service{Client: signing.New(cfg.SignaturesURL, "finance", signer), Redirect: cfg.SignedRedirect}
	files := clients.NewFiles(cfg.FilesURL, signer)
	docFiles := &media.Service{Files: files, Log: app.Log}
	invoices := &invoice.Service{Store: st, Customers: customers, Keys: keys, Settings: sets, TZ: tz, Log: app.Log,
		Org: clients.NewAuthz(cfg.AuthzURL, signer), Files: files, Media: docFiles}
	renderer, err := template.NewRenderer(cfg.Typst)
	if err != nil {
		return err
	}
	templates := &template.Service{Store: st, Renderer: renderer}
	if err := templates.Seed(ctx); err != nil {
		return err
	}
	quotes := &quote.Service{Store: st, Invoices: invoices, Esign: sign, Templates: templates, Media: docFiles, TZ: tz}
	if n, err := quotes.MigrateAccepted(ctx); err != nil {
		return err
	} else if n > 0 {
		app.Log.InfoContext(ctx, "accepted quotes renamed to signed", "count", n)
	}
	purchases := &purchase.Service{Store: st, Suppliers: suppliers, Settings: sets}
	platform := &einvoice.Service{Store: st, Invoices: invoices, Suppliers: suppliers, Purchases: purchases, Files: files, TZ: tz, Log: app.Log}
	if cfg.Platform.Enabled() {
		platform.Client = afnor.New(cfg.Platform)
	}
	invoices.Platform = platform
	if n, err := invoices.DropSignatures(principal.ServiceContext(ctx, "finance"), sign.Client.Drop); err != nil {
		return err
	} else if n > 0 {
		app.Log.InfoContext(ctx, "signature requests of invoices dropped", "count", n)
	}
	expenses := &expense.Service{Store: st, Settings: sets, TZ: tz}
	payments := &payment.Service{Store: st, Settings: sets, Categories: categories, Keys: keys, KEK: kek, Settlers: map[string]payment.Settler{
		payment.KindInvoice: payment.Invoices{Invoices: invoices}, payment.KindPurchase: purchases, payment.KindExpense: expenses}}
	if n, err := payments.SealStored(ctx); err != nil {
		return err
	} else if n > 0 {
		app.Log.InfoContext(ctx, "bank transactions sealed", "count", n)
	}
	(&api.Handler{Store: st, Settings: sets, Customers: customers, Suppliers: suppliers, Quotes: quotes, Templates: templates, Invoices: invoices,
		Payments: payments, Categories: categories, Purchases: purchases, Expenses: expenses, EInvoicing: platform,
		Budgets: &budget.Service{Store: st, Settings: sets}, Authz: authzclient.New(cfg.AuthzURL)}).Register(app.Server.Engine)

	app.Consume(payment.Group, []string{cfg.BankTopic}, payment.Handler(payments, app.Log))
	app.Consume("finance-signing", []string{signing.Topic}, signing.Handler(map[string]func(context.Context, signing.Envelope) error{
		quote.EnvelopeKind: quotes.Apply}, app.Log))
	app.Every("finance-archive", cfg.JobInterval, "invoices archived", invoices.ArchivePending)
	app.Every("finance-einvoicing", cfg.JobInterval, "e-invoicing messages exchanged", platform.Run)
	app.Every("finance-rewrap", cryptox.RewrapInterval, "data keys rewrapped", keys.Rewrap)
	app.Every("finance-quotes", cfg.JobInterval, "quotes expired", quotes.ExpireDue)
	app.Every("finance-erase-customers", purgeInterval, "customers erased", customers.PurgeDeleted)
	app.Every("finance-erase-suppliers", purgeInterval, "suppliers erased", suppliers.PurgeDeleted)
	return app.Run(ctx)
}

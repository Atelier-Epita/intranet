// Command notifications delivers in-app, e-mail, Discord and webhook notifications from the
// platform events, monitoring alerts and broadcasts.
package main

import (
	"context"
	"time"

	"github.com/Atelier-Epita/intranet/pkg/authzclient"
	"github.com/Atelier-Epita/intranet/pkg/cryptox"
	"github.com/Atelier-Epita/intranet/pkg/cryptox/barbican"
	"github.com/Atelier-Epita/intranet/pkg/lease"
	"github.com/Atelier-Epita/intranet/pkg/principal"
	"github.com/Atelier-Epita/intranet/pkg/service"
	"github.com/Atelier-Epita/intranet/services/notifications/internal/api"
	"github.com/Atelier-Epita/intranet/services/notifications/internal/broadcasts"
	"github.com/Atelier-Epita/intranet/services/notifications/internal/catalog"
	"github.com/Atelier-Epita/intranet/services/notifications/internal/channels/hook"
	"github.com/Atelier-Epita/intranet/services/notifications/internal/channels/mail"
	"github.com/Atelier-Epita/intranet/services/notifications/internal/clients"
	"github.com/Atelier-Epita/intranet/services/notifications/internal/config"
	"github.com/Atelier-Epita/intranet/services/notifications/internal/delivery"
	"github.com/Atelier-Epita/intranet/services/notifications/internal/dispatch"
	"github.com/Atelier-Epita/intranet/services/notifications/internal/inbox"
	"github.com/Atelier-Epita/intranet/services/notifications/internal/model"
	"github.com/Atelier-Epita/intranet/services/notifications/internal/prefs"
	"github.com/Atelier-Epita/intranet/services/notifications/internal/sources"
	"github.com/Atelier-Epita/intranet/services/notifications/internal/store"
	"github.com/Atelier-Epita/intranet/services/notifications/internal/webhooks"
)

func main() { service.Main("notifications", run) }

func run(ctx context.Context) error {
	cfg, err := config.Load()
	if err != nil {
		return err
	}
	signer, err := principal.NewSigner(cfg.SigningKey)
	if err != nil {
		return err
	}
	kek, err := barbican.Load(ctx, cfg.KEK)
	if err != nil {
		return err
	}
	app, err := service.Start(ctx, cfg.Backend)
	if err != nil {
		return err
	}
	defer app.Close()
	st := store.New(app.Mongo, app.DB)
	if err := st.EnsureIndexes(ctx); err != nil {
		return err
	}

	authz := authzclient.New(cfg.AuthzURL)
	members := clients.NewMembers(cfg.MembersURL, signer, cfg.ContactTTL)
	holders := &clients.Holders{Authz: authz, Signer: signer}
	preferences := &prefs.Service{Store: st}
	keys := cryptox.NewKeyring(app.DB, kek)
	hooks := &webhooks.Service{Store: st, Keys: keys, AllowHTTP: cfg.WebhookAllowHTTP}
	dispatcher := &dispatch.Dispatcher{Store: st, Prefs: preferences}

	// Uncached: another replica may have consumed the deletion or restoration of the webhook owner.
	owners := clients.NewMembers(cfg.MembersURL, signer, 0)
	hookSender := &hook.Sender{Webhooks: hooks, Contacts: owners, HTTP: hook.NewHTTPClient(cfg.WebhookTimeout, cfg.WebhookAllowPrivate), WebURL: cfg.WebURL}
	senders := map[catalog.Channel]delivery.Sender{catalog.Discord: hookSender, catalog.Webhook: hookSender}
	if cfg.SMTP.Host == "" {
		app.Log.Warn("SMTP_HOST is empty: e-mail notifications are disabled")
	} else {
		senders[catalog.Email] = &mail.Sender{Transport: &cfg.SMTP, Contacts: members, From: cfg.MailFrom, AlertList: cfg.AlertEmails, WebURL: cfg.WebURL}
	}
	worker := &delivery.Worker{Store: st, Senders: senders, Settings: cfg.Delivery, Lease: 2 * time.Minute,
		Spacing: map[catalog.Channel]time.Duration{catalog.Email: cfg.MailSpacing}, Sleep: delivery.Sleep, Log: app.Log}

	(&api.Handler{Store: st, Inbox: &inbox.Service{Store: st}, Prefs: preferences, Webhooks: hooks, Broadcasts: &broadcasts.Service{Store: st},
		Authz: authz, Tester: hookSender, Alerts: &sources.Alerts{Dispatcher: dispatcher, Holders: holders},
		AlertToken: cfg.AlertToken}).Register(app.Server.Engine)

	app.Consume(sources.Group, sources.Topics, (&sources.Handler{Dispatcher: dispatcher, Holders: holders, OptIns: preferences, Directory: members,
		Creators: st, Eraser: &inbox.Eraser{Store: st, Webhooks: hooks}, MaxBroadcast: cfg.MaxBroadcast, Log: app.Log}).Handle)
	app.Go(func(ctx context.Context) error {
		// The lease outlives several intervals: a batch of slow deliveries may take longer than one.
		lease.RunEvery(principal.ServiceContext(ctx, model.Service), lease.New(app.DB, "notifications-deliveries", 2*time.Minute),
			cfg.DeliveryInterval, app.Log, func(ctx context.Context) error {
				n, err := worker.Run(ctx)
				if n > 0 {
					app.Log.InfoContext(ctx, "notification deliveries processed", "count", n)
				}
				return err
			})
		return nil
	})
	trainings := &sources.Trainings{Members: members, Dispatcher: dispatcher, Within: cfg.TrainingNotice}
	app.Every("notifications-trainings", cfg.TrainingInterval, "training expiry notifications dispatched", trainings.Run)
	app.Every("notifications-rewrap", cryptox.RewrapInterval, "data keys rewrapped", keys.Rewrap)
	return app.Run(ctx)
}

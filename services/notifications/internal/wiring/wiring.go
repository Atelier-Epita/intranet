// Package wiring assembles the notifications services from the configuration.
package wiring

import (
	"log/slog"
	"net/http"
	"time"

	"github.com/Atelier-Epita/intranet/services/notifications/internal/broadcasts"
	"github.com/Atelier-Epita/intranet/services/notifications/internal/catalog"
	"github.com/Atelier-Epita/intranet/services/notifications/internal/channels/hook"
	"github.com/Atelier-Epita/intranet/services/notifications/internal/channels/mail"
	"github.com/Atelier-Epita/intranet/services/notifications/internal/clients"
	"github.com/Atelier-Epita/intranet/services/notifications/internal/config"
	"github.com/Atelier-Epita/intranet/services/notifications/internal/delivery"
	"github.com/Atelier-Epita/intranet/services/notifications/internal/dispatch"
	"github.com/Atelier-Epita/intranet/services/notifications/internal/inbox"
	"github.com/Atelier-Epita/intranet/services/notifications/internal/prefs"
	"github.com/Atelier-Epita/intranet/services/notifications/internal/sources"
	"github.com/Atelier-Epita/intranet/services/notifications/internal/store"
	"github.com/Atelier-Epita/intranet/services/notifications/internal/webhooks"
)

// App groups the wired services.
type App struct {
	Members    *clients.Members
	Inbox      *inbox.Service
	Prefs      *prefs.Service
	Webhooks   *webhooks.Service
	Broadcasts *broadcasts.Service
	Dispatcher *dispatch.Dispatcher
	Hooks      *hook.Sender
	Worker     *delivery.Worker
	Alerts     *sources.Alerts
	Trainings  *sources.Trainings
	Sources    *sources.Handler
}

// New wires the services on st.
func New(cfg config.Config, st *store.Store, keys webhooks.Keyring, signer clients.Signer, authz clients.SubjectLookup, log *slog.Logger) *App {
	now := time.Now
	a := &App{
		Members:    &clients.Members{BaseURL: cfg.MembersURL, HTTP: &http.Client{Timeout: 10 * time.Second}, Signer: signer, TTL: cfg.ContactTTL},
		Inbox:      &inbox.Service{Store: st, Now: now},
		Prefs:      &prefs.Service{Store: st, Now: now},
		Webhooks:   &webhooks.Service{Store: st, Keys: keys, Now: now, AllowHTTP: cfg.WebhookAllowHTTP},
		Broadcasts: &broadcasts.Service{Store: st, Now: now},
	}
	a.Dispatcher = &dispatch.Dispatcher{Store: st, Prefs: a.Prefs, Now: now}
	a.Hooks = &hook.Sender{Webhooks: a.Webhooks, HTTP: hook.NewHTTPClient(cfg.WebhookTimeout, cfg.WebhookAllowPrivate), WebURL: cfg.WebURL, Now: now}
	senders := map[catalog.Channel]delivery.Sender{catalog.Discord: a.Hooks, catalog.Webhook: a.Hooks}
	if cfg.SMTP.Host != "" {
		senders[catalog.Email] = &mail.Sender{
			Transport: &mail.SMTP{Host: cfg.SMTP.Host, Port: cfg.SMTP.Port, User: cfg.SMTP.User, Password: cfg.SMTP.Password, Timeout: cfg.SMTP.Timeout},
			Contacts:  a.Members, From: cfg.SMTP.From, AlertList: cfg.AlertEmails, WebURL: cfg.WebURL, Now: now,
		}
	}
	a.Worker = &delivery.Worker{Store: st, Senders: senders, MaxAttempts: cfg.Delivery.MaxAttempts, Backoff: cfg.Delivery.Backoff,
		MaxBackoff: cfg.Delivery.MaxBackoff, Lease: 2 * time.Minute, Batch: cfg.Delivery.Batch,
		Spacing: map[catalog.Channel]time.Duration{catalog.Email: cfg.SMTP.Spacing}, Now: now, Sleep: delivery.Sleep, Log: log}
	holders := &clients.Holders{Authz: authz, Signer: signer}
	a.Alerts = &sources.Alerts{Dispatcher: a.Dispatcher, Holders: holders, Now: now}
	a.Trainings = &sources.Trainings{Members: a.Members, Dispatcher: a.Dispatcher, Within: cfg.TrainingNotice}
	a.Sources = &sources.Handler{Dispatcher: a.Dispatcher, Holders: holders, OptIns: a.Prefs, Directory: a.Members, Creators: st,
		Eraser: &inbox.Eraser{Store: st, Webhooks: a.Webhooks, Cache: a.Members}, MaxBroadcast: cfg.MaxBroadcast, Log: log}
	return a
}

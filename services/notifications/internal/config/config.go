// Package config loads the notifications service settings.
package config

import (
	"errors"
	"time"

	"github.com/Atelier-Epita/intranet/pkg/config"
	"github.com/Atelier-Epita/intranet/pkg/cryptox"
	"github.com/Atelier-Epita/intranet/services/notifications/internal/channels/mail"
	"github.com/Atelier-Epita/intranet/services/notifications/internal/delivery"
)

// Config is the notifications service configuration.
type Config struct {
	config.Backend
	SigningKey string
	MembersURL string
	KEK        cryptox.KEKSettings
	WebURL     string
	// SMTP is the e-mail relay; e-mail is disabled when its Host is empty.
	SMTP     mail.SMTP
	MailFrom string
	// MailSpacing is the minimum delay between two e-mails (rate limit).
	MailSpacing      time.Duration
	Delivery         delivery.Settings
	DeliveryInterval time.Duration
	// AlertEmails are the ALERT_EMAIL addresses; AlertToken the optional Alertmanager bearer token.
	AlertEmails []string
	AlertToken  string
	// Webhook client settings: timeout, private destinations and plain HTTP (development only).
	WebhookTimeout      time.Duration
	WebhookAllowPrivate bool
	WebhookAllowHTTP    bool
	TrainingNotice      time.Duration
	TrainingInterval    time.Duration
	MaxBroadcast        int
	ContactTTL          time.Duration
}

// Load reads the configuration from env vars.
func Load() (Config, error) {
	var l config.Loader
	c := Config{
		Backend:    config.LoadBackend(&l, "notifications", ":8089", ":9189"),
		SigningKey: l.Require("PRINCIPAL_SIGNING_KEY"),
		MembersURL: l.String("MEMBERS_URL", "http://localhost:8082"),
		KEK:        cryptox.LoadKEKSettings(&l),
		WebURL:     l.String("WEB_URL", "http://localhost:3000"),
		SMTP: mail.SMTP{
			Host: l.String("SMTP_HOST", ""), Port: l.Int("SMTP_PORT", 587), User: l.String("SMTP_USER", ""),
			Password: l.String("SMTP_PASSWORD", ""), Timeout: l.Duration("SMTP_TIMEOUT", 15*time.Second),
		},
		MailFrom:    l.String("SMTP_FROM", "Atelier <noreply@localhost>"),
		MailSpacing: l.Duration("EMAIL_RATE_INTERVAL", 200*time.Millisecond),
		Delivery: delivery.Settings{
			MaxAttempts: l.Int("DELIVERY_MAX_ATTEMPTS", 8), Backoff: l.Duration("DELIVERY_BACKOFF", 30*time.Second),
			MaxBackoff: l.Duration("DELIVERY_MAX_BACKOFF", time.Hour), Batch: l.Int("DELIVERY_BATCH", 100),
		},
		DeliveryInterval:    l.Duration("DELIVERY_INTERVAL", 5*time.Second),
		AlertToken:          l.String("ALERT_WEBHOOK_TOKEN", ""),
		WebhookTimeout:      l.Duration("WEBHOOK_TIMEOUT", 10*time.Second),
		WebhookAllowPrivate: l.Bool("WEBHOOK_ALLOW_PRIVATE", false),
		WebhookAllowHTTP:    l.Bool("WEBHOOK_ALLOW_HTTP", false),
		TrainingNotice:      l.Duration("TRAINING_NOTICE", 30*24*time.Hour),
		TrainingInterval:    l.Duration("TRAINING_CHECK_INTERVAL", 24*time.Hour),
		MaxBroadcast:        l.Int("BROADCAST_MAX_RECIPIENTS", 5000),
		ContactTTL:          l.Duration("CONTACT_CACHE_TTL", 10*time.Minute),
	}
	var errs []error
	alerts, err := mail.ParseAddresses(l.String("ALERT_EMAIL", ""))
	if err != nil {
		errs = append(errs, errors.New("ALERT_EMAIL must be a comma-separated e-mail address list"))
	}
	c.AlertEmails = alerts
	return c, errors.Join(append(errs, l.Err(), c.validate())...)
}

func (c Config) validate() error {
	var errs []error
	d := c.Delivery
	if c.DeliveryInterval <= 0 || d.MaxAttempts < 1 || d.Backoff <= 0 || d.MaxBackoff < d.Backoff || d.Batch < 1 {
		errs = append(errs, errors.New("DELIVERY_INTERVAL, DELIVERY_BACKOFF must be positive, DELIVERY_MAX_ATTEMPTS and DELIVERY_BATCH at least 1, DELIVERY_MAX_BACKOFF ≥ DELIVERY_BACKOFF"))
	}
	if c.SMTP.Timeout <= 0 || c.MailSpacing < 0 || c.SMTP.Port < 1 || c.SMTP.Port > 65535 {
		errs = append(errs, errors.New("SMTP_TIMEOUT must be positive, EMAIL_RATE_INTERVAL not negative, SMTP_PORT valid"))
	}
	if _, err := mail.ParseAddresses(c.MailFrom); err != nil || c.MailFrom == "" {
		errs = append(errs, errors.New("SMTP_FROM must be an e-mail address"))
	}
	if c.WebhookTimeout <= 0 || c.TrainingNotice <= 0 || c.TrainingInterval <= 0 || c.MaxBroadcast < 1 || c.ContactTTL < 0 {
		errs = append(errs, errors.New("WEBHOOK_TIMEOUT, TRAINING_NOTICE, TRAINING_CHECK_INTERVAL and BROADCAST_MAX_RECIPIENTS must be positive"))
	}
	if c.IsProduction() && (c.WebhookAllowPrivate || c.WebhookAllowHTTP || c.AlertToken == "") {
		errs = append(errs, errors.New("production requires ALERT_WEBHOOK_TOKEN and forbids WEBHOOK_ALLOW_PRIVATE / WEBHOOK_ALLOW_HTTP"))
	}
	return errors.Join(errs...)
}

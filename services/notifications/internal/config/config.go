// Package config loads the notifications service settings.
package config

import (
	"errors"
	"time"

	"github.com/Atelier-Epita/intranet/pkg/config"
	"github.com/Atelier-Epita/intranet/pkg/cryptox"
	"github.com/Atelier-Epita/intranet/services/notifications/internal/channels/mail"
)

// SMTP holds the e-mail relay settings; e-mail is disabled when Host is empty.
type SMTP struct {
	Host     string
	Port     int
	User     string
	Password string
	From     string
	Timeout  time.Duration
	// Spacing is the minimum delay between two e-mails (rate limit).
	Spacing time.Duration
}

// Delivery holds the retry settings of the delivery queue.
type Delivery struct {
	Interval    time.Duration
	MaxAttempts int
	Backoff     time.Duration
	MaxBackoff  time.Duration
	Batch       int
}

// Config is the notifications service configuration.
type Config struct {
	config.Common
	KafkaBrokers  []string
	PrincipalKey  string
	SigningKey    string
	AuthzURL      string
	MembersURL    string
	MongoURI      string
	MongoDatabase string
	KEK           cryptox.KEKSettings
	WebURL        string
	SMTP          SMTP
	Delivery      Delivery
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
		Common:        config.LoadCommon(&l, "notifications"),
		KafkaBrokers:  l.List("KAFKA_BROKERS", []string{"localhost:19092"}),
		PrincipalKey:  l.Require("PRINCIPAL_PUBLIC_KEY"),
		SigningKey:    l.Require("PRINCIPAL_SIGNING_KEY"),
		AuthzURL:      l.String("AUTHZ_URL", "http://localhost:8081"),
		MembersURL:    l.String("MEMBERS_URL", "http://localhost:8082"),
		MongoURI:      l.String("MONGO_URI", "mongodb://localhost:27017/?directConnection=true"),
		MongoDatabase: l.String("MONGO_DATABASE", "notifications"),
		KEK:           cryptox.LoadKEKSettings(&l),
		WebURL:        l.String("WEB_URL", "http://localhost:3000"),
		SMTP: SMTP{
			Host: l.String("SMTP_HOST", ""), Port: l.Int("SMTP_PORT", 587), User: l.String("SMTP_USER", ""),
			Password: l.String("SMTP_PASSWORD", ""), From: l.String("SMTP_FROM", "Atelier <noreply@localhost>"),
			Timeout: l.Duration("SMTP_TIMEOUT", 15*time.Second), Spacing: l.Duration("EMAIL_RATE_INTERVAL", 200*time.Millisecond),
		},
		Delivery: Delivery{
			Interval: l.Duration("DELIVERY_INTERVAL", 5*time.Second), MaxAttempts: l.Int("DELIVERY_MAX_ATTEMPTS", 8),
			Backoff: l.Duration("DELIVERY_BACKOFF", 30*time.Second), MaxBackoff: l.Duration("DELIVERY_MAX_BACKOFF", time.Hour),
			Batch: l.Int("DELIVERY_BATCH", 100),
		},
		AlertToken:          l.String("ALERT_WEBHOOK_TOKEN", ""),
		WebhookTimeout:      l.Duration("WEBHOOK_TIMEOUT", 10*time.Second),
		WebhookAllowPrivate: l.Bool("WEBHOOK_ALLOW_PRIVATE", false),
		WebhookAllowHTTP:    l.Bool("WEBHOOK_ALLOW_HTTP", false),
		TrainingNotice:      l.Duration("TRAINING_NOTICE", 30*24*time.Hour),
		TrainingInterval:    l.Duration("TRAINING_CHECK_INTERVAL", 24*time.Hour),
		MaxBroadcast:        l.Int("BROADCAST_MAX_RECIPIENTS", 5000),
		ContactTTL:          l.Duration("CONTACT_CACHE_TTL", 10*time.Minute),
	}
	if c.HTTPAddr == ":8080" {
		c.HTTPAddr = l.String("HTTP_ADDR", ":8089")
	}
	if c.MetricsAddr == ":9090" {
		c.MetricsAddr = l.String("METRICS_ADDR", ":9189")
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
	if d.Interval <= 0 || d.MaxAttempts < 1 || d.Backoff <= 0 || d.MaxBackoff < d.Backoff || d.Batch < 1 {
		errs = append(errs, errors.New("DELIVERY_INTERVAL, DELIVERY_BACKOFF must be positive, DELIVERY_MAX_ATTEMPTS and DELIVERY_BATCH at least 1, DELIVERY_MAX_BACKOFF ≥ DELIVERY_BACKOFF"))
	}
	if c.SMTP.Timeout <= 0 || c.SMTP.Spacing < 0 || c.SMTP.Port < 1 || c.SMTP.Port > 65535 {
		errs = append(errs, errors.New("SMTP_TIMEOUT must be positive, EMAIL_RATE_INTERVAL not negative, SMTP_PORT valid"))
	}
	if _, err := mail.ParseAddresses(c.SMTP.From); err != nil || c.SMTP.From == "" {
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

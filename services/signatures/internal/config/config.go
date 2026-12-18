// Package config loads the signatures service settings.
package config

import (
	"errors"
	"net/url"
	"time"

	"github.com/Atelier-Epita/intranet/pkg/config"
)

// Config is the signatures service configuration.
type Config struct {
	config.Common
	KafkaBrokers  []string
	PrincipalKey  string
	SigningKey    string
	MongoURI      string
	MongoDatabase string
	FilesURL      string
	// DocumensoURL is the internal base URL of the Documenso API (without /api/v2).
	DocumensoURL string
	// DocumensoToken is the team API token (api_...).
	DocumensoToken string
	// WebhookSecret is the secret configured on the Documenso webhook (X-Documenso-Secret).
	WebhookSecret string
	// DeleteAfterArchive removes completed documents from Documenso once archived in S3.
	DeleteAfterArchive bool
	// MaxDocumentBytes bounds a document to sign.
	MaxDocumentBytes int64
	// SyncInterval is the period of the reconciliation job (missed webhooks).
	SyncInterval time.Duration
	// SyncAfter is the age of an unchanged pending envelope before it is polled.
	SyncAfter time.Duration
}

// Load reads the configuration from env vars.
func Load() (Config, error) {
	var l config.Loader
	c := Config{
		Common:             config.LoadCommon(&l, "signatures"),
		KafkaBrokers:       l.List("KAFKA_BROKERS", []string{"localhost:19092"}),
		PrincipalKey:       l.Require("PRINCIPAL_PUBLIC_KEY"),
		SigningKey:         l.Require("PRINCIPAL_SIGNING_KEY"),
		MongoURI:           l.String("MONGO_URI", "mongodb://localhost:27017/?directConnection=true"),
		MongoDatabase:      l.String("MONGO_DATABASE", "signatures"),
		FilesURL:           l.String("FILES_URL", "http://localhost:8084"),
		DocumensoURL:       l.String("DOCUMENSO_URL", "http://localhost:3005"),
		DocumensoToken:     l.Require("DOCUMENSO_API_TOKEN"),
		WebhookSecret:      l.Require("DOCUMENSO_WEBHOOK_SECRET"),
		DeleteAfterArchive: l.Bool("SIGNATURES_DELETE_AFTER_ARCHIVE", true),
		MaxDocumentBytes:   int64(l.Int("SIGNATURES_MAX_DOCUMENT_BYTES", 10<<20)),
		SyncInterval:       l.Duration("SIGNATURES_SYNC_INTERVAL", 5*time.Minute),
		SyncAfter:          l.Duration("SIGNATURES_SYNC_AFTER", 10*time.Minute),
	}
	if c.HTTPAddr == ":8080" {
		c.HTTPAddr = l.String("HTTP_ADDR", ":8097")
	}
	if c.MetricsAddr == ":9090" {
		c.MetricsAddr = l.String("METRICS_ADDR", ":9197")
	}
	return c, errors.Join(l.Err(), c.validate())
}

func (c Config) validate() error {
	var errs []error
	if u, err := url.Parse(c.DocumensoURL); err != nil || (u.Scheme != "http" && u.Scheme != "https") || u.Host == "" {
		errs = append(errs, errors.New("DOCUMENSO_URL must be an http(s) URL"))
	}
	if c.WebhookSecret != "" && len(c.WebhookSecret) < 24 {
		errs = append(errs, errors.New("DOCUMENSO_WEBHOOK_SECRET must be at least 24 characters"))
	}
	if c.MaxDocumentBytes <= 0 {
		errs = append(errs, errors.New("SIGNATURES_MAX_DOCUMENT_BYTES must be positive"))
	}
	if c.SyncInterval <= 0 || c.SyncAfter < 0 {
		errs = append(errs, errors.New("SIGNATURES_SYNC_INTERVAL must be positive and SIGNATURES_SYNC_AFTER not negative"))
	}
	return errors.Join(errs...)
}

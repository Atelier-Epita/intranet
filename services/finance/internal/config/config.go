// Package config loads the finance service settings.
package config

import (
	"crypto/hmac"
	"crypto/sha256"
	"encoding/base64"
	"errors"
	"time"

	"github.com/Atelier-Epita/intranet/pkg/config"
	"github.com/Atelier-Epita/intranet/pkg/cryptox"
)

// Config is the finance service configuration.
type Config struct {
	config.Common
	KafkaBrokers  []string
	PrincipalKey  string
	SigningKey    string
	AuthzURL      string
	FilesURL      string
	MongoURI      string
	MongoDatabase string
	KEK           cryptox.KEKSettings
	// SearchKey keys the blind index of customer and supplier names (32 bytes).
	SearchKey []byte
	// BankTopic carries the bank-sync transaction events.
	BankTopic string
	// JobInterval is the period of the background jobs (PDF retries, quote expiry).
	JobInterval time.Duration
	// Timezone is the legal timezone of dates (invoice years, due dates).
	Timezone *time.Location
}

// Load reads the configuration from env vars.
func Load() (Config, error) {
	var l config.Loader
	c := Config{
		Common:        config.LoadCommon(&l, "finance"),
		KafkaBrokers:  l.List("KAFKA_BROKERS", []string{"localhost:19092"}),
		PrincipalKey:  l.Require("PRINCIPAL_PUBLIC_KEY"),
		SigningKey:    l.Require("PRINCIPAL_SIGNING_KEY"),
		AuthzURL:      l.String("AUTHZ_URL", "http://localhost:8081"),
		FilesURL:      l.String("FILES_URL", "http://localhost:8084"),
		MongoURI:      l.String("MONGO_URI", "mongodb://localhost:27017/?directConnection=true"),
		MongoDatabase: l.String("MONGO_DATABASE", "finance"),
		KEK:           cryptox.LoadKEKSettings(&l),
		BankTopic:     l.String("FINANCE_BANK_TOPIC", "bank.transaction.v1"),
		JobInterval:   l.Duration("FINANCE_JOB_INTERVAL", 5*time.Minute),
	}
	if c.HTTPAddr == ":8080" {
		c.HTTPAddr = l.String("HTTP_ADDR", ":8091")
	}
	if c.MetricsAddr == ":9090" {
		c.MetricsAddr = l.String("METRICS_ADDR", ":9191")
	}
	tz, tzErr := time.LoadLocation(l.String("FINANCE_TIMEZONE", "Europe/Paris"))
	c.Timezone = tz
	key, keyErr := searchKey(l.String("FINANCE_SEARCH_KEY", ""), c.KEK)
	c.SearchKey = key
	var errs []error
	if c.JobInterval <= 0 {
		errs = append(errs, errors.New("FINANCE_JOB_INTERVAL must be positive"))
	}
	return c, errors.Join(append(errs, l.Err(), tzErr, keyErr)...)
}

// searchKey decodes FINANCE_SEARCH_KEY or, with an env KEK, derives a dedicated key from it.
func searchKey(b64 string, kek cryptox.KEKSettings) ([]byte, error) {
	if b64 != "" {
		k, err := base64.StdEncoding.DecodeString(b64)
		if err != nil || len(k) != 32 {
			return nil, errors.New("FINANCE_SEARCH_KEY must be 32 base64 encoded bytes")
		}
		return k, nil
	}
	if kek.Source == "barbican" || kek.EnvKey == "" {
		return nil, errors.New("FINANCE_SEARCH_KEY is required with a Barbican KEK")
	}
	m := hmac.New(sha256.New, []byte(kek.EnvKey))
	m.Write([]byte("finance-search-index"))
	return m.Sum(nil), nil
}

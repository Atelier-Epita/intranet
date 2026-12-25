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
	"github.com/Atelier-Epita/intranet/services/finance/internal/afnor"
)

// Config is the finance service configuration.
type Config struct {
	config.Backend
	SigningKey string
	FilesURL   string
	// SignaturesURL is the signatures service; SignedRedirect the page shown after signing.
	SignaturesURL  string
	SignedRedirect string
	KEK            cryptox.KEKSettings
	// Platform is the approved e-invoicing platform, off without client ID.
	Platform afnor.Config
	// SearchKey keys the blind index of customer and supplier names (32 bytes).
	SearchKey []byte
	// Typst is the typst executable that prints the quotes.
	Typst string
	// BankTopic carries the bank-sync transaction events.
	BankTopic string
	// JobInterval is the period of the background jobs (PDF retries, quote expiry).
	JobInterval time.Duration
	// RetentionYears is how long the identity of a deleted individual is kept after the fiscal year of
	// their last accounting document.
	RetentionYears int
	// Timezone is the legal timezone of dates (invoice years, due dates).
	Timezone *time.Location
}

// Load reads the configuration from env vars.
func Load() (Config, error) {
	var l config.Loader
	c := Config{
		Backend:        config.LoadBackend(&l, "finance", ":8091", ":9191"),
		SigningKey:     l.Require("PRINCIPAL_SIGNING_KEY"),
		FilesURL:       l.String("FILES_URL", "http://localhost:8084"),
		SignaturesURL:  l.String("SIGNATURES_URL", "http://localhost:8097"),
		SignedRedirect: l.String("FINANCE_SIGNED_REDIRECT_URL", ""),
		Typst:          l.String("TYPST_BIN", "typst"),
		KEK:            cryptox.LoadKEKSettings(&l),
		BankTopic:      l.String("FINANCE_BANK_TOPIC", "bank.transaction.v1"),
		JobInterval:    l.Duration("FINANCE_JOB_INTERVAL", 5*time.Minute),
		RetentionYears: l.Int("FINANCE_RETENTION_YEARS", 10),
	}
	c.Platform = afnor.Config{
		FlowURL:      l.String("EINVOICING_FLOW_URL", "https://api.superpdp.tech/afnor-flow"),
		DirectoryURL: l.String("EINVOICING_DIRECTORY_URL", "https://api.superpdp.tech/afnor-directory"),
		TokenURL:     l.String("EINVOICING_TOKEN_URL", "https://api.superpdp.tech/oauth2/token"),
		ClientID:     l.String("EINVOICING_CLIENT_ID", ""),
		ClientSecret: l.String("EINVOICING_CLIENT_SECRET", ""),
	}
	var tzErr, keyErr, jobErr, platformErr error
	if (c.Platform.ClientID == "") != (c.Platform.ClientSecret == "") {
		platformErr = errors.New("EINVOICING_CLIENT_ID and EINVOICING_CLIENT_SECRET go together")
	}
	c.Timezone, tzErr = time.LoadLocation(l.String("FINANCE_TIMEZONE", "Europe/Paris"))
	c.SearchKey, keyErr = searchKey(l.String("FINANCE_SEARCH_KEY", ""), c.KEK)
	if c.JobInterval <= 0 {
		jobErr = errors.New("FINANCE_JOB_INTERVAL must be positive")
	}
	if c.RetentionYears < 1 {
		jobErr = errors.Join(jobErr, errors.New("FINANCE_RETENTION_YEARS must be positive"))
	}
	return c, errors.Join(jobErr, platformErr, l.Err(), tzErr, keyErr)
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

// Package config loads the bank-sync service settings and builds the enabled providers.
package config

import (
	"crypto/rsa"
	"errors"
	"fmt"
	"slices"
	"time"

	"github.com/Atelier-Epita/intranet/pkg/config"
	"github.com/Atelier-Epita/intranet/pkg/cryptox"
	"github.com/Atelier-Epita/intranet/services/bank-sync/internal/bank"
	"github.com/Atelier-Epita/intranet/services/bank-sync/internal/provider"
	"github.com/Atelier-Epita/intranet/services/bank-sync/internal/provider/enablebanking"
	"github.com/Atelier-Epita/intranet/services/bank-sync/internal/provider/mock"
	"github.com/Atelier-Epita/intranet/services/bank-sync/internal/provider/wise"
)

const day = 24 * time.Hour

// Config is the bank-sync service configuration.
type Config struct {
	config.Backend
	KEK cryptox.KEKSettings
	// Providers lists the enabled providers (BANK_PROVIDERS: mock, wise, enablebanking).
	Providers []string
	// SyncInterval is the period of the synchronisation job; ConsentInterval the consent check one.
	SyncInterval    time.Duration
	ConsentInterval time.Duration
	HTTPTimeout     time.Duration
	Bank            bank.Settings

	WiseURL    string
	WiseSCAKey string

	EnableBankingURL   string
	EnableBankingAppID string
	EnableBankingKey   string
	EnableBankingPSU   string
}

// Load reads the configuration from env vars.
func Load() (Config, error) {
	var l config.Loader
	c := Config{
		Backend:         config.LoadBackend(&l, "bank-sync", ":8092", ":9192"),
		KEK:             cryptox.LoadKEKSettings(&l),
		Providers:       l.List("BANK_PROVIDERS", []string{mock.Name}),
		SyncInterval:    l.Duration("BANK_SYNC_INTERVAL", 6*time.Hour),
		ConsentInterval: l.Duration("BANK_CONSENT_CHECK_INTERVAL", time.Hour),
		HTTPTimeout:     l.Duration("BANK_HTTP_TIMEOUT", 30*time.Second),
		Bank: bank.Settings{
			RedirectURL:     l.String("BANK_REDIRECT_URL", "http://localhost:3000/finance/bank/callback"),
			ConsentDuration: l.Duration("BANK_CONSENT_DURATION", 90*day),
			Lookback:        l.Duration("BANK_SYNC_LOOKBACK", 90*day),
			Overlap:         l.Duration("BANK_SYNC_OVERLAP", 3*day),
			ExpiringNotice:  l.Duration("BANK_CONSENT_NOTICE", 7*day),
			StateTTL:        l.Duration("BANK_CONSENT_STATE_TTL", time.Hour),
		},
		WiseURL:            l.String("WISE_API_URL", "https://api.wise.com"),
		WiseSCAKey:         l.String("WISE_SCA_PRIVATE_KEY", ""),
		EnableBankingURL:   l.String("ENABLEBANKING_API_URL", "https://api.enablebanking.com"),
		EnableBankingAppID: l.String("ENABLEBANKING_APP_ID", ""),
		EnableBankingKey:   l.String("ENABLEBANKING_PRIVATE_KEY", ""),
		EnableBankingPSU:   l.String("ENABLEBANKING_PSU_TYPE", "business"),
	}
	c.MongoDatabase = l.String("MONGO_DATABASE", "bank")
	return c, errors.Join(l.Err(), c.validate())
}

func (c Config) validate() error {
	var errs []error
	if c.SyncInterval <= 0 || c.ConsentInterval <= 0 || c.HTTPTimeout <= 0 {
		errs = append(errs, errors.New("BANK_SYNC_INTERVAL, BANK_CONSENT_CHECK_INTERVAL and BANK_HTTP_TIMEOUT must be positive"))
	}
	b := c.Bank
	if b.ConsentDuration <= 0 || b.ConsentDuration > 180*day || b.Lookback <= 0 || b.Overlap < 0 || b.ExpiringNotice <= 0 || b.StateTTL <= 0 {
		errs = append(errs, errors.New("BANK_CONSENT_DURATION (max 180 days), BANK_SYNC_LOOKBACK, BANK_CONSENT_NOTICE and BANK_CONSENT_STATE_TTL must be positive, BANK_SYNC_OVERLAP not negative"))
	}
	for _, p := range c.Providers {
		if !slices.Contains([]string{mock.Name, wise.Name, enablebanking.Name}, p) {
			errs = append(errs, fmt.Errorf("BANK_PROVIDERS: unknown provider %q", p))
		}
	}
	if c.IsProduction() && slices.Contains(c.Providers, mock.Name) {
		errs = append(errs, errors.New("BANK_PROVIDERS: the mock provider (default) is refused in production"))
	}
	if slices.Contains(c.Providers, enablebanking.Name) && (c.EnableBankingAppID == "" || c.EnableBankingKey == "") {
		errs = append(errs, errors.New("ENABLEBANKING_APP_ID and ENABLEBANKING_PRIVATE_KEY are required with the enablebanking provider"))
	}
	if c.EnableBankingPSU != "business" && c.EnableBankingPSU != "personal" {
		errs = append(errs, errors.New("ENABLEBANKING_PSU_TYPE must be business or personal"))
	}
	return errors.Join(errs...)
}

// Registry builds the enabled providers.
func (c Config) Registry() (provider.Registry, error) {
	var ps []provider.Provider
	for _, name := range c.Providers {
		client := provider.NewClient(name, c.HTTPTimeout)
		switch name {
		case mock.Name:
			ps = append(ps, &mock.Mock{})
		case wise.Name:
			var key *rsa.PrivateKey
			if c.WiseSCAKey != "" {
				var err error
				if key, err = provider.ParseRSAPrivateKey(c.WiseSCAKey); err != nil {
					return nil, fmt.Errorf("WISE_SCA_PRIVATE_KEY: %w", err)
				}
			}
			ps = append(ps, wise.New(c.WiseURL, client, key))
		case enablebanking.Name:
			key, err := provider.ParseRSAPrivateKey(c.EnableBankingKey)
			if err != nil {
				return nil, fmt.Errorf("ENABLEBANKING_PRIVATE_KEY: %w", err)
			}
			ps = append(ps, enablebanking.New(c.EnableBankingURL, c.EnableBankingAppID, key, c.EnableBankingPSU, client))
		}
	}
	return provider.NewRegistry(ps...), nil
}

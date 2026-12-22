// Package config loads the sales service settings.
package config

import (
	"errors"
	"time"

	"github.com/Atelier-Epita/intranet/pkg/config"
)

// Config is the sales service configuration.
type Config struct {
	config.Backend
	FinanceURL   string
	ProjectsURL  string
	InventoryURL string
	// PublicURL is the intranet address encoded in the QR codes of the labels.
	PublicURL string
	// Timezone is the time zone of order numbers and validity dates.
	Timezone *time.Location
	// PurgeDelay is the delay before a deleted catalogue entry is purged.
	PurgeDelay    time.Duration
	PurgeInterval time.Duration
}

// Load reads the configuration from env vars.
func Load() (Config, error) {
	var l config.Loader
	c := Config{
		Backend:       config.LoadBackend(&l, "sales", ":8095", ":9195"),
		FinanceURL:    l.String("FINANCE_URL", "http://localhost:8091"),
		ProjectsURL:   l.String("PROJECTS_URL", "http://localhost:8088"),
		InventoryURL:  l.String("INVENTORY_URL", "http://localhost:8085"),
		PublicURL:     l.String("SALES_PUBLIC_URL", "https://atelier-maker.fr"),
		PurgeDelay:    l.Duration("SALES_PURGE_DELAY", 30*24*time.Hour),
		PurgeInterval: l.Duration("SALES_PURGE_INTERVAL", time.Hour),
	}
	loc, err := time.LoadLocation(l.String("SALES_TIMEZONE", "Europe/Paris"))
	c.Timezone = loc
	if err = errors.Join(l.Err(), err); c.PurgeInterval <= 0 || c.PurgeDelay < 0 {
		err = errors.Join(err, errors.New("SALES_PURGE_INTERVAL must be positive, SALES_PURGE_DELAY not negative"))
	}
	return c, err
}

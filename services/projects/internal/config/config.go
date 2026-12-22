// Package config loads the projects service settings.
package config

import (
	"errors"
	"time"

	"github.com/Atelier-Epita/intranet/pkg/config"
)

// Config is the projects service configuration.
type Config struct {
	config.Backend
	SigningKey   string
	InventoryURL string
	// ProvisionInterval is the period of the job retrying pending role provisioning.
	ProvisionInterval time.Duration
	// PurgeDelay is the delay before a deleted project is purged.
	PurgeDelay    time.Duration
	PurgeInterval time.Duration
}

// Load reads the configuration from env vars.
func Load() (Config, error) {
	var l config.Loader
	c := Config{
		Backend:           config.LoadBackend(&l, "projects", ":8088", ":9188"),
		SigningKey:        l.Require("PRINCIPAL_SIGNING_KEY"),
		InventoryURL:      l.String("INVENTORY_URL", "http://localhost:8085"),
		ProvisionInterval: l.Duration("PROJECTS_PROVISION_INTERVAL", 30*time.Second),
		PurgeDelay:        l.Duration("PROJECTS_PURGE_DELAY", 30*24*time.Hour),
		PurgeInterval:     l.Duration("PROJECTS_PURGE_INTERVAL", time.Hour),
	}
	err := l.Err()
	if c.ProvisionInterval <= 0 || c.PurgeInterval <= 0 || c.PurgeDelay < 0 {
		err = errors.Join(err, errors.New("PROJECTS_PROVISION_INTERVAL and PROJECTS_PURGE_INTERVAL must be positive, PROJECTS_PURGE_DELAY not negative"))
	}
	return c, err
}

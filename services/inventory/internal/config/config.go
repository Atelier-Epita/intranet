// Package config loads the inventory service settings.
package config

import (
	"errors"
	"time"

	"github.com/Atelier-Epita/intranet/pkg/config"
)

// Config is the inventory service configuration.
type Config struct {
	config.Backend
	PublicURL           string
	Sites               []string
	PurgeDelay          time.Duration
	PurgeInterval       time.Duration
	MaintenanceInterval time.Duration
	CustodyTopic        string
	PurchaseTopic       string
}

// Load reads the configuration from env vars.
func Load() (Config, error) {
	var l config.Loader
	c := Config{
		Backend:             config.LoadBackend(&l, "inventory", ":8085", ":9185"),
		PublicURL:           l.String("INVENTORY_PUBLIC_URL", "https://atelier-maker.fr"),
		Sites:               l.List("INVENTORY_SITES", []string{"paris", "strasbourg"}),
		PurgeDelay:          l.Duration("INVENTORY_PURGE_DELAY", 24*time.Hour),
		PurgeInterval:       l.Duration("INVENTORY_PURGE_INTERVAL", time.Hour),
		MaintenanceInterval: l.Duration("INVENTORY_MAINTENANCE_INTERVAL", 15*time.Minute),
		CustodyTopic:        l.String("INVENTORY_CUSTODY_TOPIC", "borrowing.sheet.v1"),
		PurchaseTopic:       l.String("INVENTORY_PURCHASE_TOPIC", "finance.purchase.v1"),
	}
	err := l.Err()
	if c.PurgeDelay < 0 {
		err = errors.Join(err, errors.New("INVENTORY_PURGE_DELAY must not be negative"))
	}
	if c.PurgeInterval <= 0 || c.MaintenanceInterval <= 0 {
		err = errors.Join(err, errors.New("job intervals must be positive"))
	}
	return c, err
}

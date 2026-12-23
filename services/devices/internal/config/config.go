// Package config loads the devices service settings.
package config

import (
	"errors"
	"time"

	"github.com/Atelier-Epita/intranet/pkg/config"
	"github.com/Atelier-Epita/intranet/pkg/cryptox"
)

// Config is the devices service configuration.
type Config struct {
	config.Backend
	SigningKey   string
	InventoryURL string
	ProjectsURL  string
	KEK          cryptox.KEKSettings
	// OfflineAfter marks devices offline without contact for that long.
	OfflineAfter time.Duration
	// MaintenanceInterval is the period of the presence, job redelivery and stock retry job.
	MaintenanceInterval time.Duration
	// MoonrakerInterval is the period of the Moonraker poller.
	MoonrakerInterval time.Duration
	HTTPTimeout       time.Duration
	// AckTimeout requeues delivered jobs not acknowledged in time; MaxAttempts bounds deliveries.
	AckTimeout  time.Duration
	MaxAttempts int
	// RunTimeout fails running jobs without result for that long.
	RunTimeout time.Duration
}

// Load reads the configuration from env vars.
func Load() (Config, error) {
	var l config.Loader
	c := Config{
		Backend:             config.LoadBackend(&l, "devices", ":8094", ":9194"),
		SigningKey:          l.Require("PRINCIPAL_SIGNING_KEY"),
		InventoryURL:        l.String("INVENTORY_URL", "http://localhost:8085"),
		ProjectsURL:         l.String("PROJECTS_URL", "http://localhost:8088"),
		KEK:                 cryptox.LoadKEKSettings(&l),
		OfflineAfter:        l.Duration("DEVICES_OFFLINE_AFTER", 2*time.Minute),
		MaintenanceInterval: l.Duration("DEVICES_MAINTENANCE_INTERVAL", 30*time.Second),
		MoonrakerInterval:   l.Duration("DEVICES_MOONRAKER_INTERVAL", 30*time.Second),
		HTTPTimeout:         l.Duration("DEVICES_HTTP_TIMEOUT", 10*time.Second),
		AckTimeout:          l.Duration("DEVICES_JOB_ACK_TIMEOUT", 2*time.Minute),
		MaxAttempts:         l.Int("DEVICES_JOB_MAX_ATTEMPTS", 5),
		RunTimeout:          l.Duration("DEVICES_JOB_RUN_TIMEOUT", time.Hour),
	}
	return c, errors.Join(l.Err(), c.validate())
}

func (c Config) validate() error {
	if min(c.OfflineAfter, c.MaintenanceInterval, c.MoonrakerInterval, c.HTTPTimeout, c.AckTimeout, c.RunTimeout) <= 0 {
		return errors.New("DEVICES_* durations must be positive")
	}
	if c.MaxAttempts < 1 {
		return errors.New("DEVICES_JOB_MAX_ATTEMPTS must be at least 1")
	}
	return nil
}

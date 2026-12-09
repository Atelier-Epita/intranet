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
	config.Common
	KafkaBrokers  []string
	PrincipalKey  string
	SigningKey    string
	AuthzURL      string
	InventoryURL  string
	SalesURL      string
	MongoURI      string
	MongoDatabase string
	KEK           cryptox.KEKSettings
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
		Common:              config.LoadCommon(&l, "devices"),
		KafkaBrokers:        l.List("KAFKA_BROKERS", []string{"localhost:19092"}),
		PrincipalKey:        l.Require("PRINCIPAL_PUBLIC_KEY"),
		SigningKey:          l.Require("PRINCIPAL_SIGNING_KEY"),
		AuthzURL:            l.String("AUTHZ_URL", "http://localhost:8081"),
		InventoryURL:        l.String("INVENTORY_URL", "http://localhost:8085"),
		SalesURL:            l.String("SALES_URL", "http://localhost:8095"),
		MongoURI:            l.String("MONGO_URI", "mongodb://localhost:27017/?directConnection=true"),
		MongoDatabase:       l.String("MONGO_DATABASE", "devices"),
		KEK:                 cryptox.LoadKEKSettings(&l),
		OfflineAfter:        l.Duration("DEVICES_OFFLINE_AFTER", 2*time.Minute),
		MaintenanceInterval: l.Duration("DEVICES_MAINTENANCE_INTERVAL", 30*time.Second),
		MoonrakerInterval:   l.Duration("DEVICES_MOONRAKER_INTERVAL", 30*time.Second),
		HTTPTimeout:         l.Duration("DEVICES_HTTP_TIMEOUT", 10*time.Second),
		AckTimeout:          l.Duration("DEVICES_JOB_ACK_TIMEOUT", 2*time.Minute),
		MaxAttempts:         l.Int("DEVICES_JOB_MAX_ATTEMPTS", 5),
		RunTimeout:          l.Duration("DEVICES_JOB_RUN_TIMEOUT", time.Hour),
	}
	if c.HTTPAddr == ":8080" {
		c.HTTPAddr = l.String("HTTP_ADDR", ":8094")
	}
	if c.MetricsAddr == ":9090" {
		c.MetricsAddr = l.String("METRICS_ADDR", ":9194")
	}
	return c, errors.Join(l.Err(), c.validate())
}

func (c Config) validate() error {
	if c.OfflineAfter <= 0 || c.MaintenanceInterval <= 0 || c.MoonrakerInterval <= 0 || c.HTTPTimeout <= 0 ||
		c.AckTimeout <= 0 || c.RunTimeout <= 0 {
		return errors.New("DEVICES_* durations must be positive")
	}
	if c.MaxAttempts < 1 {
		return errors.New("DEVICES_JOB_MAX_ATTEMPTS must be at least 1")
	}
	return nil
}

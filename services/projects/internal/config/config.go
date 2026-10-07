// Package config loads the projects service settings.
package config

import (
	"errors"
	"time"

	"github.com/Atelier-Epita/intranet/pkg/config"
)

// Config is the projects service configuration.
type Config struct {
	config.Common
	KafkaBrokers  []string
	PrincipalKey  string
	SigningKey    string
	AuthzURL      string
	InventoryURL  string
	MongoURI      string
	MongoDatabase string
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
		Common:            config.LoadCommon(&l, "projects"),
		KafkaBrokers:      l.List("KAFKA_BROKERS", []string{"localhost:19092"}),
		PrincipalKey:      l.Require("PRINCIPAL_PUBLIC_KEY"),
		SigningKey:        l.Require("PRINCIPAL_SIGNING_KEY"),
		AuthzURL:          l.String("AUTHZ_URL", "http://localhost:8081"),
		InventoryURL:      l.String("INVENTORY_URL", "http://localhost:8085"),
		MongoURI:          l.String("MONGO_URI", "mongodb://localhost:27017/?directConnection=true"),
		MongoDatabase:     l.String("MONGO_DATABASE", "projects"),
		ProvisionInterval: l.Duration("PROJECTS_PROVISION_INTERVAL", 30*time.Second),
		PurgeDelay:        l.Duration("PROJECTS_PURGE_DELAY", 30*24*time.Hour),
		PurgeInterval:     l.Duration("PROJECTS_PURGE_INTERVAL", time.Hour),
	}
	if c.HTTPAddr == ":8080" {
		c.HTTPAddr = l.String("HTTP_ADDR", ":8088")
	}
	if c.MetricsAddr == ":9090" {
		c.MetricsAddr = l.String("METRICS_ADDR", ":9188")
	}
	err := l.Err()
	if c.ProvisionInterval <= 0 || c.PurgeInterval <= 0 || c.PurgeDelay < 0 {
		err = errors.Join(err, errors.New("PROJECTS_PROVISION_INTERVAL and PROJECTS_PURGE_INTERVAL must be positive, PROJECTS_PURGE_DELAY not negative"))
	}
	return c, err
}

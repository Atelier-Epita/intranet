// Package config loads the inventory service settings.
package config

import (
	"errors"
	"time"

	"github.com/Atelier-Epita/intranet/pkg/config"
)

// Config is the inventory service configuration.
type Config struct {
	config.Common
	KafkaBrokers        []string
	PrincipalKey        string
	AuthzURL            string
	MongoURI            string
	MongoDatabase       string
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
		Common:              config.LoadCommon(&l, "inventory"),
		KafkaBrokers:        l.List("KAFKA_BROKERS", []string{"localhost:19092"}),
		PrincipalKey:        l.Require("PRINCIPAL_PUBLIC_KEY"),
		AuthzURL:            l.String("AUTHZ_URL", "http://localhost:8081"),
		MongoURI:            l.String("MONGO_URI", "mongodb://localhost:27017/?directConnection=true"),
		MongoDatabase:       l.String("MONGO_DATABASE", "inventory"),
		PublicURL:           l.String("INVENTORY_PUBLIC_URL", "https://atelier-maker.fr"),
		Sites:               l.List("INVENTORY_SITES", []string{"paris", "strasbourg"}),
		PurgeDelay:          l.Duration("INVENTORY_PURGE_DELAY", 24*time.Hour),
		PurgeInterval:       l.Duration("INVENTORY_PURGE_INTERVAL", time.Hour),
		MaintenanceInterval: l.Duration("INVENTORY_MAINTENANCE_INTERVAL", 15*time.Minute),
		CustodyTopic:        l.String("INVENTORY_CUSTODY_TOPIC", "borrowing.sheet.v1"),
		PurchaseTopic:       l.String("INVENTORY_PURCHASE_TOPIC", "finance.purchase.v1"),
	}
	if c.HTTPAddr == ":8080" {
		c.HTTPAddr = l.String("HTTP_ADDR", ":8085")
	}
	if c.MetricsAddr == ":9090" {
		c.MetricsAddr = l.String("METRICS_ADDR", ":9185")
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

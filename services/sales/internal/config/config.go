// Package config loads the sales service settings.
package config

import (
	"errors"
	"time"

	"github.com/Atelier-Epita/intranet/pkg/config"
)

// Config is the sales service configuration.
type Config struct {
	config.Common
	KafkaBrokers []string
	PrincipalKey string
	AuthzURL     string
	FinanceURL   string
	ProjectsURL  string
	InventoryURL string
	// PublicURL is the intranet address encoded in the QR codes of the labels.
	PublicURL string
	// Timezone is the time zone of order numbers and validity dates.
	Timezone      *time.Location
	MongoURI      string
	MongoDatabase string
	// PurgeDelay is the delay before a deleted catalogue entry is purged.
	PurgeDelay    time.Duration
	PurgeInterval time.Duration
}

// Load reads the configuration from env vars.
func Load() (Config, error) {
	var l config.Loader
	c := Config{
		Common:        config.LoadCommon(&l, "sales"),
		KafkaBrokers:  l.List("KAFKA_BROKERS", []string{"localhost:19092"}),
		PrincipalKey:  l.Require("PRINCIPAL_PUBLIC_KEY"),
		AuthzURL:      l.String("AUTHZ_URL", "http://localhost:8081"),
		FinanceURL:    l.String("FINANCE_URL", "http://localhost:8091"),
		ProjectsURL:   l.String("PROJECTS_URL", "http://localhost:8088"),
		InventoryURL:  l.String("INVENTORY_URL", "http://localhost:8085"),
		PublicURL:     l.String("SALES_PUBLIC_URL", "https://atelier-maker.fr"),
		MongoURI:      l.String("MONGO_URI", "mongodb://localhost:27017/?directConnection=true"),
		MongoDatabase: l.String("MONGO_DATABASE", "sales"),
		PurgeDelay:    l.Duration("SALES_PURGE_DELAY", 30*24*time.Hour),
		PurgeInterval: l.Duration("SALES_PURGE_INTERVAL", time.Hour),
	}
	if c.HTTPAddr == ":8080" {
		c.HTTPAddr = l.String("HTTP_ADDR", ":8095")
	}
	if c.MetricsAddr == ":9090" {
		c.MetricsAddr = l.String("METRICS_ADDR", ":9195")
	}
	err := l.Err()
	loc, tzErr := time.LoadLocation(l.String("SALES_TIMEZONE", "Europe/Paris"))
	c.Timezone, err = loc, errors.Join(err, tzErr)
	if c.PurgeInterval <= 0 || c.PurgeDelay < 0 {
		err = errors.Join(err, errors.New("SALES_PURGE_INTERVAL must be positive, SALES_PURGE_DELAY not negative"))
	}
	return c, err
}

// Package config loads the audit service settings.
package config

import (
	"errors"
	"time"

	"github.com/Atelier-Epita/intranet/pkg/config"
)

// Config is the audit service configuration.
type Config struct {
	// Backend holds the MongoDB database of the addresses and of the verified state of immudb.
	config.Backend
	ImmudbAddress  string
	ImmudbPort     int
	ImmudbUser     string
	ImmudbPassword string
	ImmudbDatabase string
	ImmudbTLS      config.TLS
	// ImmudbPublicKey is the PEM public key (or its file) with which the server signs its state, "" to skip the check.
	ImmudbPublicKey string
	// IPRetention is how long the address of an actor is kept.
	IPRetention time.Duration
}

// Load reads the configuration from env vars.
func Load() (Config, error) {
	var l config.Loader
	c := Config{
		Backend:         config.LoadBackend(&l, "audit", ":8080", ":9090"),
		ImmudbAddress:   l.String("IMMUDB_ADDRESS", "localhost"),
		ImmudbPort:      l.Int("IMMUDB_PORT", 3322),
		ImmudbUser:      l.String("IMMUDB_USER", "immudb"),
		ImmudbPassword:  l.Require("IMMUDB_PASSWORD"),
		ImmudbDatabase:  l.String("IMMUDB_DATABASE", "defaultdb"),
		ImmudbTLS:       config.LoadTLS(&l, "IMMUDB"),
		ImmudbPublicKey: l.String("IMMUDB_SERVER_PUBLIC_KEY", ""),
		IPRetention:     l.Duration("AUDIT_IP_RETENTION", 365*24*time.Hour),
	}
	if c.IPRetention <= 0 {
		return c, errors.Join(l.Err(), errors.New("AUDIT_IP_RETENTION must be positive"))
	}
	return c, l.Err()
}

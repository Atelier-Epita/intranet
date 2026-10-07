// Package config loads the audit service settings.
package config

import "github.com/Atelier-Epita/intranet/pkg/config"

// Config is the audit service configuration.
type Config struct {
	config.Common
	KafkaBrokers   []string
	PrincipalKey   string
	AuthzURL       string
	ImmudbAddress  string
	ImmudbPort     int
	ImmudbUser     string
	ImmudbPassword string
	ImmudbDatabase string
	ImmudbStateDir string
}

// Load reads the configuration from env vars.
func Load() (Config, error) {
	var l config.Loader
	c := Config{
		Common:         config.LoadCommon(&l, "audit"),
		KafkaBrokers:   l.List("KAFKA_BROKERS", []string{"localhost:19092"}),
		PrincipalKey:   l.Require("PRINCIPAL_PUBLIC_KEY"),
		AuthzURL:       l.String("AUTHZ_URL", "http://localhost:8081"),
		ImmudbAddress:  l.String("IMMUDB_ADDRESS", "localhost"),
		ImmudbPort:     l.Int("IMMUDB_PORT", 3322),
		ImmudbUser:     l.String("IMMUDB_USER", "immudb"),
		ImmudbPassword: l.Require("IMMUDB_PASSWORD"),
		ImmudbDatabase: l.String("IMMUDB_DATABASE", "defaultdb"),
		ImmudbStateDir: l.String("IMMUDB_STATE_DIR", ""),
	}
	return c, l.Err()
}

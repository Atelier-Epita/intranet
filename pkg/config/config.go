// Package config loads service configuration from environment variables.
package config

import (
	"errors"
	"fmt"
	"os"
	"strconv"
	"strings"
	"time"
)

// Loader reads env vars and accumulates parsing errors.
type Loader struct {
	errs []error
}

func (l *Loader) lookup(key string) (string, bool) {
	v, ok := os.LookupEnv(key)
	if !ok || strings.TrimSpace(v) == "" {
		return "", false
	}
	return strings.TrimSpace(v), true
}

// String returns the value of key or def.
func (l *Loader) String(key, def string) string {
	if v, ok := l.lookup(key); ok {
		return v
	}
	return def
}

// Require returns the value of key and records an error if it is missing.
func (l *Loader) Require(key string) string {
	v, ok := l.lookup(key)
	if !ok {
		l.errs = append(l.errs, fmt.Errorf("%s is required", key))
	}
	return v
}

// Int returns key parsed as an int or def.
func (l *Loader) Int(key string, def int) int {
	v, ok := l.lookup(key)
	if !ok {
		return def
	}
	n, err := strconv.Atoi(v)
	if err != nil {
		l.errs = append(l.errs, fmt.Errorf("%s: %w", key, err))
		return def
	}
	return n
}

// Bool returns key parsed as a bool or def.
func (l *Loader) Bool(key string, def bool) bool {
	v, ok := l.lookup(key)
	if !ok {
		return def
	}
	b, err := strconv.ParseBool(v)
	if err != nil {
		l.errs = append(l.errs, fmt.Errorf("%s: %w", key, err))
		return def
	}
	return b
}

// Duration returns key parsed as a time.Duration or def.
func (l *Loader) Duration(key string, def time.Duration) time.Duration {
	v, ok := l.lookup(key)
	if !ok {
		return def
	}
	d, err := time.ParseDuration(v)
	if err != nil {
		l.errs = append(l.errs, fmt.Errorf("%s: %w", key, err))
		return def
	}
	return d
}

// List returns key split on commas or def.
func (l *Loader) List(key string, def []string) []string {
	v, ok := l.lookup(key)
	if !ok {
		return def
	}
	var out []string
	for _, p := range strings.Split(v, ",") {
		if p = strings.TrimSpace(p); p != "" {
			out = append(out, p)
		}
	}
	return out
}

// Err returns every error recorded so far.
func (l *Loader) Err() error {
	return errors.Join(l.errs...)
}

// Environment names.
const (
	EnvDevelopment = "development"
	EnvTest        = "test"
	EnvProduction  = "production"
)

// Common holds settings shared by every service.
type Common struct {
	Service      string
	Env          string
	HTTPAddr     string
	MetricsAddr  string
	LogLevel     string
	OTLPEndpoint string
	// InternalCAFile is a PEM bundle trusted by the HTTPS calls, next to the system authorities.
	InternalCAFile string
	// AllowInsecureInternal accepts clear or unauthenticated internal connections in production, for
	// clusters whose network encrypts them.
	AllowInsecureInternal bool
}

// LoadCommon reads the settings shared by every service, listening on :8080 and :9090 by default.
func LoadCommon(l *Loader, service string) Common {
	return LoadCommonAt(l, service, ":8080", ":9090")
}

// LoadCommonAt is LoadCommon with the default listen addresses of the service.
func LoadCommonAt(l *Loader, service, httpAddr, metricsAddr string) Common {
	c := Common{
		Service:      service,
		Env:          l.String("APP_ENV", EnvProduction),
		HTTPAddr:     l.String("HTTP_ADDR", httpAddr),
		MetricsAddr:  l.String("METRICS_ADDR", metricsAddr),
		LogLevel:     l.String("LOG_LEVEL", "info"),
		OTLPEndpoint: l.String("OTEL_EXPORTER_OTLP_ENDPOINT", ""),

		InternalCAFile:        l.String("INTERNAL_CA_FILE", ""),
		AllowInsecureInternal: l.Bool("ALLOW_INSECURE_INTERNAL", false),
	}
	switch c.Env {
	case EnvDevelopment, EnvTest, EnvProduction:
	default:
		l.errs = append(l.errs, fmt.Errorf("APP_ENV: unknown environment %q", c.Env))
	}
	return c
}

// IsProduction reports whether the service runs in production.
func (c Common) IsProduction() bool { return c.Env == EnvProduction }

// Backend holds the settings shared by the services with a database, Kafka and authz.
type Backend struct {
	Common
	Kafka Kafka
	// PrincipalKey is the public key of the gateway, PrincipalServiceKeys those of the services ("name=key").
	PrincipalKey         string
	PrincipalServiceKeys []string
	// PrincipalSigningKey is the private key of the service, "" when it signs nothing.
	PrincipalSigningKey string
	AuthzURL            string
	MongoURI            string
	MongoDatabase       string
}

// LoadBackend reads Backend; the database is named after the service unless MONGO_DATABASE is set.
func LoadBackend(l *Loader, service, httpAddr, metricsAddr string) Backend {
	return Backend{
		Common:               LoadCommonAt(l, service, httpAddr, metricsAddr),
		Kafka:                LoadKafka(l),
		PrincipalKey:         l.Require("PRINCIPAL_PUBLIC_KEY"),
		PrincipalServiceKeys: l.List("PRINCIPAL_SERVICE_KEYS", nil),
		PrincipalSigningKey:  l.String("PRINCIPAL_SIGNING_KEY", ""),
		AuthzURL:             l.String("AUTHZ_URL", "http://localhost:8081"),
		MongoURI:             l.String("MONGO_URI", "mongodb://localhost:27017/?directConnection=true"),
		MongoDatabase:        l.String("MONGO_DATABASE", service),
	}
}

// Validate refuses the settings that are unsafe in production.
func (b Backend) Validate() error {
	return errors.Join(b.ValidateServiceKeys(b.PrincipalServiceKeys), b.ValidateKafka(b.Kafka))
}

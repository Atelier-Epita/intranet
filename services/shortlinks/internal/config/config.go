// Package config loads the shortlinks service settings.
package config

import (
	"errors"
	"net/url"
	"time"

	"github.com/Atelier-Epita/intranet/pkg/config"
)

// MaxIDLength bounds SHORTLINKS_MIN_LENGTH: 22 characters carry 132 random bits.
const MaxIDLength = 22

// Config is the shortlinks service configuration.
type Config struct {
	config.Common
	KafkaBrokers  []string
	PrincipalKey  string
	MongoURI      string
	MongoDatabase string
	// PublicWebURL is the web origin the short links point to (<PublicWebURL>/s/<id>).
	PublicWebURL string
	// TTL is the lifetime of a link, renewed each time the same path is shared again.
	TTL time.Duration
	// MinLength is the length of a new ID; it only grows when this length keeps colliding.
	MinLength int
}

// Load reads the configuration from env vars.
func Load() (Config, error) {
	var l config.Loader
	c := Config{
		Common:        config.LoadCommon(&l, "shortlinks"),
		KafkaBrokers:  l.List("KAFKA_BROKERS", []string{"localhost:19092"}),
		PrincipalKey:  l.Require("PRINCIPAL_PUBLIC_KEY"),
		MongoURI:      l.String("MONGO_URI", "mongodb://localhost:27017/?directConnection=true"),
		MongoDatabase: l.String("MONGO_DATABASE", "shortlinks"),
		PublicWebURL:  l.String("PUBLIC_WEB_URL", "http://localhost:3000"),
		TTL:           l.Duration("SHORTLINKS_TTL", 180*24*time.Hour),
		MinLength:     l.Int("SHORTLINKS_MIN_LENGTH", 6),
	}
	if c.HTTPAddr == ":8080" {
		c.HTTPAddr = l.String("HTTP_ADDR", ":8099")
	}
	if c.MetricsAddr == ":9090" {
		c.MetricsAddr = l.String("METRICS_ADDR", ":9199")
	}
	return c, errors.Join(l.Err(), c.validate())
}

func (c Config) validate() error {
	var errs []error
	if u, err := url.Parse(c.PublicWebURL); err != nil || (u.Scheme != "http" && u.Scheme != "https") || u.Host == "" {
		errs = append(errs, errors.New("PUBLIC_WEB_URL must be an http(s) URL"))
	}
	if c.TTL < time.Hour {
		errs = append(errs, errors.New("SHORTLINKS_TTL must be at least 1h"))
	}
	if c.MinLength < 4 || c.MinLength > MaxIDLength {
		errs = append(errs, errors.New("SHORTLINKS_MIN_LENGTH must be between 4 and 22"))
	}
	return errors.Join(errs...)
}

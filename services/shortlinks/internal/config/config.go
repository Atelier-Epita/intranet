// Package config loads the shortlinks service settings.
package config

import (
	"errors"
	"net/url"
	"time"

	"github.com/Atelier-Epita/intranet/pkg/config"
	"github.com/Atelier-Epita/intranet/services/shortlinks/internal/link"
)

// Config is the shortlinks service configuration.
type Config struct {
	config.Backend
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
		Backend:      config.LoadBackend(&l, "shortlinks", ":8099", ":9199"),
		PublicWebURL: l.String("PUBLIC_WEB_URL", "http://localhost:3000"),
		TTL:          l.Duration("SHORTLINKS_TTL", 180*24*time.Hour),
		MinLength:    l.Int("SHORTLINKS_MIN_LENGTH", 6),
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
	if c.MinLength < 4 || c.MinLength > link.MaxLength {
		errs = append(errs, errors.New("SHORTLINKS_MIN_LENGTH must be between 4 and 22"))
	}
	return errors.Join(errs...)
}

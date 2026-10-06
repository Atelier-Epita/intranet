// Package config loads the events service settings.
package config

import (
	"errors"
	"fmt"
	"net/url"
	"strings"
	"time"

	"github.com/Atelier-Epita/intranet/pkg/config"
)

// Google holds the Google Calendar push settings.
type Google struct {
	SAJSONFile string
	CalendarID string
	// ReconcileInterval is the period of the full resynchronisation job.
	ReconcileInterval time.Duration
}

// Enabled reports whether the Google Calendar integration is configured.
func (g Google) Enabled() bool { return g.SAJSONFile != "" && g.CalendarID != "" }

// Config is the events service configuration.
type Config struct {
	config.Common
	KafkaBrokers    []string
	PrincipalKey    string
	SigningKey      string
	AuthzURL        string
	MongoURI        string
	MongoDatabase   string
	PublicURL       string
	DefaultTimezone string
	CalendarName    string
	PurgeDelay      time.Duration
	PurgeInterval   time.Duration
	Google          Google
}

// Load reads the configuration from env vars.
func Load() (Config, error) {
	var l config.Loader
	c := Config{
		Common:          config.LoadCommon(&l, "events"),
		KafkaBrokers:    l.List("KAFKA_BROKERS", []string{"localhost:19092"}),
		PrincipalKey:    l.Require("PRINCIPAL_PUBLIC_KEY"),
		SigningKey:      l.Require("PRINCIPAL_SIGNING_KEY"),
		AuthzURL:        l.String("AUTHZ_URL", "http://localhost:8081"),
		MongoURI:        l.String("MONGO_URI", "mongodb://localhost:27017/?directConnection=true"),
		MongoDatabase:   l.String("MONGO_DATABASE", "events"),
		PublicURL:       strings.TrimRight(l.String("EVENTS_PUBLIC_URL", "http://localhost:8080"), "/"),
		DefaultTimezone: l.String("DEFAULT_TIMEZONE", "Europe/Paris"),
		CalendarName:    l.String("EVENTS_CALENDAR_NAME", "Atelier"),
		PurgeDelay:      l.Duration("EVENT_PURGE_DELAY", 30*24*time.Hour),
		PurgeInterval:   l.Duration("EVENT_PURGE_INTERVAL", time.Hour),
		Google: Google{
			SAJSONFile:        l.String("GOOGLE_SA_JSON_FILE", ""),
			CalendarID:        l.String("GOOGLE_CALENDAR_ID", ""),
			ReconcileInterval: l.Duration("GOOGLE_RECONCILE_INTERVAL", 30*time.Minute),
		},
	}
	if c.HTTPAddr == ":8080" {
		c.HTTPAddr = l.String("HTTP_ADDR", ":8086")
	}
	if c.MetricsAddr == ":9090" {
		c.MetricsAddr = l.String("METRICS_ADDR", ":9186")
	}
	err := l.Err()
	if _, terr := time.LoadLocation(c.DefaultTimezone); terr != nil {
		err = errors.Join(err, fmt.Errorf("DEFAULT_TIMEZONE: %w", terr))
	}
	if u, uerr := url.Parse(c.PublicURL); uerr != nil || u.Scheme == "" || u.Host == "" {
		err = errors.Join(err, errors.New("EVENTS_PUBLIC_URL must be an absolute URL"))
	}
	if c.PurgeDelay < 0 || c.PurgeInterval <= 0 || c.Google.ReconcileInterval <= 0 {
		err = errors.Join(err, errors.New("purge and reconcile durations must be positive"))
	}
	if c.IsProduction() && !c.Google.Enabled() {
		err = errors.Join(err, errors.New("GOOGLE_SA_JSON_FILE and GOOGLE_CALENDAR_ID are required in production"))
	}
	return c, err
}

// Host returns the host of the public URL, used as the ICS UID domain.
func (c Config) Host() string {
	u, err := url.Parse(c.PublicURL)
	if err != nil {
		return "localhost"
	}
	return u.Hostname()
}

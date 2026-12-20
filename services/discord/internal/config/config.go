// Package config loads the discord service settings.
package config

import (
	"errors"
	"net/url"
	"time"

	"github.com/Atelier-Epita/intranet/pkg/config"
)

// MaxSyncWindow is the widest window the public events API serves.
const MaxSyncWindow = 62 * 24 * time.Hour

// Config is the discord service configuration.
type Config struct {
	config.Common
	KafkaBrokers  []string
	PrincipalKey  string
	SigningKey    string
	MongoURI      string
	MongoDatabase string
	EventsURL     string
	AuthzURL      string
	// ApplicationID is the Discord application (client) ID.
	ApplicationID string
	// ClientSecret is the OAuth2 client secret (account linking).
	ClientSecret string
	// BotToken is the bot token; empty disables the integration.
	BotToken string
	// RedirectURL is the account linking redirect (web callback page).
	RedirectURL string
	// PublicWebURL is the public site base URL (event links in Discord descriptions).
	PublicWebURL string
	// SyncWindow selects the occurrences pushed to Discord.
	SyncWindow time.Duration
	// ReconcileInterval is the period of the full role + event reconcile.
	ReconcileInterval time.Duration
}

// Enabled reports whether a bot token is configured.
func (c Config) Enabled() bool { return c.BotToken != "" }

// Load reads the configuration from env vars.
func Load() (Config, error) {
	var l config.Loader
	c := Config{
		Common:            config.LoadCommon(&l, "discord"),
		KafkaBrokers:      l.List("KAFKA_BROKERS", []string{"localhost:19092"}),
		PrincipalKey:      l.Require("PRINCIPAL_PUBLIC_KEY"),
		SigningKey:        l.Require("PRINCIPAL_SIGNING_KEY"),
		MongoURI:          l.String("MONGO_URI", "mongodb://localhost:27017/?directConnection=true"),
		MongoDatabase:     l.String("MONGO_DATABASE", "discord"),
		EventsURL:         l.String("EVENTS_URL", "http://localhost:8086"),
		AuthzURL:          l.String("AUTHZ_URL", "http://localhost:8081"),
		ApplicationID:     l.String("DISCORD_APPLICATION_ID", ""),
		ClientSecret:      l.String("DISCORD_CLIENT_SECRET", ""),
		BotToken:          l.String("DISCORD_BOT_TOKEN", ""),
		RedirectURL:       l.String("DISCORD_REDIRECT_URL", ""),
		PublicWebURL:      l.String("PUBLIC_WEB_URL", "http://localhost:5173"),
		SyncWindow:        l.Duration("DISCORD_SYNC_WINDOW", 360*time.Hour),
		ReconcileInterval: l.Duration("DISCORD_RECONCILE_INTERVAL", 15*time.Minute),
	}
	if c.HTTPAddr == ":8080" {
		c.HTTPAddr = l.String("HTTP_ADDR", ":8098")
	}
	if c.MetricsAddr == ":9090" {
		c.MetricsAddr = l.String("METRICS_ADDR", ":9198")
	}
	return c, errors.Join(l.Err(), c.validate())
}

func httpURL(s string) bool {
	u, err := url.Parse(s)
	return err == nil && (u.Scheme == "http" || u.Scheme == "https") && u.Host != ""
}

func (c Config) validate() error {
	var errs []error
	if c.SyncWindow <= 0 || c.SyncWindow > MaxSyncWindow {
		errs = append(errs, errors.New("DISCORD_SYNC_WINDOW must be positive and at most 62 days"))
	}
	if c.ReconcileInterval <= 0 {
		errs = append(errs, errors.New("DISCORD_RECONCILE_INTERVAL must be positive"))
	}
	if !httpURL(c.PublicWebURL) || !httpURL(c.EventsURL) || !httpURL(c.AuthzURL) {
		errs = append(errs, errors.New("PUBLIC_WEB_URL, EVENTS_URL and AUTHZ_URL must be http(s) URLs"))
	}
	if !c.Enabled() {
		return errors.Join(errs...)
	}
	if c.ApplicationID == "" || c.ClientSecret == "" {
		errs = append(errs, errors.New("DISCORD_APPLICATION_ID and DISCORD_CLIENT_SECRET are required with DISCORD_BOT_TOKEN"))
	}
	if !httpURL(c.RedirectURL) {
		errs = append(errs, errors.New("DISCORD_REDIRECT_URL must be an http(s) URL"))
	}
	return errors.Join(errs...)
}

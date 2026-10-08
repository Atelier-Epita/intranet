// Package config loads the members service settings.
package config

import (
	"errors"
	"time"

	"github.com/Atelier-Epita/intranet/pkg/config"
	"github.com/Atelier-Epita/intranet/pkg/cryptox"
)

// Google holds the Workspace (Admin SDK Directory API) settings.
type Google struct {
	SAJSONFile   string
	AdminSubject string
	Domain       string
}

// Enabled reports whether the Workspace integration is configured.
func (g Google) Enabled() bool { return g.SAJSONFile != "" && g.AdminSubject != "" }

// Keycloak holds the Keycloak Admin REST API settings.
type Keycloak struct {
	URL          string
	Realm        string
	ClientID     string
	ClientSecret string
	GoogleIDP    string
}

// Enabled reports whether the Keycloak integration is configured.
func (k Keycloak) Enabled() bool { return k.URL != "" && k.ClientID != "" && k.ClientSecret != "" }

// Config is the members service configuration.
type Config struct {
	config.Common
	KafkaBrokers    []string
	PrincipalKey    string
	AuthzURL        string
	MongoURI        string
	MongoDatabase   string
	KEK             cryptox.KEKSettings
	Google          Google
	Keycloak        Keycloak
	PurgeDelay      time.Duration
	PurgeInterval   time.Duration
	RenewalInterval time.Duration
	TermStartMonth  int
	DefaultStatus   string
}

// Load reads the configuration from env vars.
func Load() (Config, error) {
	var l config.Loader
	c := Config{
		Common:        config.LoadCommon(&l, "members"),
		KafkaBrokers:  l.List("KAFKA_BROKERS", []string{"localhost:19092"}),
		PrincipalKey:  l.Require("PRINCIPAL_PUBLIC_KEY"),
		AuthzURL:      l.String("AUTHZ_URL", "http://localhost:8081"),
		MongoURI:      l.String("MONGO_URI", "mongodb://localhost:27017/?directConnection=true"),
		MongoDatabase: l.String("MONGO_DATABASE", "members"),
		KEK:           cryptox.LoadKEKSettings(&l),
		Google: Google{
			SAJSONFile:   l.String("GOOGLE_SA_JSON_FILE", ""),
			AdminSubject: l.String("GOOGLE_ADMIN_SUBJECT", ""),
			Domain:       l.String("GOOGLE_DOMAIN", "atelier-maker.fr"),
		},
		Keycloak: Keycloak{
			URL:          l.String("KEYCLOAK_URL", ""),
			Realm:        l.String("KEYCLOAK_REALM", "atelier"),
			ClientID:     l.String("KEYCLOAK_CLIENT_ID", ""),
			ClientSecret: l.String("KEYCLOAK_CLIENT_SECRET", ""),
			GoogleIDP:    l.String("KEYCLOAK_GOOGLE_IDP_ALIAS", "google"),
		},
		PurgeDelay:      l.Duration("MEMBER_PURGE_DELAY", 15*24*time.Hour),
		PurgeInterval:   l.Duration("MEMBER_PURGE_INTERVAL", time.Hour),
		RenewalInterval: l.Duration("MEMBERSHIP_RENEWAL_INTERVAL", 6*time.Hour),
		TermStartMonth:  l.Int("MEMBERSHIP_TERM_START_MONTH", 9),
		DefaultStatus:   l.String("MEMBER_DEFAULT_STATUS", "active"),
	}
	if c.HTTPAddr == ":8080" {
		c.HTTPAddr = l.String("HTTP_ADDR", ":8082")
	}
	err := l.Err()
	if c.TermStartMonth < 1 || c.TermStartMonth > 12 {
		err = errors.Join(err, errors.New("MEMBERSHIP_TERM_START_MONTH must be between 1 and 12"))
	}
	if c.PurgeDelay < 0 {
		err = errors.Join(err, errors.New("MEMBER_PURGE_DELAY must not be negative"))
	}
	if c.IsProduction() && (!c.Google.Enabled() || !c.Keycloak.Enabled()) {
		err = errors.Join(err, errors.New("google and keycloak provisioning must be configured in production"))
	}
	return c, err
}

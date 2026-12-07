// Package config loads the authz service settings.
package config

import (
	"errors"
	"time"

	"github.com/Atelier-Epita/intranet/pkg/config"
	"github.com/Atelier-Epita/intranet/pkg/cryptox"
)

// devPepper is only accepted outside production.
const devPepper = "dev-only-api-key-pepper"

// Config is the authz service configuration.
type Config struct {
	config.Common
	KafkaBrokers   []string
	PrincipalKey   string
	MongoURI       string
	MongoDatabase  string
	PermifyAddr    string
	PermifyTenant  string
	PermifyAPIKey  string
	APIKeyPepper   string
	DefaultRole    string
	StepUpACR      string
	StepUpMaxAge   time.Duration
	ReconcileEvery time.Duration
	Keycloak       Keycloak
	KEK            cryptox.KEKSettings
	WebAuthn       WebAuthn
}

// WebAuthn holds the relying party settings of security key registration and step-up.
type WebAuthn struct {
	RPID    string
	RPName  string
	Origins []string
}

// Keycloak holds the optional Keycloak sync settings; disabled when URL is empty.
type Keycloak struct {
	URL          string
	Realm        string
	ClientID     string
	ClientSecret string
	RoleClient   string
	SyncEvery    time.Duration
	Logins       bool
}

// Enabled reports whether Keycloak sync is configured.
func (k Keycloak) Enabled() bool { return k.URL != "" }

// Load reads the configuration from env vars.
func Load() (Config, error) {
	var l config.Loader
	c := Config{
		Common:         config.LoadCommon(&l, "authz"),
		KafkaBrokers:   l.List("KAFKA_BROKERS", []string{"localhost:19092"}),
		PrincipalKey:   l.Require("PRINCIPAL_PUBLIC_KEY"),
		MongoURI:       l.String("MONGO_URI", "mongodb://localhost:27017/?directConnection=true"),
		MongoDatabase:  l.String("MONGO_DATABASE", "authz"),
		PermifyAddr:    l.String("PERMIFY_ADDR", "localhost:3478"),
		PermifyTenant:  l.String("PERMIFY_TENANT", "t1"),
		PermifyAPIKey:  l.String("PERMIFY_API_KEY", ""),
		DefaultRole:    l.String("DEFAULT_ROLE_FOR_USERS", ""),
		StepUpACR:      l.String("STEP_UP_ACR", "passkey"),
		StepUpMaxAge:   l.Duration("STEP_UP_MAX_AGE", 15*time.Minute),
		ReconcileEvery: l.Duration("AUTHZ_RECONCILE_INTERVAL", 5*time.Minute),
		Keycloak: Keycloak{
			URL:          l.String("KEYCLOAK_URL", ""),
			Realm:        l.String("KEYCLOAK_REALM", "atelier"),
			ClientID:     l.String("KEYCLOAK_CLIENT_ID", ""),
			ClientSecret: l.String("KEYCLOAK_CLIENT_SECRET", ""),
			RoleClient:   l.String("KEYCLOAK_ROLE_CLIENT", ""),
			SyncEvery:    l.Duration("KEYCLOAK_SYNC_INTERVAL", 5*time.Minute),
			Logins:       l.Bool("KEYCLOAK_LOGIN_EVENTS", true),
		},
		KEK: cryptox.LoadKEKSettings(&l),
	}
	c.WebAuthn.RPName = l.String("WEBAUTHN_RP_NAME", "L'Atelier")
	// authz listens on 8081 unless HTTP_ADDR is set.
	c.HTTPAddr = l.String("HTTP_ADDR", ":8081")
	var errs []error
	if c.IsProduction() {
		c.APIKeyPepper = l.Require("AUTHZ_APIKEY_PEPPER")
		c.WebAuthn.RPID = l.Require("WEBAUTHN_RP_ID")
		c.WebAuthn.Origins = l.List("WEBAUTHN_ORIGINS", nil)
		if len(c.WebAuthn.Origins) == 0 {
			errs = append(errs, errors.New("WEBAUTHN_ORIGINS is required in production"))
		}
	} else {
		c.APIKeyPepper = l.String("AUTHZ_APIKEY_PEPPER", devPepper)
		c.WebAuthn.RPID = l.String("WEBAUTHN_RP_ID", "localhost")
		c.WebAuthn.Origins = l.List("WEBAUTHN_ORIGINS", []string{"http://localhost:3000"})
	}
	if c.Keycloak.Enabled() && (c.Keycloak.ClientID == "" || c.Keycloak.ClientSecret == "") {
		errs = append(errs, errors.New("KEYCLOAK_CLIENT_ID and KEYCLOAK_CLIENT_SECRET are required with KEYCLOAK_URL"))
	}
	if c.ReconcileEvery <= 0 || c.StepUpMaxAge <= 0 || c.Keycloak.SyncEvery <= 0 {
		errs = append(errs, errors.New("intervals must be positive"))
	}
	return c, errors.Join(append([]error{l.Err()}, errs...)...)
}

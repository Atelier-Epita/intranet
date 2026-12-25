// Package config loads the members service settings.
package config

import (
	"errors"
	"time"

	"github.com/Atelier-Epita/intranet/pkg/config"
	"github.com/Atelier-Epita/intranet/pkg/cryptox"
	"github.com/Atelier-Epita/intranet/services/members/internal/owndata"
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
	config.Backend
	KEK cryptox.KEKSettings
	// SigningKey signs the calls to the signatures service; without it documents cannot be signed.
	SigningKey    string
	FilesURL      string
	SignaturesURL string
	// OwnData are the services read by the personal data export.
	OwnData owndata.URLs
	// SignedRedirect is the page shown after signing a document.
	SignedRedirect  string
	Google          Google
	Keycloak        Keycloak
	PurgeDelay      time.Duration
	PurgeInterval   time.Duration
	ProvisioningTTL time.Duration
	RenewalInterval time.Duration
	TermStartMonth  int
	DefaultStatus   string
}

// Load reads the configuration from env vars.
func Load() (Config, error) {
	var l config.Loader
	c := Config{
		Backend:        config.LoadBackend(&l, "members", ":8082", ":9090"),
		KEK:            cryptox.LoadKEKSettings(&l),
		SigningKey:     l.String("PRINCIPAL_SIGNING_KEY", ""),
		FilesURL:       l.String("FILES_URL", "http://localhost:8084"),
		SignaturesURL:  l.String("SIGNATURES_URL", "http://localhost:8097"),
		SignedRedirect: l.String("MEMBERS_SIGNED_REDIRECT_URL", ""),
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
		ProvisioningTTL: l.Duration("MEMBER_PROVISIONING_TTL", 30*24*time.Hour),
		RenewalInterval: l.Duration("MEMBERSHIP_RENEWAL_INTERVAL", 6*time.Hour),
		TermStartMonth:  l.Int("MEMBERSHIP_TERM_START_MONTH", 9),
		DefaultStatus:   l.String("MEMBER_DEFAULT_STATUS", "active"),
	}
	c.OwnData = owndata.URLs{
		Authz: c.AuthzURL, Files: c.FilesURL,
		Audit:         l.String("AUDIT_URL", "http://localhost:8083"),
		Borrowing:     l.String("BORROWING_URL", "http://localhost:8087"),
		Devices:       l.String("DEVICES_URL", "http://localhost:8094"),
		Discord:       l.String("DISCORD_URL", "http://localhost:8098"),
		Events:        l.String("EVENTS_URL", "http://localhost:8086"),
		Finance:       l.String("FINANCE_URL", "http://localhost:8091"),
		Inventory:     l.String("INVENTORY_URL", "http://localhost:8085"),
		Notifications: l.String("NOTIFICATIONS_URL", "http://localhost:8089"),
		Projects:      l.String("PROJECTS_URL", "http://localhost:8088"),
		Sales:         l.String("SALES_URL", "http://localhost:8095"),
	}
	err := l.Err()
	if c.TermStartMonth < 1 || c.TermStartMonth > 12 {
		err = errors.Join(err, errors.New("MEMBERSHIP_TERM_START_MONTH must be between 1 and 12"))
	}
	if c.PurgeDelay < 0 {
		err = errors.Join(err, errors.New("MEMBER_PURGE_DELAY must not be negative"))
	}
	if c.ProvisioningTTL <= 0 {
		err = errors.Join(err, errors.New("MEMBER_PROVISIONING_TTL must be positive"))
	}
	if c.IsProduction() && (!c.Google.Enabled() || !c.Keycloak.Enabled()) {
		err = errors.Join(err, errors.New("google and keycloak provisioning must be configured in production"))
	}
	return c, err
}

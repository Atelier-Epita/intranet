// Package bank manages bank connections, accounts and transactions, and synchronises them from
// the providers.
package bank

import (
	"time"

	"github.com/Atelier-Epita/intranet/pkg/arn"
	"github.com/Atelier-Epita/intranet/services/bank-sync/internal/provider"
)

// Connection statuses.
const (
	// StatusPending waits for the user consent (redirect flow).
	StatusPending = "pending"
	StatusActive  = "active"
	// StatusExpired means the consent ended or was revoked: the connection must be recreated.
	StatusExpired = "expired"
	// StatusError means the provider rejected the stored credentials.
	StatusError   = "error"
	StatusDeleted = "deleted"
)

// Account statuses.
const (
	AccountActive = "active"
	// AccountDisconnected marks accounts of deleted connections (history kept).
	AccountDisconnected = "disconnected"
)

// Sync error codes (never provider messages, which may hold personal data).
const (
	SyncErrConsent     = "consent"
	SyncErrCredentials = "credentials"
	SyncErrUnavailable = "unavailable"
)

// Connection links a site to a provider with encrypted credentials.
type Connection struct {
	ID          string                `bson:"_id" json:"id"`
	SiteID      string                `bson:"site_id" json:"site_id"`
	Provider    string                `bson:"provider" json:"provider"`
	Name        string                `bson:"name" json:"name"`
	Institution *provider.Institution `bson:"institution,omitempty" json:"institution,omitempty"`
	Status      string                `bson:"status" json:"status"`
	// AuthURL is the consent URL while the connection is pending.
	AuthURL   string     `bson:"auth_url,omitempty" json:"auth_url,omitempty"`
	ExpiresAt *time.Time `bson:"expires_at,omitempty" json:"expires_at,omitempty"`
	// ExpiringNotifiedAt is set once bank.connection.consent_expiring was published.
	ExpiringNotifiedAt *time.Time `bson:"expiring_notified_at,omitempty" json:"-"`
	// Secret is the provider credential sealed with the keyring (subject = connection ID).
	Secret         string     `bson:"secret,omitempty" json:"-"`
	StateHash      string     `bson:"state_hash,omitempty" json:"-"`
	StateExpiresAt *time.Time `bson:"state_expires_at,omitempty" json:"-"`
	LastSyncAt     *time.Time `bson:"last_sync_at,omitempty" json:"last_sync_at,omitempty"`
	LastSyncError  string     `bson:"last_sync_error,omitempty" json:"last_sync_error,omitempty"`
	CreatedBy      string     `bson:"created_by" json:"created_by"`
	CreatedAt      time.Time  `bson:"created_at" json:"created_at"`
	UpdatedAt      time.Time  `bson:"updated_at" json:"updated_at"`
	DeletedAt      *time.Time `bson:"deleted_at,omitempty" json:"deleted_at,omitempty"`
}

// ARN returns the connection ARN (audit resource).
func (c Connection) ARN() arn.ARN { return arn.New("finance", c.SiteID, "connection", c.ID) }

// Balance is a balance snapshot.
type Balance struct {
	AmountCents int64     `bson:"amount_cents" json:"amount_cents"`
	Currency    string    `bson:"currency" json:"currency"`
	Type        string    `bson:"type" json:"type"`
	At          time.Time `bson:"at" json:"at"`
}

// Account is a synchronised bank account. Only the masked IBAN is stored.
type Account struct {
	ID           string `bson:"_id" json:"id"`
	SiteID       string `bson:"site_id" json:"site_id"`
	ConnectionID string `bson:"connection_id" json:"connection_id"`
	Provider     string `bson:"provider" json:"provider"`
	// Ref is the provider account reference.
	Ref        string   `bson:"ref" json:"-"`
	Name       string   `bson:"name" json:"name"`
	IBANMasked string   `bson:"iban_masked,omitempty" json:"iban_masked,omitempty"`
	Currency   string   `bson:"currency" json:"currency"`
	Balance    *Balance `bson:"balance,omitempty" json:"balance,omitempty"`
	Status     string   `bson:"status" json:"status"`
	// SyncedUntil is the last booking date fully imported.
	SyncedUntil *time.Time `bson:"synced_until,omitempty" json:"synced_until,omitempty"`
	LastSyncAt  *time.Time `bson:"last_sync_at,omitempty" json:"last_sync_at,omitempty"`
	CreatedAt   time.Time  `bson:"created_at" json:"created_at"`
	UpdatedAt   time.Time  `bson:"updated_at" json:"updated_at"`
}

// ARN returns the account ARN, checked with finance.account.* permissions.
func (a Account) ARN() arn.ARN { return arn.New("finance", a.SiteID, "account", a.ID) }

// Transaction is a booked transaction; (account_id, provider_id) is unique.
type Transaction struct {
	ID           string `bson:"_id" json:"id"`
	SiteID       string `bson:"site_id" json:"site_id"`
	AccountID    string `bson:"account_id" json:"account_id"`
	ConnectionID string `bson:"connection_id" json:"connection_id"`
	ProviderID   string `bson:"provider_id" json:"provider_id"`
	// BookingDate and ValueDate are ISO dates (YYYY-MM-DD).
	BookingDate  string    `bson:"booking_date" json:"booking_date"`
	ValueDate    string    `bson:"value_date,omitempty" json:"value_date,omitempty"`
	AmountCents  int64     `bson:"amount_cents" json:"amount_cents"`
	Currency     string    `bson:"currency" json:"currency"`
	Counterparty string    `bson:"counterparty,omitempty" json:"counterparty,omitempty"`
	Remittance   string    `bson:"remittance,omitempty" json:"remittance,omitempty"`
	Category     string    `bson:"category,omitempty" json:"category,omitempty"`
	ImportedAt   time.Time `bson:"imported_at" json:"imported_at"`
}

// SiteARN returns the site ARN, the target of site-level checks and the parent of every check.
func SiteARN(site string) arn.ARN { return arn.New("settings", site, "site", site) }

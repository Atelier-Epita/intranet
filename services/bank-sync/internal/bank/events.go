package bank

import "time"

// Topics and event types.
const (
	// TransactionTopic carries imported transactions (consumed by finance).
	TransactionTopic     = "bank.transaction.v1"
	EventTxImported      = "bank.transaction.imported"
	ConnectionTopic      = "bank.connection.v1"
	EventCreated         = "bank.connection.created"
	EventAuthorized      = "bank.connection.authorized"
	EventConsentExpiring = "bank.connection.consent_expiring"
	EventConsentExpired  = "bank.connection.consent_expired"
	EventDeleted         = "bank.connection.deleted"
)

// ImportedData is the payload of bank.transaction.imported (finance contract: exactly these fields).
type ImportedData struct {
	TransactionID string `json:"transaction_id"`
	AccountID     string `json:"account_id"`
	SiteID        string `json:"site_id"`
	AmountCents   int64  `json:"amount_cents"`
	Currency      string `json:"currency"`
	BookingDate   string `json:"booking_date"`
	Counterparty  string `json:"counterparty"`
	Remittance    string `json:"remittance"`
}

func imported(t Transaction) ImportedData {
	return ImportedData{TransactionID: t.ID, AccountID: t.AccountID, SiteID: t.SiteID, AmountCents: t.AmountCents,
		Currency: t.Currency, BookingDate: t.BookingDate, Counterparty: t.Counterparty, Remittance: t.Remittance}
}

// ConnectionData is the payload of bank.connection.* events (no credentials).
type ConnectionData struct {
	ConnectionID string     `json:"connection_id"`
	SiteID       string     `json:"site_id"`
	Provider     string     `json:"provider"`
	Status       string     `json:"status"`
	ExpiresAt    *time.Time `json:"expires_at,omitempty"`
}

func connectionData(c Connection) ConnectionData {
	return ConnectionData{ConnectionID: c.ID, SiteID: c.SiteID, Provider: c.Provider, Status: c.Status, ExpiresAt: c.ExpiresAt}
}

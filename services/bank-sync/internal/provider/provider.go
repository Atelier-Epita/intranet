// Package provider defines the read-only bank data provider interface and its shared types.
package provider

import (
	"context"
	"errors"
	"fmt"
	"slices"
	"strings"
	"time"
)

// Errors returned by providers.
var (
	// ErrConsent means the provider consent is missing, revoked or expired: the connection must be renewed.
	ErrConsent = errors.New("provider: consent expired or revoked")
	// ErrCredentials means the stored credentials were rejected.
	ErrCredentials = errors.New("provider: invalid credentials")
	// ErrUnsupported means the provider does not implement the operation.
	ErrUnsupported = errors.New("provider: unsupported operation")
	// ErrInput means the connection input is invalid for the provider.
	ErrInput = errors.New("provider: invalid input")
)

// Start describes a new connection.
type Start struct {
	// ConnectionID identifies the connection (used in redirect flows).
	ConnectionID string
	// State is the opaque value echoed back by the redirect flow.
	State string
	// RedirectURL is where the bank sends the user back.
	RedirectURL string
	// Token is the API token of token based providers (Wise).
	Token string
	// Institution is the bank (ASPSP) name and country for aggregators.
	Institution Institution
	// ValidUntil is the requested consent end.
	ValidUntil time.Time
}

// Institution identifies a bank for aggregators.
type Institution struct {
	Name    string `bson:"name" json:"name"`
	Country string `bson:"country" json:"country"`
}

// Started is the outcome of Start: either an authorisation URL (redirect flow) or a ready session.
type Started struct {
	AuthURL string
	Session *Session
}

// Session holds what a provider needs to read data. Secret is encrypted at rest.
type Session struct {
	// Secret is the provider credential (API token, session ID).
	Secret string
	// ExpiresAt is the consent end, nil when the credential does not expire.
	ExpiresAt *time.Time
}

// Account is a bank account seen by a provider.
type Account struct {
	// Ref is the provider reference of the account (stable across syncs).
	Ref      string
	Name     string
	IBAN     string
	Currency string
	Balance  *Balance
}

// Balance is a balance snapshot.
type Balance struct {
	AmountCents int64
	Currency    string
	Type        string
	At          time.Time
}

// Transaction is a booked bank transaction.
type Transaction struct {
	// ID is the provider identifier, the deduplication key within an account.
	ID           string
	BookingDate  time.Time
	ValueDate    *time.Time
	AmountCents  int64
	Currency     string
	Counterparty string
	Remittance   string
	Category     string
}

// Provider reads accounts and transactions from one bank data source. Implementations are read-only.
type Provider interface {
	// Name is the provider identifier stored on connections.
	Name() string
	// Start begins a connection.
	Start(ctx context.Context, in Start) (Started, error)
	// Complete finishes a redirect flow with the authorisation code.
	Complete(ctx context.Context, code string) (Session, error)
	// Accounts lists the accounts of a session, with their balances.
	Accounts(ctx context.Context, s Session) ([]Account, error)
	// Transactions lists the booked transactions of an account between from and to (dates, inclusive).
	Transactions(ctx context.Context, s Session, accountRef string, from, to time.Time) ([]Transaction, error)
	// Revoke ends the session at the provider (best effort).
	Revoke(ctx context.Context, s Session) error
}

// Registry holds the enabled providers by name.
type Registry map[string]Provider

// NewRegistry indexes providers by name.
func NewRegistry(ps ...Provider) Registry {
	r := Registry{}
	for _, p := range ps {
		r[p.Name()] = p
	}
	return r
}

// Get returns the named provider.
func (r Registry) Get(name string) (Provider, bool) {
	p, ok := r[name]
	return p, ok
}

// Names returns the enabled provider names, sorted.
func (r Registry) Names() []string {
	out := make([]string, 0, len(r))
	for n := range r {
		out = append(out, n)
	}
	slices.Sort(out)
	return out
}

// ParseCents converts a decimal amount ("-12.3", "4", "0.05") into signed cents. More than two
// decimals are accepted only when the extra digits are zeros.
func ParseCents(s string) (int64, error) {
	s = strings.TrimSpace(s)
	neg := strings.HasPrefix(s, "-")
	s = strings.TrimLeft(s, "+-")
	whole, frac, _ := strings.Cut(s, ".")
	if whole == "" && frac == "" {
		return 0, fmt.Errorf("provider: invalid amount %q", s)
	}
	frac = strings.TrimRight(frac, "0")
	if len(frac) > 2 {
		return 0, fmt.Errorf("provider: amount %q has more than 2 decimals", s)
	}
	frac += strings.Repeat("0", 2-len(frac))
	var v int64
	for _, r := range whole + frac {
		if r < '0' || r > '9' || v > (1<<62)/10 {
			return 0, fmt.Errorf("provider: invalid amount %q", s)
		}
		v = v*10 + int64(r-'0')
	}
	if neg {
		v = -v
	}
	return v, nil
}

// MaskIBAN keeps the last 4 characters of an IBAN and masks the rest ("•••• 1234").
func MaskIBAN(iban string) string {
	iban = strings.ReplaceAll(strings.ToUpper(iban), " ", "")
	if len(iban) <= 4 {
		return ""
	}
	return "•••• " + iban[len(iban)-4:]
}

// Day truncates t to its UTC date.
func Day(t time.Time) time.Time {
	y, m, d := t.UTC().Date()
	return time.Date(y, m, d, 0, 0, 0, 0, time.UTC)
}

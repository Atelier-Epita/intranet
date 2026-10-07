// Package mock is a deterministic fake bank for development and tests: the same session and dates
// always yield the same accounts and transactions.
package mock

import (
	"context"
	"crypto/sha256"
	"encoding/binary"
	"fmt"
	"net/url"
	"strings"
	"time"

	"github.com/Atelier-Epita/intranet/services/bank-sync/internal/provider"
)

// Name is the provider identifier.
const Name = "mock"

// ConsentDays is the consent duration of mock sessions.
const ConsentDays = 90

// Mock implements provider.Provider.
type Mock struct {
	Now func() time.Time
}

// New returns a mock provider.
func New() *Mock { return &Mock{Now: time.Now} }

// Name implements provider.Provider.
func (m *Mock) Name() string { return Name }

func (m *Mock) session(secret string) *provider.Session {
	exp := m.Now().UTC().Add(ConsentDays * 24 * time.Hour)
	return &provider.Session{Secret: secret, ExpiresAt: &exp}
}

// Start returns a ready session, or, when an institution is given, a redirect URL straight to
// the callback (to exercise the consent flow locally).
func (m *Mock) Start(_ context.Context, in provider.Start) (provider.Started, error) {
	if in.Institution.Name == "" {
		return provider.Started{Session: m.session("mock-" + in.ConnectionID)}, nil
	}
	if in.RedirectURL == "" {
		return provider.Started{}, fmt.Errorf("%w: redirect URL required", provider.ErrInput)
	}
	q := url.Values{"code": {"mock-" + in.ConnectionID}, "state": {in.State}}
	sep := "?"
	if strings.Contains(in.RedirectURL, "?") {
		sep = "&"
	}
	return provider.Started{AuthURL: in.RedirectURL + sep + q.Encode()}, nil
}

// Complete accepts codes issued by Start.
func (m *Mock) Complete(_ context.Context, code string) (provider.Session, error) {
	if !strings.HasPrefix(code, "mock-") {
		return provider.Session{}, provider.ErrCredentials
	}
	return *m.session(code), nil
}

// Revoke does nothing.
func (m *Mock) Revoke(context.Context, provider.Session) error { return nil }

func hash(parts ...string) uint64 {
	h := sha256.Sum256([]byte(strings.Join(parts, "\x1f")))
	return binary.BigEndian.Uint64(h[:8])
}

// Accounts returns a current account and a savings account.
func (m *Mock) Accounts(_ context.Context, s provider.Session) ([]provider.Account, error) {
	if !strings.HasPrefix(s.Secret, "mock-") {
		return nil, provider.ErrCredentials
	}
	now := provider.Day(m.Now())
	out := make([]provider.Account, 0, 2)
	for i, name := range []string{"Compte courant", "Livret A"} {
		ref := fmt.Sprintf("%s-%d", s.Secret, i)
		iban := fmt.Sprintf("FR7630002%018d", hash(ref)%1e18)
		out = append(out, provider.Account{Ref: ref, Name: name, IBAN: iban, Currency: "EUR",
			Balance: &provider.Balance{AmountCents: int64(hash(ref, "balance")%5_000_000) + 100_000, Currency: "EUR",
				Type: "CLBD", At: now}})
	}
	return out, nil
}

var counterparties = []string{"SumUp Payments", "Leroy Merlin", "EPITA", "Adhérent", "Fournisseur Bois & Co", "Orange"}

// Transactions returns 0 to 2 transactions per day, derived from the account and the date.
func (m *Mock) Transactions(_ context.Context, _ provider.Session, ref string, from, to time.Time) ([]provider.Transaction, error) {
	var out []provider.Transaction
	for d := provider.Day(from); !d.After(provider.Day(to)); d = d.AddDate(0, 0, 1) {
		day := d.Format(time.DateOnly)
		for n := range hash(ref, day) % 3 {
			h := hash(ref, day, fmt.Sprint(n))
			cents := int64(h%50_000) + 100
			if h%3 != 0 {
				cents = -cents
			}
			cp := counterparties[h%uint64(len(counterparties))]
			rem := fmt.Sprintf("Opération %s-%d", day, n)
			if cents > 0 && h%2 == 0 {
				rem = fmt.Sprintf("Règlement facture F-PARIS-%d-%04d", d.Year(), h%200+1)
			}
			out = append(out, provider.Transaction{
				ID: fmt.Sprintf("%s-%s-%d", ref, day, n), BookingDate: d, ValueDate: &d, AmountCents: cents,
				Currency: "EUR", Counterparty: cp, Remittance: rem, Category: "mock",
			})
		}
	}
	return out, nil
}

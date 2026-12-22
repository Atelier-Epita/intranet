package testenv

import (
	"context"
	"sync"
	"time"

	"github.com/Atelier-Epita/intranet/services/bank-sync/internal/provider"
)

// FakeName is the name of the scriptable provider.
const FakeName = "fake"

// Fake is a scriptable redirect-flow provider: codes "ok" succeed, the rest fail.
type Fake struct {
	mu sync.Mutex
	// Accs and Txs (per account ref) are returned by Accounts and Transactions.
	Accs []provider.Account
	Txs  map[string][]provider.Transaction
	// Err fails every data call; TxErr fails Transactions only; StartErr fails Start; RevokeErr fails Revoke.
	Err, TxErr, StartErr, RevokeErr error
	// Expires is the consent end of completed sessions and SessionSecret their credential.
	Expires       *time.Time
	SessionSecret string
	// LastStart is the last Start input; Windows records the requested date ranges.
	LastStart provider.Start
	Windows   [][2]time.Time
	Revoked   []string
}

// Name implements provider.Provider.
func (f *Fake) Name() string { return FakeName }

// Start implements provider.Provider.
func (f *Fake) Start(_ context.Context, in provider.Start) (provider.Started, error) {
	f.mu.Lock()
	defer f.mu.Unlock()
	f.LastStart = in
	return provider.Started{AuthURL: "https://bank.example/auth?state=" + in.State}, f.StartErr
}

// Complete implements provider.Provider.
func (f *Fake) Complete(_ context.Context, code string) (provider.Session, error) {
	if code != "ok" {
		return provider.Session{}, provider.ErrConsent
	}
	return provider.Session{Secret: f.SessionSecret, ExpiresAt: f.Expires}, nil
}

// Accounts implements provider.Provider.
func (f *Fake) Accounts(context.Context, provider.Session) ([]provider.Account, error) {
	f.mu.Lock()
	defer f.mu.Unlock()
	return f.Accs, f.Err
}

// Transactions implements provider.Provider.
func (f *Fake) Transactions(_ context.Context, _ provider.Session, ref string, from, to time.Time) ([]provider.Transaction, error) {
	f.mu.Lock()
	defer f.mu.Unlock()
	f.Windows = append(f.Windows, [2]time.Time{from, to})
	if f.TxErr != nil {
		return nil, f.TxErr
	}
	return f.Txs[ref], f.Err
}

// Revoke implements provider.Provider.
func (f *Fake) Revoke(_ context.Context, s provider.Session) error {
	f.mu.Lock()
	defer f.mu.Unlock()
	f.Revoked = append(f.Revoked, s.Secret)
	return f.RevokeErr
}

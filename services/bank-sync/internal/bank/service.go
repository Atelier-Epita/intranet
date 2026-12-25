package bank

import (
	"context"
	"errors"
	"log/slog"
	"time"

	"go.mongodb.org/mongo-driver/v2/bson"

	"github.com/Atelier-Epita/intranet/pkg/audit"
	"github.com/Atelier-Epita/intranet/pkg/clock"
	"github.com/Atelier-Epita/intranet/pkg/cryptox"
	"github.com/Atelier-Epita/intranet/pkg/docstore"
	"github.com/Atelier-Epita/intranet/pkg/ids"
	"github.com/Atelier-Epita/intranet/pkg/mongox"
	"github.com/Atelier-Epita/intranet/pkg/problem"
	"github.com/Atelier-Epita/intranet/services/bank-sync/internal/provider"
	"github.com/Atelier-Epita/intranet/services/bank-sync/internal/store"
)

// Keyring seals provider credentials per connection and transaction texts per account (cryptox.Keyring).
type Keyring interface {
	SealField(ctx context.Context, subject, field, s string) (string, error)
	OpenField(ctx context.Context, subject, field, sealed string) (string, error)
	Shred(ctx context.Context, subject string) error
}

// Settings tune the synchronisation.
type Settings struct {
	// RedirectURL receives the user back from the bank consent page (the web callback page).
	RedirectURL string
	// ConsentDuration is the consent validity requested from aggregators.
	ConsentDuration time.Duration
	// Lookback is the history imported on the first sync of an account.
	Lookback time.Duration
	// Overlap is re-read before the last synced date (late bookings).
	Overlap time.Duration
	// ExpiringNotice is how long before expiry bank.connection.consent_expiring is published.
	ExpiringNotice time.Duration
	// StateTTL bounds the time to complete a consent flow.
	StateTTL time.Duration
}

// Service handles bank commands, queries and synchronisation.
type Service struct {
	Store     *store.Store
	Keys      Keyring
	KEK       cryptox.KEK // seals the texts of the published transactions
	Providers provider.Registry
	Settings  Settings
	Log       *slog.Logger
	Clock     clock.Func
}

// Errors of missing resources, also returned for those the caller may not read.
var (
	ErrConnNotFound    = problem.NotFound("connection_not_found", "connection not found")
	ErrAccountNotFound = problem.NotFound("account_not_found", "account not found")
)

// unavailable maps store errors; nil stays nil.
func unavailable(err error) error {
	if err == nil {
		return nil
	}
	return problem.Unavailable("bank store unavailable").Wrap(err)
}

// providerErr maps provider errors to problems.
func providerErr(err error) error {
	switch {
	case errors.Is(err, provider.ErrInput):
		return problem.Validation(map[string]string{"provider": "invalid input for this provider"}).Wrap(err)
	case errors.Is(err, provider.ErrCredentials):
		return problem.Validation(map[string]string{"token": "rejected by the provider"}).Wrap(err)
	case errors.Is(err, provider.ErrConsent):
		return problem.Conflict("consent_rejected", "the bank refused or ended the consent").Wrap(err)
	}
	return problem.BadGateway("bank provider unavailable").Wrap(err)
}

// Connection returns a live connection.
func (s *Service) Connection(ctx context.Context, id string) (Connection, error) {
	if !ids.Valid(id) {
		return Connection{}, ErrConnNotFound
	}
	c, found, err := mongox.Get[Connection](ctx, s.Store.Connections, bson.D{{Key: "_id", Value: id}, {Key: "deleted_at", Value: nil}})
	switch {
	case err != nil:
		return c, unavailable(err)
	case !found:
		return c, ErrConnNotFound
	}
	return c, nil
}

// Account returns an account.
func (s *Service) Account(ctx context.Context, id string) (Account, error) {
	if !ids.Valid(id) {
		return Account{}, ErrAccountNotFound
	}
	a, found, err := mongox.Get[Account](ctx, s.Store.Accounts, mongox.ByID(id))
	switch {
	case err != nil:
		return a, unavailable(err)
	case !found:
		return a, ErrAccountNotFound
	}
	return a, nil
}

// session opens the sealed credential of c.
func (s *Service) session(ctx context.Context, c Connection) (provider.Session, error) {
	secret, err := s.Keys.OpenField(ctx, c.ID, secretField, c.Secret)
	if err != nil {
		return provider.Session{}, err
	}
	return provider.Session{Secret: secret, ExpiresAt: c.ExpiresAt}, nil
}

// event is the event typ of c, none when typ is empty.
func (c Connection) event(typ string) []docstore.Event {
	if typ == "" {
		return nil
	}
	return []docstore.Event{{Type: typ, Subject: c.ID, Site: c.SiteID, Data: ConnectionData{
		ConnectionID: c.ID, SiteID: c.SiteID, Provider: c.Provider, Status: c.Status, ExpiresAt: c.ExpiresAt}}}
}

// save runs write with the event typ (if any) and audit record of c in one transaction.
func (s *Service) save(ctx context.Context, c Connection, typ, action string, write func(ctx context.Context) error) error {
	eff := docstore.Effects{Events: c.event(typ), Audit: []audit.Record{s.Store.Record(ctx, action, c.ARN().String())}}
	return unavailable(s.Store.TxEffects(ctx, func(ctx context.Context) (docstore.Effects, error) { return eff, write(ctx) }))
}

func (s *Service) replace(ctx context.Context, c Connection) error {
	_, err := s.Store.Connections.ReplaceOne(ctx, mongox.ByID(c.ID), c)
	return err
}

package bank

import (
	"context"
	"errors"
	"log/slog"
	"time"

	"go.mongodb.org/mongo-driver/v2/bson"

	"github.com/Atelier-Epita/intranet/pkg/audit"
	"github.com/Atelier-Epita/intranet/pkg/ids"
	"github.com/Atelier-Epita/intranet/pkg/outbox"
	"github.com/Atelier-Epita/intranet/pkg/problem"
	"github.com/Atelier-Epita/intranet/services/bank-sync/internal/provider"
	"github.com/Atelier-Epita/intranet/services/bank-sync/internal/store"
)

// Keyring seals provider credentials per connection (cryptox.Keyring).
type Keyring interface {
	SealString(ctx context.Context, subject, s string) (string, error)
	OpenString(ctx context.Context, subject, sealed string) (string, error)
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
	Providers provider.Registry
	Settings  Settings
	Log       *slog.Logger
	Now       func() time.Time
}

func (s *Service) now() time.Time {
	if s.Now != nil {
		return s.Now().UTC()
	}
	return time.Now().UTC()
}

var (
	errConnNotFound    = problem.NotFound("connection_not_found", "connection not found")
	errAccountNotFound = problem.NotFound("account_not_found", "account not found")
)

func unavailable(err error) error { return problem.Unavailable("bank store unavailable").Wrap(err) }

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
		return Connection{}, errConnNotFound
	}
	c, found, err := store.Get[Connection](ctx, s.Store.Connections, bson.D{{Key: "_id", Value: id}, {Key: "deleted_at", Value: nil}})
	switch {
	case err != nil:
		return c, unavailable(err)
	case !found:
		return c, errConnNotFound
	}
	return c, nil
}

// Account returns an account.
func (s *Service) Account(ctx context.Context, id string) (Account, error) {
	if !ids.Valid(id) {
		return Account{}, errAccountNotFound
	}
	a, found, err := store.Get[Account](ctx, s.Store.Accounts, store.ByID(id))
	switch {
	case err != nil:
		return a, unavailable(err)
	case !found:
		return a, errAccountNotFound
	}
	return a, nil
}

// session opens the sealed credential of c.
func (s *Service) session(ctx context.Context, c Connection) (provider.Session, error) {
	secret, err := s.Keys.OpenString(ctx, c.ID, c.Secret)
	if err != nil {
		return provider.Session{}, err
	}
	return provider.Session{Secret: secret, ExpiresAt: c.ExpiresAt}, nil
}

// connEvent builds the outbox message of a connection event.
func connEvent(ctx context.Context, typ string, c Connection) (outbox.Message, error) {
	return store.Message(ctx, typ, c.ID, c.SiteID, connectionData(c))
}

// saveConn replaces c and enqueues its event and audit record in one transaction.
func (s *Service) saveConn(ctx context.Context, c Connection, insert bool, typ, action string, extra ...func(context.Context) error) error {
	recs := []audit.Record{}
	if action != "" {
		recs = append(recs, store.Record(ctx, action, c.ARN().String()))
	}
	err := s.Store.Tx(ctx, recs, func(ctx context.Context) error {
		var err error
		if insert {
			_, err = s.Store.Connections.InsertOne(ctx, c)
		} else {
			_, err = s.Store.Connections.ReplaceOne(ctx, store.ByID(c.ID), c)
		}
		for _, fn := range extra {
			if err == nil {
				err = fn(ctx)
			}
		}
		if err != nil || typ == "" {
			return err
		}
		m, err := connEvent(ctx, typ, c)
		if err != nil {
			return err
		}
		return s.Store.Enqueue(ctx, m)
	})
	if err != nil {
		return unavailable(err)
	}
	return nil
}

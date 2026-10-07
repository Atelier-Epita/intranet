package bank

import (
	"context"
	"errors"

	"go.mongodb.org/mongo-driver/v2/bson"

	"github.com/Atelier-Epita/intranet/pkg/audit"
	"github.com/Atelier-Epita/intranet/pkg/problem"
	"github.com/Atelier-Epita/intranet/services/bank-sync/internal/provider"
	"github.com/Atelier-Epita/intranet/services/bank-sync/internal/store"
)

// syncCode returns the stored sync error code of err.
func syncCode(err error) string {
	switch {
	case err == nil:
		return ""
	case errors.Is(err, provider.ErrConsent):
		return SyncErrConsent
	case errors.Is(err, provider.ErrCredentials):
		return SyncErrCredentials
	}
	return SyncErrUnavailable
}

// finish records the outcome of a sync on the connection; a consent error expires it and a
// credentials error flags it.
func (s *Service) finish(ctx context.Context, c Connection, serr error) error {
	now := s.now()
	set := bson.D{{Key: "last_sync_at", Value: now}, {Key: "last_sync_error", Value: syncCode(serr)}, {Key: "updated_at", Value: now}}
	typ := ""
	switch syncCode(serr) {
	case SyncErrConsent:
		c.Status, typ = StatusExpired, EventConsentExpired
		set = append(set, bson.E{Key: "status", Value: StatusExpired})
	case SyncErrCredentials:
		c.Status = StatusError
		set = append(set, bson.E{Key: "status", Value: StatusError})
	}
	outcome := audit.Success
	if serr != nil {
		outcome = audit.Failure
	}
	rec := audit.New(ctx, store.Service, "bank.connection.sync", c.ARN().String(), outcome)
	return s.transition(ctx, c, set, typ, rec)
}

// transition updates a live, active connection and enqueues the event typ (if any) and rec.
func (s *Service) transition(ctx context.Context, c Connection, set bson.D, typ string, rec audit.Record) error {
	err := s.Store.Tx(ctx, []audit.Record{rec}, func(ctx context.Context) error {
		res, err := s.Store.Connections.UpdateOne(ctx,
			bson.D{{Key: "_id", Value: c.ID}, {Key: "deleted_at", Value: nil}, {Key: "status", Value: StatusActive}},
			bson.D{{Key: "$set", Value: set}})
		if err != nil || res.MatchedCount == 0 || typ == "" {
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

// active lists the live active connections.
func (s *Service) active(ctx context.Context) ([]Connection, error) {
	cs, err := store.Find[Connection](ctx, s.Store.Connections, bson.D{{Key: "deleted_at", Value: nil}, {Key: "status", Value: StatusActive}})
	if err != nil {
		return nil, unavailable(err)
	}
	return cs, nil
}

// CheckConsents publishes bank.connection.consent_expiring once per consent, ExpiringNotice before
// its end, and expires connections whose consent ended (bank.connection.consent_expired). It returns
// the number of published events.
func (s *Service) CheckConsents(ctx context.Context) (int, error) {
	cs, err := s.active(ctx)
	if err != nil {
		return 0, err
	}
	now, n := s.now(), 0
	for _, c := range cs {
		if c.ExpiresAt == nil {
			continue
		}
		switch {
		case !now.Before(*c.ExpiresAt):
			c.Status = StatusExpired
			set := bson.D{{Key: "status", Value: StatusExpired}, {Key: "updated_at", Value: now}}
			err = s.transition(ctx, c, set, EventConsentExpired, store.Record(ctx, "bank.connection.expire", c.ARN().String()))
		case c.ExpiringNotifiedAt == nil && now.Add(s.Settings.ExpiringNotice).After(*c.ExpiresAt):
			set := bson.D{{Key: "expiring_notified_at", Value: now}, {Key: "updated_at", Value: now}}
			err = s.transition(ctx, c, set, EventConsentExpiring, store.Record(ctx, "bank.connection.notify_expiring", c.ARN().String()))
		default:
			continue
		}
		if err != nil {
			return n, err
		}
		n++
	}
	return n, nil
}

// SyncDue synchronises every active connection and returns the number of imported transactions.
// Provider failures are recorded on their connection and do not stop the run.
func (s *Service) SyncDue(ctx context.Context) (int, error) {
	cs, err := s.active(ctx)
	if err != nil {
		return 0, err
	}
	total := 0
	for _, c := range cs {
		res, err := s.Sync(ctx, c)
		total += res.Imported
		if err != nil {
			if problem.From(err).Status == 503 {
				return total, err
			}
			s.Log.WarnContext(ctx, "bank sync failed", "connection", c.ID, "provider", c.Provider, "code", problem.From(err).Code)
		}
	}
	return total, nil
}

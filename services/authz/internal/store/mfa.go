package store

import (
	"context"
	"errors"
	"time"

	"go.mongodb.org/mongo-driver/v2/bson"
	"go.mongodb.org/mongo-driver/v2/mongo"
	"go.mongodb.org/mongo-driver/v2/mongo/options"

	"github.com/Atelier-Epita/intranet/pkg/ids"
	"github.com/Atelier-Epita/intranet/pkg/mongox"
	"github.com/Atelier-Epita/intranet/services/authz/internal/model"
)

// MFAFailureWindow is how long a failed second factor verification counts toward the lockout.
const MFAFailureWindow = 5 * time.Minute

func confirmed(userID string) bson.D {
	return bson.D{{Key: "user_id", Value: userID}, {Key: "pending", Value: false}}
}

// ListFactors returns a page of the confirmed factors of a user.
func (s *Store) ListFactors(ctx context.Context, userID, after string, limit int) ([]model.Factor, error) {
	return mongox.Page[model.Factor](ctx, s.Factors, confirmed(userID), after, limit)
}

// FindFactors returns every confirmed factor of a user.
func (s *Store) FindFactors(ctx context.Context, userID string) ([]model.Factor, error) {
	return mongox.Find[model.Factor](ctx, mongox.Primary(s.Factors), confirmed(userID))
}

// CountFactors counts the confirmed factors of a user.
func (s *Store) CountFactors(ctx context.Context, userID string) (int64, error) {
	return mongox.Primary(s.Factors).CountDocuments(ctx, confirmed(userID))
}

// Factor returns a factor (pending or not) of a user.
func (s *Store) Factor(ctx context.Context, userID, id string) (model.Factor, bool, error) {
	return mongox.Get[model.Factor](ctx, s.Factors, bson.D{{Key: "_id", Value: id}, {Key: "user_id", Value: userID}})
}

// InsertFactor stores a new factor.
func (s *Store) InsertFactor(ctx context.Context, f model.Factor) error {
	_, err := s.Factors.InsertOne(ctx, f)
	return err
}

// ConfirmFactor activates a pending TOTP factor and records the time step of its first code.
func (s *Store) ConfirmFactor(ctx context.Context, id string, step int64, now time.Time) error {
	_, err := s.Factors.UpdateOne(ctx, mongox.ByID(id), bson.D{
		{Key: "$set", Value: bson.D{{Key: "pending", Value: false}, {Key: "last_step", Value: step}, {Key: "last_used_at", Value: now}}},
		{Key: "$unset", Value: bson.D{{Key: "pending_until", Value: ""}}},
	})
	return err
}

// UseTOTP records a TOTP code of the given time step; it returns false when that step or a later
// one was already used (replay).
func (s *Store) UseTOTP(ctx context.Context, id string, step int64, now time.Time) (bool, error) {
	res, err := s.Factors.UpdateOne(ctx,
		bson.D{{Key: "_id", Value: id}, {Key: "last_step", Value: bson.D{{Key: "$lt", Value: step}}}},
		bson.D{{Key: "$set", Value: bson.D{{Key: "last_step", Value: step}, {Key: "last_used_at", Value: now}}}})
	if err != nil {
		return false, err
	}
	return res.ModifiedCount == 1, nil
}

// UseCredential stores the WebAuthn credential updated by an assertion (sign counter, flags).
func (s *Store) UseCredential(ctx context.Context, id, credential string, now time.Time) error {
	_, err := s.Factors.UpdateOne(ctx, mongox.ByID(id),
		bson.D{{Key: "$set", Value: bson.D{{Key: "credential", Value: credential}, {Key: "last_used_at", Value: now}}}})
	return err
}

// DeleteFactor removes a factor of a user.
func (s *Store) DeleteFactor(ctx context.Context, userID, id string) error {
	_, err := s.Factors.DeleteOne(ctx, bson.D{{Key: "_id", Value: id}, {Key: "user_id", Value: userID}})
	return err
}

// DeleteUserMFA removes every factor, ceremony and failure of a user.
func (s *Store) DeleteUserMFA(ctx context.Context, userID string) error {
	f := bson.D{{Key: "user_id", Value: userID}}
	for _, c := range []*mongo.Collection{s.Factors, s.Ceremonies, s.MFAFailures} {
		if _, err := c.DeleteMany(ctx, f); err != nil {
			return err
		}
	}
	return nil
}

// InsertCeremony stores the state of a WebAuthn ceremony.
func (s *Store) InsertCeremony(ctx context.Context, c model.Ceremony) error {
	_, err := s.Ceremonies.InsertOne(ctx, c)
	return err
}

// TakeCeremony returns and deletes a live ceremony of a user (single use).
func (s *Store) TakeCeremony(ctx context.Context, id, userID, purpose string, now time.Time) (model.Ceremony, bool, error) {
	var c model.Ceremony
	err := s.Ceremonies.FindOneAndDelete(ctx, bson.D{
		{Key: "_id", Value: id}, {Key: "user_id", Value: userID}, {Key: "purpose", Value: purpose},
		{Key: "expires_at", Value: bson.D{{Key: "$gt", Value: now}}},
	}).Decode(&c)
	if mongox.IsNotFound(err) {
		return c, false, nil
	}
	return c, err == nil, err
}

func mfaFailure(id, userID string, at time.Time) bson.D {
	return bson.D{{Key: "_id", Value: id}, {Key: "user_id", Value: userID}, {Key: "at", Value: at}}
}

// ReserveMFAAttempt counts a verification as failed before it is evaluated, so that parallel attempts
// cannot exceed limit failures within MFAFailureWindow; ok is false when the limit is reached.
func (s *Store) ReserveMFAAttempt(ctx context.Context, userID string, now time.Time, limit int64) (id string, ok bool, err error) {
	id = ids.New()
	if _, err := s.MFAFailures.InsertOne(ctx, mfaFailure(id, userID, now)); err != nil {
		return "", false, err
	}
	n, err := s.CountMFAFailures(ctx, userID, now)
	if err == nil && n <= limit {
		return id, true, nil
	}
	return "", false, errors.Join(err, s.ReleaseMFAAttempt(ctx, id))
}

// ReleaseMFAAttempt forgets an attempt that was not evaluated.
func (s *Store) ReleaseMFAAttempt(ctx context.Context, id string) error {
	_, err := s.MFAFailures.DeleteOne(ctx, mongox.ByID(id))
	return err
}

// FailMFAAttempt confirms the failure of an attempt, even if a parallel success cleared it.
func (s *Store) FailMFAAttempt(ctx context.Context, id, userID string, now time.Time) error {
	_, err := s.MFAFailures.ReplaceOne(ctx, mongox.ByID(id), mfaFailure(id, userID, now), options.Replace().SetUpsert(true))
	return err
}

// CountMFAFailures counts the failed and running verifications of a user within MFAFailureWindow.
func (s *Store) CountMFAFailures(ctx context.Context, userID string, now time.Time) (int64, error) {
	return mongox.Primary(s.MFAFailures).CountDocuments(ctx, bson.D{{Key: "user_id", Value: userID},
		{Key: "at", Value: bson.D{{Key: "$gt", Value: now.Add(-MFAFailureWindow)}}}})
}

// ClearMFAFailures forgets the failed verifications of a user.
func (s *Store) ClearMFAFailures(ctx context.Context, userID string) error {
	_, err := s.MFAFailures.DeleteMany(ctx, bson.D{{Key: "user_id", Value: userID}})
	return err
}

package store

import (
	"context"
	"fmt"
	"time"

	"go.mongodb.org/mongo-driver/v2/bson"
	"go.mongodb.org/mongo-driver/v2/mongo"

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
	return page[model.Factor](ctx, s.Factors, confirmed(userID), after, limit)
}

// FindFactors returns every confirmed factor of a user.
func (s *Store) FindFactors(ctx context.Context, userID string) ([]model.Factor, error) {
	return findAll[model.Factor](ctx, mongox.Primary(s.Factors), confirmed(userID))
}

// CountFactors counts the confirmed factors of a user.
func (s *Store) CountFactors(ctx context.Context, userID string) (int64, error) {
	n, err := mongox.Primary(s.Factors).CountDocuments(ctx, confirmed(userID))
	if err != nil {
		return 0, fmt.Errorf("store: count factors: %w", err)
	}
	return n, nil
}

// Factor returns a factor (pending or not) of a user.
func (s *Store) Factor(ctx context.Context, userID, id string) (model.Factor, bool, error) {
	return findOne[model.Factor](ctx, s.Factors, bson.D{{Key: "_id", Value: id}, {Key: "user_id", Value: userID}})
}

// InsertFactor stores a new factor.
func (s *Store) InsertFactor(ctx context.Context, f model.Factor) error {
	if _, err := s.Factors.InsertOne(ctx, f); err != nil {
		return fmt.Errorf("store: insert factor: %w", err)
	}
	return nil
}

// ConfirmFactor activates a pending TOTP factor and records the time step of its first code.
func (s *Store) ConfirmFactor(ctx context.Context, id string, step int64, now time.Time) error {
	_, err := s.Factors.UpdateOne(ctx, bson.D{{Key: "_id", Value: id}}, bson.D{
		{Key: "$set", Value: bson.D{{Key: "pending", Value: false}, {Key: "last_step", Value: step}, {Key: "last_used_at", Value: now}}},
		{Key: "$unset", Value: bson.D{{Key: "pending_until", Value: ""}}},
	})
	if err != nil {
		return fmt.Errorf("store: confirm factor: %w", err)
	}
	return nil
}

// UseTOTP records a TOTP code of the given time step; it returns false when that step or a later
// one was already used (replay).
func (s *Store) UseTOTP(ctx context.Context, id string, step int64, now time.Time) (bool, error) {
	res, err := s.Factors.UpdateOne(ctx,
		bson.D{{Key: "_id", Value: id}, {Key: "last_step", Value: bson.D{{Key: "$lt", Value: step}}}},
		bson.D{{Key: "$set", Value: bson.D{{Key: "last_step", Value: step}, {Key: "last_used_at", Value: now}}}})
	if err != nil {
		return false, fmt.Errorf("store: use totp: %w", err)
	}
	return res.ModifiedCount == 1, nil
}

// UseCredential stores the WebAuthn credential updated by an assertion (sign counter, flags).
func (s *Store) UseCredential(ctx context.Context, id, credential string, now time.Time) error {
	_, err := s.Factors.UpdateOne(ctx, bson.D{{Key: "_id", Value: id}},
		bson.D{{Key: "$set", Value: bson.D{{Key: "credential", Value: credential}, {Key: "last_used_at", Value: now}}}})
	if err != nil {
		return fmt.Errorf("store: use credential: %w", err)
	}
	return nil
}

// DeleteFactor removes a factor of a user; found is false when it does not exist.
func (s *Store) DeleteFactor(ctx context.Context, userID, id string) (bool, error) {
	res, err := s.Factors.DeleteOne(ctx, bson.D{{Key: "_id", Value: id}, {Key: "user_id", Value: userID}})
	if err != nil {
		return false, fmt.Errorf("store: delete factor: %w", err)
	}
	return res.DeletedCount == 1, nil
}

// DeleteUserMFA removes every factor, ceremony and failure of a user.
func (s *Store) DeleteUserMFA(ctx context.Context, userID string) error {
	f := bson.D{{Key: "user_id", Value: userID}}
	for _, c := range []*mongo.Collection{s.Factors, s.Ceremonies, s.MFAFailures} {
		if _, err := c.DeleteMany(ctx, f); err != nil {
			return fmt.Errorf("store: delete %s: %w", c.Name(), err)
		}
	}
	return nil
}

// InsertCeremony stores the state of a WebAuthn ceremony.
func (s *Store) InsertCeremony(ctx context.Context, c model.Ceremony) error {
	if _, err := s.Ceremonies.InsertOne(ctx, c); err != nil {
		return fmt.Errorf("store: insert ceremony: %w", err)
	}
	return nil
}

// TakeCeremony returns and deletes a live ceremony of a user (single use).
func (s *Store) TakeCeremony(ctx context.Context, id, userID, purpose string, now time.Time) (model.Ceremony, bool, error) {
	var c model.Ceremony
	err := s.Ceremonies.FindOneAndDelete(ctx, bson.D{
		{Key: "_id", Value: id}, {Key: "user_id", Value: userID}, {Key: "purpose", Value: purpose},
		{Key: "expires_at", Value: bson.D{{Key: "$gt", Value: now}}},
	}).Decode(&c)
	switch {
	case mongox.IsNotFound(err):
		return c, false, nil
	case err != nil:
		return c, false, fmt.Errorf("store: take ceremony: %w", err)
	}
	return c, true, nil
}

// AddMFAFailure records a failed verification of a user.
func (s *Store) AddMFAFailure(ctx context.Context, userID string, now time.Time) error {
	_, err := s.MFAFailures.InsertOne(ctx, bson.D{{Key: "_id", Value: ids.New()}, {Key: "user_id", Value: userID}, {Key: "at", Value: now}})
	if err != nil {
		return fmt.Errorf("store: add mfa failure: %w", err)
	}
	return nil
}

// CountMFAFailures counts the failed verifications of a user within MFAFailureWindow.
func (s *Store) CountMFAFailures(ctx context.Context, userID string, now time.Time) (int64, error) {
	n, err := mongox.Primary(s.MFAFailures).CountDocuments(ctx, bson.D{{Key: "user_id", Value: userID},
		{Key: "at", Value: bson.D{{Key: "$gt", Value: now.Add(-MFAFailureWindow)}}}})
	if err != nil {
		return 0, fmt.Errorf("store: count mfa failures: %w", err)
	}
	return n, nil
}

// ClearMFAFailures forgets the failed verifications of a user.
func (s *Store) ClearMFAFailures(ctx context.Context, userID string) error {
	if _, err := s.MFAFailures.DeleteMany(ctx, bson.D{{Key: "user_id", Value: userID}}); err != nil {
		return fmt.Errorf("store: clear mfa failures: %w", err)
	}
	return nil
}

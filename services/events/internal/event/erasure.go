package event

import (
	"context"
	"slices"

	"go.mongodb.org/mongo-driver/v2/bson"

	"github.com/Atelier-Epita/intranet/pkg/problem"
	"github.com/Atelier-Epita/intranet/services/events/internal/store"
)

// RemoveInvitee removes userID from the invited users of every live event and returns the
// number of events updated. It is idempotent; a concurrent edit fails the call (retried by the
// consumer).
func (s *Service) RemoveInvitee(ctx context.Context, userID string) (int, error) {
	due, err := store.Find[Event](ctx, s.Store.Calendar, bson.D{
		{Key: "invitees.user_ids", Value: userID}, {Key: "deleted_at", Value: nil},
	})
	if err != nil {
		return 0, problem.Unavailable("event store unavailable").Wrap(err)
	}
	n := 0
	for _, e := range due {
		// The details are not re-validated: an erasure must never be blocked by legacy data.
		e.Invitees.UserIDs = slices.DeleteFunc(slices.Clone(e.Invitees.UserIDs), func(id string) bool { return id == userID })
		if _, err := s.Update(ctx, e, []string{"invitees"}); err != nil {
			return n, err
		}
		n++
	}
	return n, nil
}

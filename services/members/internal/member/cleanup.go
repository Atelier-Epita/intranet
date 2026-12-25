package member

import (
	"context"
	"errors"

	"go.mongodb.org/mongo-driver/v2/bson"

	"github.com/Atelier-Epita/intranet/pkg/audit"
	"github.com/Atelier-Epita/intranet/pkg/mongox"
)

// ExpireProvisionings removes the provisionings left without a retry for ProvisioningTTL; it returns
// their number. The accounts already created are not touched: they may have existed before.
func (s *Service) ExpireProvisionings(ctx context.Context) (int, error) {
	limit := s.Now.Now().Add(-s.ProvisioningTTL)
	return s.dropProvisionings(ctx, bson.D{{Key: "updated_at", Value: bson.D{{Key: "$lt", Value: limit}}}}, "expire")
}

// eraseProvisionings removes what a creation may have left about m.
func (s *Service) eraseProvisionings(ctx context.Context, m Member) error {
	same := bson.A{bson.D{{Key: "member_id", Value: m.ID}}}
	if m.WorkspaceEmail != "" {
		same = append(same, bson.D{{Key: "workspace_email", Value: m.WorkspaceEmail}})
	}
	_, err := s.dropProvisionings(ctx, bson.D{{Key: "$or", Value: same}}, "erase")
	return err
}

// dropProvisionings shreds the key first: a failure leaves a record that the next run finds again.
func (s *Service) dropProvisionings(ctx context.Context, filter bson.D, action string) (int, error) {
	ps, err := mongox.Find[Provisioning](ctx, mongox.Primary(s.Store.Provisionings), filter)
	if err != nil {
		return 0, err
	}
	n := 0
	var errs []error
	for _, p := range ps {
		if err := s.Keys.Shred(ctx, provSubject(p.ID)); err != nil {
			errs = append(errs, err)
			continue
		}
		rec := s.Store.Record(ctx, "members.provisioning."+action, ProvisioningARN(p.ID).String())
		if err := s.Store.Tx(ctx, []audit.Record{rec}, func(ctx context.Context) error {
			_, err := s.Store.Provisionings.DeleteOne(ctx, mongox.ByID(p.ID))
			return err
		}); err != nil {
			errs = append(errs, err)
			continue
		}
		n++
	}
	return n, errors.Join(errs...)
}

// clearWorkspaceID is the Google account ID as creation events stored it before it was sealed.
const clearWorkspaceID = "data.workspace_user_id"

// ScrubEvents removes the clear Google account ID from the stored creation events. The state of the
// members who are not erased keeps it.
func (s *Service) ScrubEvents(ctx context.Context) (int, error) {
	res, err := s.Store.EventLog.UpdateMany(ctx,
		bson.D{{Key: "type", Value: EventCreated}, {Key: clearWorkspaceID, Value: bson.D{{Key: "$exists", Value: true}}}},
		bson.D{{Key: "$unset", Value: bson.D{{Key: clearWorkspaceID, Value: ""}}}})
	if err != nil {
		return 0, err
	}
	return int(res.ModifiedCount), nil
}

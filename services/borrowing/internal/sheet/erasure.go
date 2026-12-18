package sheet

import (
	"context"
	"errors"
	"strconv"

	"go.mongodb.org/mongo-driver/v2/bson"
	"go.mongodb.org/mongo-driver/v2/mongo/options"

	"github.com/Atelier-Epita/intranet/pkg/arn"
	"github.com/Atelier-Epita/intranet/pkg/mongox"
	"github.com/Atelier-Epita/intranet/pkg/problem"
	"github.com/Atelier-Epita/intranet/services/borrowing/internal/store"
)

const erasureBatch = 200

// EraseMember pseudonymises the sheets of an erased member: drafts and pending sheets are
// cancelled, the member subject key held by borrowing is destroyed (names become unreadable)
// and the name index is removed. While the member still holds items (legitimate interest),
// the erasure is deferred (done reports false) and retried by ErasePending.
func (s *Service) EraseMember(ctx context.Context, memberID string) (done bool, err error) {
	member := bson.D{{Key: "borrower.member_id", Value: memberID}}
	held, err := mongox.Primary(s.Store.Sheets).CountDocuments(ctx, append(member,
		bson.E{Key: "status", Value: bson.D{{Key: "$in", Value: bson.A{StatusOngoing, StatusPartial}}}}))
	if err != nil {
		return false, unavailable(err)
	}
	if held > 0 {
		_, err := s.Store.Erasures.UpdateOne(ctx, bson.D{{Key: "_id", Value: memberID}},
			bson.D{{Key: "$setOnInsert", Value: bson.D{{Key: "requested_at", Value: s.now()}}}}, options.UpdateOne().SetUpsert(true))
		if err != nil {
			return false, unavailable(err)
		}
		return false, nil
	}
	if err := s.cancelOpen(ctx, member); err != nil {
		return false, err
	}
	if err := s.Keys.Shred(ctx, memberID); err != nil {
		return false, problem.Unavailable("keyring unavailable").Wrap(err)
	}
	rec := store.Record(ctx, "borrowing.sheet.pseudonymise", arn.New("members", arn.Wildcard, "member", memberID).String())
	err = s.Store.Tx(ctx, nil, func(ctx context.Context) error {
		res, err := s.Store.Sheets.UpdateMany(ctx, member, bson.D{
			{Key: "$set", Value: bson.D{{Key: "search_terms", Value: bson.A{}}, {Key: "borrower.erased", Value: true}}},
			{Key: "$inc", Value: bson.D{{Key: "version", Value: 1}}},
		})
		if err != nil {
			return err
		}
		if _, err := s.Store.Erasures.DeleteOne(ctx, bson.D{{Key: "_id", Value: memberID}}); err != nil {
			return err
		}
		if res.ModifiedCount == 0 {
			return nil
		}
		return s.Store.Audit(ctx, rec.WithRef("count", strconv.FormatInt(res.ModifiedCount, 10)))
	})
	if err != nil {
		return false, unavailable(err)
	}
	return true, nil
}

// cancelOpen cancels the sheets matching filter that are not checked out yet.
func (s *Service) cancelOpen(ctx context.Context, filter bson.D) error {
	cur, err := mongox.Primary(s.Store.Sheets).Find(ctx, append(filter,
		bson.E{Key: "status", Value: bson.D{{Key: "$in", Value: bson.A{StatusDraft, StatusSigning, StatusPending}}}}))
	if err != nil {
		return unavailable(err)
	}
	var open []Sheet
	if err := cur.All(ctx, &open); err != nil {
		return unavailable(err)
	}
	for _, sh := range open {
		if _, err := s.cancel(ctx, sh); err != nil {
			return err
		}
	}
	return nil
}

// ErasePending retries the deferred member erasures; it returns the number completed.
func (s *Service) ErasePending(ctx context.Context) (int, error) {
	cur, err := s.Store.Erasures.Find(ctx, bson.D{}, options.Find().SetLimit(erasureBatch))
	if err != nil {
		return 0, unavailable(err)
	}
	var pending []struct {
		ID string `bson:"_id"`
	}
	if err := cur.All(ctx, &pending); err != nil {
		return 0, unavailable(err)
	}
	n, errs := 0, []error{}
	for _, p := range pending {
		done, err := s.EraseMember(ctx, p.ID)
		errs = append(errs, err)
		if done {
			n++
		}
	}
	return n, errors.Join(errs...)
}

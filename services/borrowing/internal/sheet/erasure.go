package sheet

import (
	"context"
	"errors"
	"strconv"

	"go.mongodb.org/mongo-driver/v2/bson"
	"go.mongodb.org/mongo-driver/v2/mongo/options"

	"github.com/Atelier-Epita/intranet/pkg/arn"
	"github.com/Atelier-Epita/intranet/pkg/docstore"
	"github.com/Atelier-Epita/intranet/pkg/mongox"
	"github.com/Atelier-Epita/intranet/pkg/svcclient"
	"github.com/Atelier-Epita/intranet/services/borrowing/internal/store"
)

// jobBatch bounds the sheets or members handled by one run of a job.
const jobBatch = 200

// EraseMember pseudonymises the sheets of an erased member: drafts and pending sheets are
// cancelled, the member subject key held by borrowing is destroyed (names become unreadable)
// and the name index is removed. The signed copies of the loans are kept as evidence until PurgeSigned
// deletes them. While the member still holds items (legitimate interest), the erasure is deferred (done reports false) and retried by ErasePending.
func (s *Service) EraseMember(ctx context.Context, memberID string) (done bool, err error) {
	member := bson.E{Key: "borrower.member_id", Value: memberID}
	held, err := mongox.Primary(s.Store.Sheets).CountDocuments(ctx, bson.D{member, activeStatus})
	if err != nil {
		return false, unavailable(err)
	}
	if held > 0 {
		_, err := s.Store.Erasures.UpdateOne(ctx, mongox.ByID(memberID),
			bson.D{{Key: "$setOnInsert", Value: bson.D{{Key: "requested_at", Value: s.Now.Now()}}}}, options.UpdateOne().SetUpsert(true))
		if err != nil {
			return false, unavailable(err)
		}
		return false, nil
	}
	open, err := s.find(ctx, bson.D{member, openStatus})
	if err != nil {
		return false, err
	}
	for _, sh := range open {
		if _, err := s.cancel(ctx, sh); err != nil {
			return false, err
		}
	}
	if err := s.Keys.Shred(ctx, memberID); err != nil {
		return false, keyringDown(err)
	}
	err = s.Store.TxEffects(ctx, func(ctx context.Context) (eff docstore.Effects, err error) {
		res, err := s.Store.Sheets.UpdateMany(ctx, bson.D{member}, store.EraseBorrower)
		if err != nil {
			return eff, err
		}
		if res.ModifiedCount > 0 {
			rec := s.Store.Record(ctx, "borrowing.sheet.pseudonymise", arn.New("members", arn.Wildcard, "member", memberID).String())
			eff.Audit = append(eff.Audit, rec.WithRef("count", strconv.FormatInt(res.ModifiedCount, 10)))
		}
		_, err = s.Store.Erasures.DeleteOne(ctx, mongox.ByID(memberID))
		return eff, err
	})
	if err != nil {
		return false, unavailable(err)
	}
	return true, nil
}

// ErasePending retries the deferred member erasures; it returns the number completed.
func (s *Service) ErasePending(ctx context.Context) (int, error) {
	type erasure struct {
		MemberID string `bson:"_id"`
	}
	pending, err := mongox.Find[erasure](ctx, s.Store.Erasures, bson.D{}, options.Find().SetLimit(jobBatch))
	if err != nil {
		return 0, unavailable(err)
	}
	return store.Batch(pending, func(e erasure) (bool, error) { return s.EraseMember(ctx, e.MemberID) })
}

// PurgeSigned deletes the signed PDF and certificate, which name the borrower, SignedYears after the end of
// the loan: until then the association keeps them as evidence, even once the borrower is erased. Those of a
// sheet cancelled before any loan prove nothing and go with the borrower. It returns the number of sheets handled.
func (s *Service) PurgeSigned(ctx context.Context) (int, error) {
	if s.SignedYears <= 0 {
		return 0, errors.New("sheet: SignedYears is not set")
	}
	ended := bson.D{{Key: "$lte", Value: s.Now.Now().AddDate(-s.SignedYears, 0, 0)}}
	shs, err := s.find(ctx, bson.D{{Key: "signature.file_id", Value: bson.D{{Key: "$gt", Value: ""}}}, {Key: "$or", Value: bson.A{
		bson.D{{Key: "returned_at", Value: ended}},
		bson.D{{Key: "cancelled_at", Value: ended}},
		bson.D{{Key: "borrower.erased", Value: true}, {Key: "status", Value: StatusCancelled}},
	}}},
		options.Find().SetLimit(jobBatch))
	if err != nil {
		return 0, err
	}
	return store.Batch(shs, func(sh Sheet) (bool, error) {
		if err := s.deleteSigned(ctx, sh.Signature.FileID, sh.Signature.CertificateFileID); err != nil {
			return false, err
		}
		err := s.Store.TxEffects(ctx, func(ctx context.Context) (eff docstore.Effects, err error) {
			_, err = s.Store.Sheets.UpdateOne(ctx, mongox.ByID(sh.ID), bson.D{
				{Key: "$unset", Value: bson.D{{Key: "signature.file_id", Value: ""}, {Key: "signature.certificate_file_id", Value: ""}}},
				{Key: "$inc", Value: bson.D{{Key: "version", Value: 1}}},
			})
			eff.Audit = append(eff.Audit, s.Store.Record(ctx, "borrowing.sheet.delete_signed_copy", sh.ARN().String()))
			return eff, err
		})
		if err != nil {
			return false, unavailable(err)
		}
		return true, nil
	})
}

// deleteSigned deletes signed copies; those already gone are fine.
func (s *Service) deleteSigned(ctx context.Context, fileIDs ...string) error {
	for _, id := range fileIDs {
		if id == "" {
			continue
		}
		if err := s.Signed.Delete(ctx, id); err != nil && !errors.Is(err, svcclient.ErrNotFound) {
			return err
		}
	}
	return nil
}

package envelope

import (
	"context"
	"errors"
	"fmt"
	"time"

	"go.mongodb.org/mongo-driver/v2/bson"
	"go.mongodb.org/mongo-driver/v2/mongo/options"

	"github.com/Atelier-Epita/intranet/pkg/mongox"
	"github.com/Atelier-Epita/intranet/services/signatures/internal/documenso"
)

// lockTTL bounds one synchronisation (provider reads, downloads and archive uploads).
const lockTTL = 3 * time.Minute

// staleBatch bounds the envelopes refreshed per run of the reconciliation job.
const staleBatch = 100

// File purposes in the files service.
const (
	PurposeSigned      = "signed_document"
	PurposeCertificate = "signature_certificate"
)

// SyncProvider refreshes the envelope of a provider document (webhook). Unknown documents are
// ignored: the webhook carries no trusted state, it only triggers a read of the provider.
func (s *Service) SyncProvider(ctx context.Context, providerID string) error {
	if providerID == "" {
		return nil
	}
	e, found, err := mongox.Get[Envelope](ctx, s.Store.Envelopes, bson.D{{Key: "provider_id", Value: providerID}})
	if err != nil {
		return unavailable(err)
	}
	if !found {
		return nil
	}
	return s.Sync(ctx, e.ID)
}

// SyncStale refreshes pending envelopes unchanged for at least age (missed webhooks) and
// retries the removal of archived documents from the provider; it returns how many were processed.
func (s *Service) SyncStale(ctx context.Context, age time.Duration) (int, error) {
	closed := bson.A{StatusRejected, StatusCancelled}
	if s.DeleteAfterArchive {
		closed = append(closed, StatusCompleted)
	}
	filter := bson.D{{Key: "$or", Value: bson.A{
		bson.D{{Key: "status", Value: StatusPending}, {Key: "updated_at", Value: bson.D{{Key: "$lte", Value: s.Clock.Now().Add(-age)}}}},
		bson.D{{Key: "status", Value: bson.D{{Key: "$in", Value: closed}}}, {Key: "provider_deleted", Value: bson.D{{Key: "$ne", Value: true}}}},
	}}}
	list, err := mongox.Find[Envelope](ctx, s.Store.Envelopes, filter,
		options.Find().SetSort(bson.D{{Key: "updated_at", Value: 1}}).SetLimit(staleBatch))
	if err != nil {
		return 0, unavailable(err)
	}
	var errs []error
	for _, e := range list {
		if err := s.Sync(ctx, e.ID); err != nil {
			errs = append(errs, fmt.Errorf("envelope %s: %w", e.ID, err))
		}
	}
	return len(list) - len(errs), errors.Join(errs...)
}

// Sync reads the provider state of an envelope and applies it: new signatures, completion (with
// archiving), rejection or cancellation.
func (s *Service) Sync(ctx context.Context, id string) error {
	e, ok, err := s.claim(ctx, id)
	if err != nil || !ok {
		return err
	}
	if !e.Open() {
		return s.purge(ctx, e)
	}
	done := false
	defer func() {
		if !done {
			s.release(ctx, e.ID)
		}
	}()
	pe, err := s.Provider.Get(ctx, e.ProviderID)
	if errors.Is(err, documenso.ErrNotFound) {
		e.ProviderDeleted = true
		_, err = s.transition(ctx, e, StatusCancelled, "cancel", EventCancelled)
		done = err == nil
		return err
	}
	if err != nil {
		return err
	}
	changed := applySigners(&e, pe.Recipients, s.Clock.Now())
	switch pe.Status {
	case documenso.StatusCompleted:
		err = s.complete(ctx, e, pe)
	case documenso.StatusRejected:
		_, err = s.transition(ctx, e, StatusRejected, "reject", EventRejected)
	case documenso.StatusCancelled:
		_, err = s.transition(ctx, e, StatusCancelled, "cancel", EventCancelled)
	default:
		if !changed {
			return nil
		}
		_, err = s.transition(ctx, e, StatusPending, "sign", EventSigned)
	}
	done = err == nil
	if err == nil && pe.Status == documenso.StatusCompleted {
		e.Status = StatusCompleted
		_ = s.purge(ctx, e)
	}
	return err
}

// applySigners copies the signing state of recipients; it reports whether something changed.
func applySigners(e *Envelope, rs []documenso.Recipient, now time.Time) bool {
	changed := false
	for _, r := range rs {
		if r.SigningOrder == nil || *r.SigningOrder < 1 || *r.SigningOrder > len(e.Signers) {
			continue
		}
		sg := &e.Signers[*r.SigningOrder-1]
		if r.SigningStatus == documenso.SigningSigned && sg.SignedAt == nil {
			at := now
			if r.SignedAt != nil {
				at = r.SignedAt.UTC()
			}
			sg.SignedAt, changed = &at, true
		}
		if r.SigningStatus == documenso.SigningRejected && !sg.Rejected {
			sg.Rejected, changed = true, true
		}
	}
	return changed
}

// complete archives the signed documents and the certificate, then records the completion.
func (s *Service) complete(ctx context.Context, e Envelope, pe documenso.Envelope) error {
	if len(pe.Items) == 0 {
		return errors.New("completed envelope without document")
	}
	signed, err := s.Provider.DownloadSigned(ctx, pe.Items[0].ID)
	if err != nil {
		return err
	}
	cert, err := s.Provider.DownloadCertificate(ctx, e.ProviderID)
	if err != nil {
		return err
	}
	if e.SignedFileID, err = s.Archive.Upload(ctx, e.Owner, e.Parents, "signed-"+e.ID+".pdf", PurposeSigned, signed); err != nil {
		return err
	}
	if e.CertificateFileID, err = s.Archive.Upload(ctx, e.Owner, e.Parents, "certificate-"+e.ID+".pdf", PurposeCertificate, cert); err != nil {
		return err
	}
	now := s.Clock.Now()
	e.CompletedAt = &now
	_, err = s.transition(ctx, e, StatusCompleted, "complete", EventCompleted)
	return err
}

// purge removes a closed envelope from the provider once archived (data minimisation).
func (s *Service) purge(ctx context.Context, e Envelope) error {
	if e.ProviderDeleted || (!s.DeleteAfterArchive && e.Status == StatusCompleted) {
		s.release(ctx, e.ID)
		return nil
	}
	err := s.Provider.Delete(ctx, e.ProviderID)
	set := bson.D{{Key: "lock_until", Value: nil}}
	if err == nil {
		set = append(set, bson.E{Key: "provider_deleted", Value: true})
	}
	if _, uerr := s.Store.Envelopes.UpdateOne(ctx, mongox.ByID(e.ID), bson.D{{Key: "$set", Value: set}}); uerr != nil {
		return unavailable(uerr)
	}
	return err
}

// claim takes the synchronisation lock of an envelope; ok is false when another worker holds it.
func (s *Service) claim(ctx context.Context, id string) (Envelope, bool, error) {
	now := s.Clock.Now()
	filter := bson.D{{Key: "_id", Value: id}, {Key: "$or", Value: bson.A{
		bson.D{{Key: "lock_until", Value: nil}},
		bson.D{{Key: "lock_until", Value: bson.D{{Key: "$lt", Value: now}}}},
	}}}
	var e Envelope
	err := mongox.Primary(s.Store.Envelopes).FindOneAndUpdate(ctx, filter,
		bson.D{{Key: "$set", Value: bson.D{{Key: "lock_until", Value: now.Add(lockTTL)}}}},
		options.FindOneAndUpdate().SetReturnDocument(options.After)).Decode(&e)
	switch {
	case mongox.IsNotFound(err):
		return e, false, nil
	case err != nil:
		return e, false, unavailable(err)
	}
	return e, true, nil
}

// release frees the lock after a failed or no-op synchronisation.
func (s *Service) release(ctx context.Context, id string) {
	ctx = context.WithoutCancel(ctx)
	_, err := s.Store.Envelopes.UpdateOne(ctx, mongox.ByID(id), bson.D{{Key: "$set", Value: bson.D{{Key: "lock_until", Value: nil}}}})
	if err != nil {
		s.Log.WarnContext(ctx, "envelope lock not released", "envelope", id, "err", err)
	}
}

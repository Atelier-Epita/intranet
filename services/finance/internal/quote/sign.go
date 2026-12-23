package quote

import (
	"cmp"
	"context"

	"go.mongodb.org/mongo-driver/v2/bson"

	"github.com/Atelier-Epita/intranet/pkg/problem"
	"github.com/Atelier-Epita/intranet/pkg/signing"
	"github.com/Atelier-Epita/intranet/services/finance/internal/access"
	"github.com/Atelier-Epita/intranet/services/finance/internal/doc"
	"github.com/Atelier-Epita/intranet/services/finance/internal/esign"
	"github.com/Atelier-Epita/intranet/services/finance/internal/store"
)

// EnvelopeKind is the kind of the quote envelopes.
const EnvelopeKind = "quote"

// RequestSignature sends a sent quote to its customer for signature.
func (s *Service) RequestSignature(ctx context.Context, q Quote, in esign.Input) (Quote, error) {
	if err := in.Validate(); err != nil {
		return q, err
	}
	switch {
	case q.Status != StatusSent:
		return q, problem.Conflict("quote_not_sent", "only sent quotes can be signed")
	case q.Signing != nil:
		return q, problem.Conflict("signature_requested", "a signature is already in progress")
	}
	d, err := s.document(ctx, q)
	if err != nil {
		return q, err
	}
	if err := s.Media.Load(ctx, &d); err != nil { // what is signed must be complete
		return q, err
	}
	d.Status = doc.Status{} // the signed copy would keep "sent" forever
	b, signer, err := s.Templates.RenderForSignature(ctx, q.TemplateID, d, cmp.Or(in.CustomerName, d.Buyer.Name))
	if err != nil {
		return q, err
	}
	req, err := s.Esign.Send(ctx, esign.Document{Owner: q.ARN(), Parents: q.Parents(), Kind: EnvelopeKind,
		Title: "Devis " + q.Number, PDF: b, Signers: []signing.Signer{signer}, Roles: []string{esign.RoleCustomer}}, s.Clock.Now())
	if err != nil {
		return q, err
	}
	q.Signing = req
	if err := s.save(ctx, &q, EventUpdated, "request_signature"); err != nil {
		_ = s.Esign.Client.Drop(ctx, req.EnvelopeID)
		return q, err
	}
	return q, nil
}

// RefreshSignature reads the signature request again (after the signer finished) and applies it.
func (s *Service) RefreshSignature(ctx context.Context, q Quote) (Quote, error) {
	if q.Signing == nil {
		return q, nil
	}
	env, err := s.Esign.Client.Refresh(ctx, q.Signing.EnvelopeID, q.ARN().String())
	if err != nil {
		return q, err
	}
	return s.apply(ctx, q, env)
}

// WithdrawSignature cancels the signature request; the quote stays sent.
func (s *Service) WithdrawSignature(ctx context.Context, q Quote) (Quote, error) {
	if q.Signing == nil {
		return q, esign.ErrNotRequested
	}
	q, err := s.closeRequest(ctx, q)
	if err != nil || q.Status != StatusSent {
		return q, err
	}
	return q, s.save(ctx, &q, EventUpdated, "withdraw_signature")
}

// closeRequest makes sure the customer can no longer sign q before it changes. A signature or
// refusal given in the meantime is applied instead: the caller sees it in the status. Otherwise
// the returned quote has no request any more, which the caller must save.
func (s *Service) closeRequest(ctx context.Context, q Quote) (Quote, error) {
	q, err := s.RefreshSignature(ctx, q)
	if err != nil || q.Signing == nil {
		return q, err
	}
	if _, err := s.Esign.Client.Cancel(ctx, q.Signing.EnvelopeID); err != nil {
		return q, err
	}
	q.Signing = nil
	return q, nil
}

// Apply records the outcome of an envelope. Envelopes of other owners and stale ones are ignored.
func (s *Service) Apply(ctx context.Context, env signing.Envelope) error {
	id := esign.OwnerID(env, access.TypeQuote)
	if id == "" {
		return nil
	}
	q, err := s.Load(ctx, id)
	if problem.From(err).Code == "quote_not_found" {
		return nil
	}
	if err == nil {
		_, err = s.apply(ctx, q, env)
	}
	return err
}

func (s *Service) apply(ctx context.Context, q Quote, env signing.Envelope) (Quote, error) {
	if q.Signing == nil || q.Signing.EnvelopeID != env.ID || q.Status != StatusSent {
		return q, nil
	}
	typ, action := EventStatusChanged, "sign"
	switch env.Status {
	case signing.StatusCompleted:
		sig, err := esign.SignatureOf(env, s.Clock.Now())
		if err != nil {
			return q, err
		}
		q.Status, q.Signature = StatusSigned, sig
	case signing.StatusRejected:
		q.Status, action = StatusRefused, "refuse_signature"
	case signing.StatusCancelled:
		typ, action = EventUpdated, "withdraw_signature"
	default:
		return q, nil
	}
	q.Signing = nil
	return q, s.save(ctx, &q, typ, action)
}

// MigrateAccepted renames the former "accepted" status to "signed"; it returns how many changed.
func (s *Service) MigrateAccepted(ctx context.Context) (int64, error) {
	res, err := s.Store.Quotes.UpdateMany(ctx, bson.D{{Key: "status", Value: "accepted"}}, bson.D{
		{Key: "$set", Value: bson.D{{Key: "status", Value: StatusSigned}}}, {Key: "$inc", Value: bson.D{{Key: "version", Value: 1}}}})
	if err != nil {
		return 0, store.Problem(err, "quote")
	}
	return res.ModifiedCount, nil
}

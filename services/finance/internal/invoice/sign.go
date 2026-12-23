package invoice

import (
	"cmp"
	"context"

	"go.mongodb.org/mongo-driver/v2/bson"

	"github.com/Atelier-Epita/intranet/pkg/docstore"
	"github.com/Atelier-Epita/intranet/pkg/problem"
	"github.com/Atelier-Epita/intranet/pkg/signing"
	"github.com/Atelier-Epita/intranet/services/finance/internal/access"
	"github.com/Atelier-Epita/intranet/services/finance/internal/esign"
	"github.com/Atelier-Epita/intranet/services/finance/internal/pdf"
	"github.com/Atelier-Epita/intranet/services/finance/internal/store"
)

// EnvelopeKind is the kind of the invoice envelopes.
const EnvelopeKind = "invoice"

// Signable reports whether the signature of inv can be requested.
func (inv Invoice) Signable() bool {
	return inv.Issued() && inv.Kind == KindInvoice && inv.Signing == nil && inv.Signature == nil
}

// RequestSignature sends a copy of an issued invoice to the Atelier and the customer, who both
// sign it. The legal document, its status and its payments do not depend on it.
func (s *Service) RequestSignature(ctx context.Context, inv Invoice, in esign.Input) (Invoice, error) {
	if err := in.Validate(); err != nil {
		return inv, err
	}
	switch {
	case !inv.Issued() || inv.Kind != KindInvoice:
		return inv, problem.Conflict("invoice_not_issued", "only issued invoices can be signed")
	case !inv.Signable():
		return inv, problem.Conflict("signature_requested", "the invoice is signed or its signature is in progress")
	}
	d, err := s.Document(ctx, inv)
	if err == nil {
		err = s.Media.Load(ctx, &d) // what is signed must be complete
	}
	if err != nil {
		return inv, err
	}
	b, signers, err := pdf.RenderForSignature(d,
		pdf.Zone{Label: "Pour l'Atelier", Name: cmp.Or(in.AtelierName, d.Seller.Name)},
		pdf.Zone{Label: "Le client", Name: cmp.Or(in.CustomerName, d.Buyer.Name)})
	if err != nil {
		return inv, problem.Internal(err)
	}
	req, err := s.Esign.Send(ctx, esign.Document{Owner: inv.ARN(), Parents: inv.Parents(), Kind: EnvelopeKind,
		Title: "Facture " + inv.Number, PDF: b, Signers: signers, Roles: []string{esign.RoleAtelier, esign.RoleCustomer}}, s.Clock.Now())
	if err != nil {
		return inv, err
	}
	inv.Signing = req
	inv, err = s.setSigning(ctx, inv, bson.D{{Key: "signing", Value: nil}, {Key: "signature", Value: nil}},
		bson.D{{Key: "$set", Value: bson.D{{Key: "signing", Value: req}}}}, EventSigningChanged, "request_signature")
	if err != nil {
		_ = s.Esign.Client.Drop(ctx, req.EnvelopeID)
	}
	return inv, err
}

// RefreshSignature reads the signature request again (after a signer finished) and applies it.
func (s *Service) RefreshSignature(ctx context.Context, inv Invoice) (Invoice, error) {
	if inv.Signing == nil {
		return inv, nil
	}
	env, err := s.Esign.Client.Refresh(ctx, inv.Signing.EnvelopeID, inv.ARN().String())
	if err != nil {
		return inv, err
	}
	return s.applyEnvelope(ctx, inv, env)
}

// WithdrawSignature cancels the signature request, unless everyone signed in the meantime.
func (s *Service) WithdrawSignature(ctx context.Context, inv Invoice) (Invoice, error) {
	if inv.Signing == nil {
		return inv, esign.ErrNotRequested
	}
	inv, err := s.RefreshSignature(ctx, inv)
	if err != nil || inv.Signing == nil {
		return inv, err
	}
	env, err := s.Esign.Client.Cancel(ctx, inv.Signing.EnvelopeID)
	if err != nil {
		return inv, err
	}
	return s.applyEnvelope(ctx, inv, env)
}

// Apply records the outcome of an envelope. Envelopes of other owners and stale ones are ignored.
func (s *Service) Apply(ctx context.Context, env signing.Envelope) error {
	id := esign.OwnerID(env, access.TypeInvoice)
	if id == "" {
		return nil
	}
	inv, err := s.Load(ctx, id)
	if problem.From(err).Code == "invoice_not_found" {
		return nil
	}
	if err == nil {
		_, err = s.applyEnvelope(ctx, inv, env)
	}
	return err
}

func (s *Service) applyEnvelope(ctx context.Context, inv Invoice, env signing.Envelope) (Invoice, error) {
	if inv.Signing == nil || inv.Signing.EnvelopeID != env.ID {
		return inv, nil
	}
	update := bson.D{{Key: "$unset", Value: bson.D{{Key: "signing", Value: ""}}}}
	typ, action := EventSigningChanged, "withdraw_signature"
	switch env.Status {
	case signing.StatusCompleted:
		sig, err := esign.SignatureOf(env, s.Clock.Now())
		if err != nil {
			return inv, err
		}
		inv.Signature = sig
		update = append(update, bson.E{Key: "$set", Value: bson.D{{Key: "signature", Value: sig}}})
		typ, action = EventSigned, "sign"
	case signing.StatusRejected:
		action = "refuse_signature"
	case signing.StatusCancelled:
	default:
		return inv, nil
	}
	inv.Signing = nil
	return s.setSigning(ctx, inv, bson.D{{Key: "signing.envelope_id", Value: env.ID}}, update, typ, action)
}

// setSigning updates only the signature of an issued invoice, when it still matches cond: payments
// recorded at the same time are kept.
func (s *Service) setSigning(ctx context.Context, inv Invoice, cond, update bson.D, typ, action string) (Invoice, error) {
	filter := append(bson.D{{Key: "_id", Value: inv.ID}}, cond...)
	update = append(update, bson.E{Key: "$inc", Value: bson.D{{Key: "version", Value: 1}}})
	inv.Version++
	err := s.Store.TxEffects(ctx, func(ctx context.Context) (docstore.Effects, error) {
		res, err := s.Store.Invoices.UpdateOne(ctx, filter, update)
		if err == nil && res.MatchedCount == 0 {
			err = store.ErrConflict
		}
		return s.Effects(ctx, inv, typ, action), err
	})
	return inv, store.Problem(err, "invoice")
}

package invoice

import (
	"context"
	"time"

	"go.mongodb.org/mongo-driver/v2/bson"

	"github.com/Atelier-Epita/intranet/pkg/docstore"
	"github.com/Atelier-Epita/intranet/pkg/mongox"
	"github.com/Atelier-Epita/intranet/pkg/problem"
	"github.com/Atelier-Epita/intranet/services/finance/internal/cdar"
	"github.com/Atelier-Epita/intranet/services/finance/internal/esign"
	"github.com/Atelier-Epita/intranet/services/finance/internal/store"
)

// Transmission states.
const (
	// TransmissionOff: no approved platform is configured; the invoice can be sent later.
	TransmissionOff = "not_configured"
	// TransmissionManual: the platform does not take the invoice (public sector: deposit it on Chorus Pro).
	TransmissionManual = "manual"
	// TransmissionPending: waiting to be sent.
	TransmissionPending = "pending"
	// TransmissionSent: received by the platform, not checked yet.
	TransmissionSent = "sent"
	// TransmissionAccepted: checked and accepted by the platform.
	TransmissionAccepted = "accepted"
	// TransmissionRejected: refused by the platform, see the reasons.
	TransmissionRejected = "rejected"
)

// Reason explains a rejection.
type Reason struct {
	Code    string `bson:"code" json:"code"`
	Message string `bson:"message,omitempty" json:"message,omitempty"`
}

// Transmission is the follow-up of an invoice on the approved platform.
type Transmission struct {
	State   string     `bson:"state" json:"state"`
	FlowID  string     `bson:"flow_id,omitempty" json:"flow_id,omitempty"`
	SentAt  *time.Time `bson:"sent_at,omitempty" json:"sent_at,omitempty"`
	Reasons []Reason   `bson:"reasons,omitempty" json:"reasons,omitempty"`
	// Events are the lifecycle statuses exchanged with the buyer and the administration, oldest first.
	Events []cdar.Event `bson:"events,omitempty" json:"events,omitempty"`
}

// Collection is a payment received: AmountCents on Date, after FromCents were already paid.
type Collection struct {
	Date        string `bson:"date"`
	AmountCents int64  `bson:"amount_cents"`
	FromCents   int64  `bson:"from_cents"`
}

// Platform sends the invoices to the approved platform. The Queue methods run in the transaction of ctx.
type Platform interface {
	// Enabled reports whether a platform is configured.
	Enabled() bool
	// Listed reports whether address receives invoices, from the e-invoicing directory.
	Listed(ctx context.Context, address string) (bool, error)
	QueueInvoice(ctx context.Context, inv Invoice) error
	QueueCollected(ctx context.Context, inv Invoice, c Collection) error
}

// transmits reports whether the invoices of a regime are sent to the platform.
func (s *Service) transmits(regime string) bool {
	return s.Platform != nil && s.Platform.Enabled() && processing[regime] != ""
}

func (s *Service) newTransmission(regime string) *Transmission {
	switch {
	case processing[regime] == "":
		return &Transmission{State: TransmissionManual}
	case s.transmits(regime):
		return &Transmission{State: TransmissionPending}
	}
	return &Transmission{State: TransmissionOff}
}

// ReportsPayments reports whether the payments of inv are declared: the VAT of services is due when
// they are paid, unless the seller pays it on debits. The refunds of credit notes are not declared.
func (inv Invoice) ReportsPayments() bool {
	return inv.Kind == KindInvoice && processing[inv.Regime] != "" && inv.Transmission != nil &&
		inv.OperationCategory != "goods" && !inv.VATOnDebits
}

// queued reports whether the platform was given the invoice: Transmit queues the earlier payments.
func (t *Transmission) queued() bool {
	return t != nil && t.State != TransmissionOff && t.State != TransmissionManual
}

// Transmittable reports whether inv can be sent (again) by hand.
func (inv Invoice) Transmittable() bool {
	return processing[inv.Regime] != "" && inv.Transmission != nil && inv.PDF != nil && inv.PDF.State == PDFReady &&
		(inv.Transmission.State == TransmissionOff || inv.Transmission.State == TransmissionRejected)
}

// Transmit queues an issued invoice that was not sent, or was rejected, with the payments received.
func (s *Service) Transmit(ctx context.Context, inv Invoice) (Invoice, error) {
	switch {
	case !inv.Transmittable():
		return inv, problem.Conflict("not_transmittable", "this invoice cannot be sent to the platform")
	case !s.transmits(inv.Regime):
		return inv, problem.Conflict("platform_not_configured", "no approved platform is configured")
	}
	first := inv.Transmission.State == TransmissionOff
	inv.Transmission = &Transmission{State: TransmissionPending, Events: inv.Transmission.Events}
	inv.Version++
	inv.UpdatedAt = s.Clock.Now()
	err := s.Store.Save(ctx, s.Store.Invoices, inv.ID, inv.Version, inv, s.Effects(ctx, inv, EventTransmission, "transmit"),
		func(ctx context.Context) error {
			if err := s.Platform.QueueInvoice(ctx, inv); err != nil || !first {
				return err // the payments of a rejected invoice are still queued
			}
			for _, c := range inv.Collected {
				if err := s.Platform.QueueCollected(ctx, inv, c); err != nil {
					return err
				}
			}
			return nil
		})
	return inv, store.Problem(err, "invoice")
}

// Track updates the transmission of an invoice from the platform: set replaces fields of the
// transmission, and event, unless known already, is added to its lifecycle.
func (s *Service) Track(ctx context.Context, inv Invoice, set bson.D, event *cdar.Event) error {
	filter, update := mongox.ByID(inv.ID), bson.D{{Key: "$inc", Value: bson.D{{Key: "version", Value: 1}}}}
	if len(set) > 0 {
		fields := bson.D{}
		for _, e := range set {
			fields = append(fields, bson.E{Key: "transmission." + e.Key, Value: e.Value})
		}
		update = append(update, bson.E{Key: "$set", Value: fields})
	}
	if event != nil {
		filter = append(filter, bson.E{Key: "transmission.events.id", Value: bson.D{{Key: "$ne", Value: event.ID}}})
		update = append(update, bson.E{Key: "$push", Value: bson.D{{Key: "transmission.events", Value: event}}})
	}
	inv.Version++
	err := s.Store.TxEffects(ctx, func(ctx context.Context) (docstore.Effects, error) {
		res, err := s.Store.Invoices.UpdateOne(ctx, filter, update)
		if err != nil || res.MatchedCount == 0 {
			return docstore.Effects{}, err
		}
		return s.Effects(ctx, inv, EventTransmission, "track_transmission"), nil
	})
	return store.Problem(err, "invoice")
}

// DropSignatures cancels, with drop, the signature requests left on invoices by older versions: only
// quotes are signed. The copies already signed are kept.
func (s *Service) DropSignatures(ctx context.Context, drop func(ctx context.Context, envelopeID string) error) (int, error) {
	pending, err := mongox.Find[struct {
		ID      string        `bson:"_id"`
		Signing esign.Request `bson:"signing"`
	}](ctx, s.Store.Invoices, bson.D{{Key: "signing.envelope_id", Value: bson.D{{Key: "$exists", Value: true}}}})
	if err != nil {
		return 0, err
	}
	for n, p := range pending {
		if err := drop(ctx, p.Signing.EnvelopeID); err != nil {
			s.Log.WarnContext(ctx, "signature request not cancelled", "invoice", p.ID, "err", err)
		}
		_, err := s.Store.Invoices.UpdateOne(ctx, mongox.ByID(p.ID), bson.D{{Key: "$unset", Value: bson.D{{Key: "signing", Value: ""}}},
			{Key: "$inc", Value: bson.D{{Key: "version", Value: 1}}}})
		if err != nil {
			return n, err
		}
	}
	return len(pending), nil
}

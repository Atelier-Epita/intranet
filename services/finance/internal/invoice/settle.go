package invoice

import (
	"context"
	"strings"

	"go.mongodb.org/mongo-driver/v2/bson"

	"github.com/Atelier-Epita/intranet/pkg/docstore"
	"github.com/Atelier-Epita/intranet/pkg/ids"
	"github.com/Atelier-Epita/intranet/pkg/mongox"
	"github.com/Atelier-Epita/intranet/pkg/principal"
	"github.com/Atelier-Epita/intranet/pkg/problem"
	"github.com/Atelier-Epita/intranet/services/finance/internal/money"
	"github.com/Atelier-Epita/intranet/services/finance/internal/store"
	"github.com/Atelier-Epita/intranet/services/finance/internal/valid"
)

// CreditInput describes a credit note to draft; without lines the whole invoice is credited.
type CreditInput struct {
	Lines  []money.Line `json:"lines"`
	Reason string       `json:"reason"`
}

// CreditNote drafts a credit note correcting the issued invoice orig.
func (s *Service) CreditNote(ctx context.Context, orig Invoice, in CreditInput) (Invoice, error) {
	if !orig.Issued() || orig.Kind != KindInvoice {
		return orig, problem.Conflict("not_creditable", "only issued invoices can be credited")
	}
	lines := in.Lines
	if len(lines) == 0 {
		lines = append([]money.Line{}, orig.Lines...)
	}
	reason := strings.TrimSpace(in.Reason)
	if !valid.Max(reason, 1000) {
		return orig, problem.Validation(map[string]string{"reason": "max"})
	}
	cn := Invoice{ID: ids.New(), Version: 1, Kind: KindCreditNote, Status: StatusDraft, CreditedInvoiceID: orig.ID,
		OrderID: orig.OrderID, CreditedNumber: orig.Number, CreditedIssueDate: orig.IssueDate, CreatedBy: principal.FromContext(ctx).ID, CreatedAt: s.Clock.Now()}
	err := cn.apply(Input{SiteID: orig.SiteID, ProjectID: orig.ProjectID, CustomerID: orig.CustomerID,
		Subject: "Avoir sur la facture " + orig.Number, Lines: lines, Notes: reason, OperationCategory: orig.OperationCategory,
		VATExemptionReason: orig.VATExemptionReason, Print: &orig.Print})
	if err == nil {
		err = s.Media.Resolve(ctx, cn.Lines, orig.Lines)
	}
	if err != nil {
		return cn, err
	}
	if cn.Totals.GrossCents > orig.Totals.GrossCents-orig.CreditedCents {
		return cn, problem.Conflict("credit_exceeds_invoice", "the credit note exceeds the amount left to credit")
	}
	return cn, s.save(ctx, &cn, "create", EventCreated)
}

// refundable refuses to refund on cn more than what was paid in excess on the credited invoice, all its
// credit notes together. The invoice is touched, so that two refunds of it conflict.
func (s *Service) refundable(ctx context.Context, cn Invoice, amountCents int64) error {
	orig, err := store.Live[Invoice](ctx, s.Store.Invoices, cn.CreditedInvoiceID, errNotFound)
	if err != nil {
		return err
	}
	notes, err := mongox.Find[Invoice](ctx, s.Store.Invoices, bson.D{{Key: "credited_invoice_id", Value: orig.ID}, {Key: "status", Value: bson.D{{Key: "$ne", Value: StatusDraft}}}})
	if err != nil {
		return err
	}
	left := orig.PaidCents + orig.CreditedCents - orig.Totals.GrossCents
	for _, n := range notes {
		left -= n.PaidCents
	}
	if amountCents > left {
		return problem.Conflict("refund_exceeds_payment", "the refund exceeds what was paid in excess on "+orig.Number)
	}
	_, err = s.Store.Invoices.UpdateOne(ctx, mongox.ByID(orig.ID), bson.D{{Key: "$set", Value: bson.D{{Key: "updated_at", Value: s.Clock.Now()}}}})
	return err
}

// ApplyPayment adds an amount settled on date to an issued invoice or credit note (refund) within the
// payment transaction and returns its events. The platform is told when the VAT is due on payments.
func (s *Service) ApplyPayment(ctx context.Context, id string, amountCents int64, date string) (Invoice, docstore.Effects, error) {
	inv, err := store.Live[Invoice](ctx, s.Store.Invoices, id, errNotFound)
	switch {
	case err != nil:
		return inv, docstore.Effects{}, err
	case !inv.Issued():
		return inv, docstore.Effects{}, problem.Conflict("invoice_not_issued", "only issued invoices can be paid")
	case amountCents <= 0 || amountCents > inv.DueCents():
		return inv, docstore.Effects{}, problem.Conflict("overpayment", "the amount exceeds what is left to pay on "+inv.Number)
	}
	if inv.Kind == KindCreditNote {
		if err := s.refundable(ctx, inv, amountCents); err != nil {
			return inv, docstore.Effects{}, err
		}
	}
	paid := Collection{Date: date, AmountCents: amountCents, FromCents: inv.PaidCents}
	inv.PaidCents += amountCents
	inv.settle()
	inv.Version++
	inv.UpdatedAt = s.Clock.Now()
	if inv.ReportsPayments() {
		inv.Collected = append(inv.Collected, paid)
	}
	if err := store.Put(ctx, s.Store.Invoices, inv.ID, inv.Version, inv); err != nil {
		return inv, docstore.Effects{}, err
	}
	if inv.ReportsPayments() && inv.Transmission.queued() {
		if err := s.Platform.QueueCollected(ctx, inv, paid); err != nil {
			return inv, docstore.Effects{}, err
		}
	}
	d := dataOf(inv)
	d.AmountCents = amountCents
	return inv, docstore.Effects{Events: []docstore.Event{{Type: EventPaymentApplied, Subject: inv.ID, Site: inv.SiteID, Data: d}}}, nil
}

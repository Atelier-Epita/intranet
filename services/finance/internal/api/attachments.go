package api

import (
	"context"

	"github.com/Atelier-Epita/intranet/pkg/arn"
	"github.com/Atelier-Epita/intranet/pkg/attachment"
	"github.com/Atelier-Epita/intranet/pkg/principal"
	"github.com/Atelier-Epita/intranet/services/finance/internal/access"
	"github.com/Atelier-Epita/intranet/services/finance/internal/purchase"
)

// authorizeAttachment answers the files service when the permission derived from the owner is denied on
// its site, or does not exist: expense claim receipts (requester while the claim is editable, approvers),
// purchase documents such as supplier invoices (requester and readers, approvers to write), quotes and
// invoices (holders of the permission on their project), received invoices.
func (h *Handler) authorizeAttachment(ctx context.Context, req attachment.Request) error {
	switch id := req.Owner.Leaf().ID; req.Owner.Leaf().Type {
	case access.TypeQuote:
		q, err := h.Quotes.Load(ctx, id)
		return attachment.Check(ctx, h.Authz, req, q, err)
	case access.TypeInvoice:
		inv, err := h.Invoices.Load(ctx, id)
		return attachment.Check(ctx, h.Authz, req, inv, err)
	case access.TypeExpense:
		return h.authorizeExpenseFiles(ctx, req.Owner, req.Write)
	case access.TypePurchase:
		return h.authorizePurchaseFiles(ctx, req.Owner, req.Write)
	case access.TypeReceived:
		// The files are stored before the invoice, by the service itself: nobody else adds any.
		if req.Write && principal.FromContext(ctx).Kind != principal.KindService {
			return attachment.ErrUnknownOwner
		}
		return h.authz(ctx).Check(ctx, access.ReceivedRead, req.Owner)
	}
	return attachment.ErrUnknownOwner
}

func (h *Handler) authorizeExpenseFiles(ctx context.Context, o arn.ARN, write bool) error {
	e, err := h.Expenses.Load(ctx, o.Leaf().ID)
	if err != nil || e.SiteID != o.Site {
		return attachment.ErrUnknownOwner
	}
	if (!write || e.Editable()) && h.ownsExpense(ctx, e) {
		return nil
	}
	return h.expenseApprover(ctx, e)
}

func (h *Handler) authorizePurchaseFiles(ctx context.Context, o arn.ARN, write bool) error {
	p, err := h.Purchases.Load(ctx, o.Leaf().ID)
	if err != nil || p.SiteID != o.Site {
		return attachment.ErrUnknownOwner
	}
	if !write {
		return hidden(h.canReadPurchase(ctx, p), h.purchases().notFound)
	}
	if p.Status != purchase.StatusPaid && p.Status != purchase.StatusCancelled && h.ownsPurchase(ctx, p) {
		return nil
	}
	return can[purchase.Purchase](h, access.PurchaseApprove)(ctx, p)
}

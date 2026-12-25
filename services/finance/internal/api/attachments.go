package api

import (
	"context"

	"github.com/gin-gonic/gin"

	"github.com/Atelier-Epita/intranet/pkg/arn"
	"github.com/Atelier-Epita/intranet/pkg/attachment"
	"github.com/Atelier-Epita/intranet/pkg/httpx"
	"github.com/Atelier-Epita/intranet/pkg/principal"
	"github.com/Atelier-Epita/intranet/pkg/problem"
	"github.com/Atelier-Epita/intranet/services/finance/internal/access"
	"github.com/Atelier-Epita/intranet/services/finance/internal/expense"
	"github.com/Atelier-Epita/intranet/services/finance/internal/purchase"
	"github.com/Atelier-Epita/intranet/services/finance/internal/quote"
)

var errFrozen = problem.Forbidden("the files of this document can no longer be changed")

// archivePurposes are the files kept as evidence of a document: its archived PDF, the supplier invoice and
// the outcome of a signature.
var archivePurposes = map[string]bool{
	"invoice": true, "supplier_invoice": true, "signed_document": true, "signature_certificate": true, "receipt": true,
}

// fileRequest asks for access to the files of a document. Purpose is empty when the caller did not name the file.
type fileRequest struct {
	attachment.Request
	Delete  bool
	Purpose string
}

// registerAttachments mounts the endpoint of package attachment, which has no delete action nor file.
func (h *Handler) registerAttachments(r gin.IRouter) {
	r.POST("/internal/v1/attachments/authorize", principal.RequireAuth(), func(c *gin.Context) {
		var in struct {
			Owner   string   `json:"owner" binding:"required,max=256"`
			Parents []string `json:"parents" binding:"max=8"`
			Action  string   `json:"action" binding:"required,oneof=read write delete"`
			File    struct {
				ID         string `json:"id"`
				Purpose    string `json:"purpose"`
				UploadedBy string `json:"uploaded_by"`
			} `json:"file"`
		}
		if !httpx.BindJSON(c, &in) {
			return
		}
		o, err := arn.Parse(in.Owner)
		if err != nil || o.Service != "finance" || len(o.Path) != 1 {
			httpx.Fail(c, attachment.ErrUnknownOwner)
			return
		}
		httpx.NoContent(c, h.authorizeAttachment(c.Request.Context(), fileRequest{
			Request: attachment.Request{Owner: o, Parents: in.Parents, Write: in.Action != "read"},
			Delete:  in.Action == "delete", Purpose: in.File.Purpose,
		}))
	})
}

// authorizeAttachment answers the files service: expense claim receipts (requester while the claim is
// editable, approvers), purchase documents such as supplier invoices (requester and readers, approvers to
// write), quotes and invoices (holders of the permission on their project), received invoices. The files of a final document
// are evidence, see frozen.
func (h *Handler) authorizeAttachment(ctx context.Context, req fileRequest) error {
	switch id := req.Owner.Leaf().ID; req.Owner.Leaf().Type {
	case access.TypeQuote:
		q, err := h.Quotes.Load(ctx, id)
		if err = attachment.Check(ctx, h.Authz, req.Request, q, err); err != nil {
			return err
		}
		return frozen(ctx, req, q.Status != quote.StatusDraft)
	case access.TypeInvoice:
		inv, err := h.Invoices.Load(ctx, id)
		if err = attachment.Check(ctx, h.Authz, req.Request, inv, err); err != nil {
			return err
		}
		return frozen(ctx, req, inv.Issued())
	case access.TypeExpense:
		return h.authorizeExpenseFiles(ctx, req)
	case access.TypePurchase:
		return h.authorizePurchaseFiles(ctx, req)
	case access.TypeReceived:
		// The files are stored before the invoice, by the service itself: nobody else adds any.
		if req.Write && principal.FromContext(ctx).Kind != principal.KindService {
			return attachment.ErrUnknownOwner
		}
		return h.authz(ctx).Check(ctx, access.ReceivedRead, req.Owner)
	}
	return attachment.ErrUnknownOwner
}

// frozen refuses to delete a file of a final document, or to add one that could pass for its evidence. An
// unnamed purpose counts as one. Services still write: they archive the documents and their signed copies.
func frozen(ctx context.Context, req fileRequest, final bool) error {
	if !req.Write || !final || principal.FromContext(ctx).Kind == principal.KindService {
		return nil
	}
	if !req.Delete && req.Purpose != "" && !archivePurposes[req.Purpose] {
		return nil
	}
	return errFrozen
}

func (h *Handler) authorizeExpenseFiles(ctx context.Context, req fileRequest) error {
	e, err := h.Expenses.Load(ctx, req.Owner.Leaf().ID)
	if err != nil || e.SiteID != req.Owner.Site {
		return attachment.ErrUnknownOwner
	}
	if (!req.Write || e.Editable()) && h.ownsExpense(ctx, e) {
		return nil
	}
	if err := h.expenseApprover(ctx, e); err != nil {
		return err
	}
	return frozen(ctx, req, e.Status == expense.StatusApproved || e.Status == expense.StatusReimbursed)
}

func (h *Handler) authorizePurchaseFiles(ctx context.Context, req fileRequest) error {
	p, err := h.Purchases.Load(ctx, req.Owner.Leaf().ID)
	if err != nil || p.SiteID != req.Owner.Site {
		return attachment.ErrUnknownOwner
	}
	if !req.Write {
		return hidden(h.canReadPurchase(ctx, p), h.purchases().notFound)
	}
	booked := p.Status == purchase.StatusInvoiced || p.Status == purchase.StatusPaid
	if p.Status == purchase.StatusPaid || p.Status == purchase.StatusCancelled || !h.ownsPurchase(ctx, p) {
		if err := can[purchase.Purchase](h, access.PurchaseApprove)(ctx, p); err != nil {
			return err
		}
	}
	return frozen(ctx, req, booked)
}

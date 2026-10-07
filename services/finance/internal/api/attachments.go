package api

import (
	"context"
	"net/http"

	"github.com/gin-gonic/gin"

	"github.com/Atelier-Epita/intranet/pkg/arn"
	"github.com/Atelier-Epita/intranet/pkg/httpx"
	"github.com/Atelier-Epita/intranet/pkg/problem"
	"github.com/Atelier-Epita/intranet/services/finance/internal/purchase"
)

// AttachmentRequest is the body of POST /internal/v1/attachments/authorize.
type AttachmentRequest struct {
	Owner   string   `json:"owner" binding:"required,max=256"`
	Parents []string `json:"parents" binding:"max=8"`
	Action  string   `json:"action" binding:"required,oneof=read write"`
}

var errNoAttachment = problem.NotFound("owner_not_found", "unknown attachment owner")

// authorizeAttachment answers the files service for finance owners without a derived
// permission: expense claim receipts (requester while the claim is editable, approvers) and
// purchase documents such as supplier invoices (requester and readers, approvers to write).
func (h *Handler) authorizeAttachment(c *gin.Context) {
	var in AttachmentRequest
	if !httpx.BindJSON(c, &in) {
		return
	}
	ctx := c.Request.Context()
	o, err := arn.Parse(in.Owner)
	if err != nil || o.Service != "finance" || len(o.Path) != 1 {
		httpx.Fail(c, errNoAttachment)
		return
	}
	write := in.Action == "write"
	switch o.Leaf().Type {
	case "expense":
		err = h.authorizeExpenseFiles(ctx, o, write)
	case "purchase":
		err = h.authorizePurchaseFiles(ctx, o, write)
	default:
		err = errNoAttachment
	}
	if err != nil {
		httpx.Fail(c, err)
		return
	}
	c.Status(http.StatusNoContent)
}

func (h *Handler) authorizeExpenseFiles(ctx context.Context, o arn.ARN, write bool) error {
	e, err := h.Expenses.Load(ctx, o.Leaf().ID)
	if err != nil || e.SiteID != o.Site {
		return errNoAttachment
	}
	if e.RequesterID == uid(ctx) && (!write || e.Editable()) {
		return nil
	}
	return h.expenseApprover(ctx, e)
}

func (h *Handler) authorizePurchaseFiles(ctx context.Context, o arn.ARN, write bool) error {
	p, err := h.Purchases.Load(ctx, o.Leaf().ID)
	if err != nil || p.SiteID != o.Site {
		return errNoAttachment
	}
	if !write {
		return h.canReadPurchase(ctx, p)
	}
	if p.RequestedBy == uid(ctx) && p.Status != purchase.StatusPaid && p.Status != purchase.StatusCancelled {
		return nil
	}
	return h.approver(ctx, p)
}

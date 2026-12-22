package api

import (
	"context"
	"net/http"

	"github.com/gin-gonic/gin"

	"github.com/Atelier-Epita/intranet/pkg/arn"
	"github.com/Atelier-Epita/intranet/pkg/httpx"
	"github.com/Atelier-Epita/intranet/pkg/ids"
	"github.com/Atelier-Epita/intranet/pkg/principal"
	"github.com/Atelier-Epita/intranet/pkg/problem"
	"github.com/Atelier-Epita/intranet/services/borrowing/internal/sheet"
)

// Attachment actions asked by the files service.
const (
	ActionRead  = "read"
	ActionWrite = "write"
)

// AttachmentRequest is the body of POST /internal/v1/attachments/authorize.
type AttachmentRequest struct {
	Owner   string   `json:"owner" binding:"required,max=256"`
	Parents []string `json:"parents" binding:"max=8"`
	Action  string   `json:"action" binding:"required,oneof=read write"`
}

var errNoAttachment = problem.NotFound("owner_not_found", "unknown attachment owner")

// registerInternal mounts the internal routes (never routed by the gateway).
func (h *Handler) registerInternal(r gin.IRouter) {
	r.Group("/internal/v1", principal.RequireAuth()).POST("/attachments/authorize", h.authorizeAttachment)
}

// authorizeAttachment answers the files service: 204 when the caller may read or write the files
// of a sheet, 403 or 404 otherwise.
func (h *Handler) authorizeAttachment(c *gin.Context) {
	var in AttachmentRequest
	if !httpx.BindJSON(c, &in) {
		return
	}
	ctx := c.Request.Context()
	sh, err := h.attachmentSheet(ctx, in.Owner)
	if err == nil {
		if in.Action == ActionWrite {
			err = h.authorizeFiles(ctx, sh)
		} else {
			err = h.authorizeSheet(ctx, sh, PermRead)
		}
	}
	if err != nil {
		httpx.Fail(c, err)
		return
	}
	c.Status(http.StatusNoContent)
}

// attachmentSheet loads the sheet named by an owner ARN.
func (h *Handler) attachmentSheet(ctx context.Context, owner string) (sheet.Sheet, error) {
	o, err := arn.Parse(owner)
	if err != nil || o.Service != "borrowing" || len(o.Path) != 1 || o.Leaf().Type != "sheet" || !ids.Valid(o.Leaf().ID) {
		return sheet.Sheet{}, errNoAttachment
	}
	sh, err := h.Sheets.Load(ctx, o.Leaf().ID)
	if err == nil && sh.SiteID != o.Site {
		err = errNoAttachment
	}
	return sh, err
}

// authorizeFiles lets the member borrower and the creator attach files while the sheet accepts
// them (see sheet.AcceptsFiles); otherwise borrowing.sheet.update is required.
func (h *Handler) authorizeFiles(ctx context.Context, sh sheet.Sheet) error {
	if sh.AcceptsFiles() && own(principal.FromContext(ctx).SessionUserID(), sh) {
		return nil
	}
	return h.Authz.Check(ctx, PermUpdate, sh.ARN(), sh.Parents()...)
}

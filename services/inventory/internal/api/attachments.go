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
	"github.com/Atelier-Epita/intranet/services/inventory/internal/issue"
	"github.com/Atelier-Epita/intranet/services/inventory/internal/item"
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
// (photos) of an issue, 403 or 404 otherwise.
func (h *Handler) authorizeAttachment(c *gin.Context) {
	var in AttachmentRequest
	if !httpx.BindJSON(c, &in) {
		return
	}
	ctx := c.Request.Context()
	is, err := h.attachmentIssue(ctx, in.Owner)
	if err == nil {
		if in.Action == ActionWrite {
			err = h.authorizeIssueFiles(ctx, is)
		} else {
			err = h.authorizeIssueRead(ctx, is)
		}
	}
	if err != nil {
		httpx.Fail(c, err)
		return
	}
	c.Status(http.StatusNoContent)
}

// attachmentIssue loads the issue named by an owner ARN.
func (h *Handler) attachmentIssue(ctx context.Context, owner string) (issue.Issue, error) {
	o, err := arn.Parse(owner)
	if err != nil || o.Service != "inventory" || len(o.Path) != 1 || o.Leaf().Type != "issue" || !ids.Valid(o.Leaf().ID) {
		return issue.Issue{}, errNoAttachment
	}
	is, err := h.Issues.Load(ctx, o.Leaf().ID)
	if err == nil && is.SiteID != o.Site {
		err = errNoAttachment
	}
	return is, err
}

// reporter reports whether the caller reported is.
func reporter(ctx context.Context, is issue.Issue) bool {
	return is.ReportedBy != "" && is.ReportedBy == principal.FromContext(ctx).ID
}

// authorizeIssueRead lets the reporter and readers of the issue's item read its photos.
func (h *Handler) authorizeIssueRead(ctx context.Context, is issue.Issue) error {
	if reporter(ctx, is) {
		return nil
	}
	return h.Authz.Check(ctx, PermRead, item.ARN(is.SiteID, is.ItemID), is.Parents()...)
}

// authorizeIssueFiles lets the reporter and issue handlers attach photos, and reporters
// (inventory.issue.report) while the issue is open.
func (h *Handler) authorizeIssueFiles(ctx context.Context, is issue.Issue) error {
	if reporter(ctx, is) {
		return nil
	}
	err := h.Authz.Check(ctx, PermIssueHandle, is.ARN(), is.Parents()...)
	if err != nil && is.Status == issue.StatusOpen && problem.From(err).Status == http.StatusForbidden &&
		h.Authz.Check(ctx, PermIssueReport, is.ARN(), is.Parents()...) == nil {
		return nil
	}
	return err
}

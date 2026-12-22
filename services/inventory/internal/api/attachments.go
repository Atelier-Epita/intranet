package api

import (
	"context"
	"net/http"

	"github.com/Atelier-Epita/intranet/pkg/attachment"
	"github.com/Atelier-Epita/intranet/pkg/ids"
	"github.com/Atelier-Epita/intranet/pkg/principal"
	"github.com/Atelier-Epita/intranet/pkg/problem"
	"github.com/Atelier-Epita/intranet/services/inventory/internal/issue"
	"github.com/Atelier-Epita/intranet/services/inventory/internal/item"
)

// authorizeAttachment answers the files service about the photos of items (holders of the permission on
// their project) and of issues.
func (h *Handler) authorizeAttachment(ctx context.Context, req attachment.Request) error {
	leaf := req.Owner.Leaf()
	switch {
	case !ids.Valid(leaf.ID):
		return attachment.ErrUnknownOwner
	case leaf.Type == "item":
		it, err := h.Items.Load(ctx, leaf.ID)
		return attachment.Check(ctx, h.Authz, req, it, err)
	case leaf.Type != "issue":
		return attachment.ErrUnknownOwner
	}
	is, err := h.Issues.Load(ctx, leaf.ID)
	switch {
	case err != nil:
		return err
	case is.SiteID != req.Owner.Site:
		return attachment.ErrUnknownOwner
	case req.Write:
		return h.authorizeIssueFiles(ctx, is)
	}
	return h.authorizeIssueRead(ctx, is)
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

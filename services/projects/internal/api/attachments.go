package api

import (
	"context"

	"github.com/Atelier-Epita/intranet/pkg/attachment"
	"github.com/Atelier-Epita/intranet/pkg/problem"
)

// authorizeAttachment answers the files service when projects.file.read/write was denied:
// members may read the files of their project, the owner may also write them.
func (h *Handler) authorizeAttachment(ctx context.Context, req attachment.Request) error {
	if req.Owner.Leaf().Type != "project" {
		return attachment.ErrUnknownOwner
	}
	p, err := h.Projects.Load(ctx, req.Owner.Leaf().ID)
	switch u := uid(ctx); {
	case err != nil:
		return err
	case p.SiteID != req.Owner.Site:
		return attachment.ErrUnknownOwner
	case p.IsOwner(u) || !req.Write && p.IsMember(u):
		return nil
	}
	return problem.Forbidden("permission denied")
}

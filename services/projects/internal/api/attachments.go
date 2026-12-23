package api

import (
	"context"

	"github.com/Atelier-Epita/intranet/pkg/attachment"
	"github.com/Atelier-Epita/intranet/pkg/problem"
	"github.com/Atelier-Epita/intranet/services/projects/internal/production"
)

// authorizeAttachment answers the files service when projects.file.read/write was denied:
// members may read the files of their project, the owner may also write them. The files of production
// items follow the permissions on the item.
func (h *Handler) authorizeAttachment(ctx context.Context, req attachment.Request) error {
	if req.Owner.Leaf().Type == production.ItemType {
		return h.authorizeItemFiles(ctx, req)
	}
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

func (h *Handler) authorizeItemFiles(ctx context.Context, req attachment.Request) error {
	it, err := h.Production.Item(ctx, req.Owner.Leaf().ID)
	if err != nil {
		return err
	}
	if it.ARN().String() != req.Owner.String() {
		return attachment.ErrUnknownOwner
	}
	perm := PermItemRead
	if req.Write {
		perm = PermItemUpdate
	}
	_, err = h.authorizeTarget(ctx, perm, it)
	return err
}

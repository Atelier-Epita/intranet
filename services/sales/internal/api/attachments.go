package api

import (
	"context"

	"github.com/Atelier-Epita/intranet/pkg/arn"
	"github.com/Atelier-Epita/intranet/pkg/attachment"
	"github.com/Atelier-Epita/intranet/pkg/problem"
	"github.com/Atelier-Epita/intranet/services/sales/internal/order"
	"github.com/Atelier-Epita/intranet/services/sales/internal/store"
)

// legacyItem is the owner type of the files attached to the production items while sales had them.
const legacyItem = "item"

// itemTarget returns the ARN and parents checked for a permission on the items of a project; id is
// one of them, or the order they are made for.
func itemTarget(site, project, id string) (arn.ARN, []arn.ARN) {
	parents := []arn.ARN{arn.Site(site)}
	if project != "" {
		parents = append(parents, arn.Project(site, project))
	}
	return arn.New("projects", site, "item", id), parents
}

// authorizeAttachment answers the files service about the files of orders and of the former items.
// The files of products only need the permissions of the catalogue.
func (h *Handler) authorizeAttachment(ctx context.Context, req attachment.Request) error {
	id := req.Owner.Leaf().ID
	switch req.Owner.Leaf().Type {
	case order.Type:
		o, err := h.Orders.Load(ctx, id)
		denied := attachment.Check(ctx, h.Authz, req, o, err)
		if req.Write || o.ProjectID == "" || problem.From(denied).Status != 403 {
			return denied
		}
		// The people producing the order need its files without seeing the sale.
		target, parents := itemTarget(o.SiteID, o.ProjectID, o.ID)
		return h.Authz.Check(ctx, PermItemRead, target, parents...)
	case legacyItem:
		it, err := h.Orders.Store.LegacyItem(ctx, id)
		if err != nil {
			return err
		}
		if arn.New(store.Service, it.SiteID, legacyItem, it.ID).String() != req.Owner.String() {
			return attachment.ErrUnknownOwner
		}
		perm := PermItemRead
		if req.Write {
			perm = PermItemUpdate
		}
		target, parents := itemTarget(it.SiteID, it.ProjectID, it.ID)
		return h.Authz.Check(ctx, perm, target, parents...)
	}
	return attachment.ErrUnknownOwner
}

package api

import (
	"context"

	"github.com/Atelier-Epita/intranet/pkg/arn"
	"github.com/Atelier-Epita/intranet/pkg/attachment"
	"github.com/Atelier-Epita/intranet/services/devices/internal/model"
)

// authorizeAttachment answers the files service for device files (design libraries): reading needs
// devices.device.read on the device, writing devices.file.manage on the device library (with the
// project parent given by the uploader, so project roles may hold it: authz only accepts a project whose real
// site is the one of the device).
func (h *Handler) authorizeAttachment(ctx context.Context, req attachment.Request) error {
	if req.Owner.Leaf().Type != "device" {
		return attachment.ErrUnknownOwner
	}
	d, err := h.Devices.Load(ctx, req.Owner.Leaf().ID)
	if err != nil || d.SiteID != req.Owner.Site {
		return attachment.ErrUnknownOwner
	}
	if !req.Write {
		return h.Authz.Check(ctx, PermRead, d.ARN(), arn.Site(d.SiteID))
	}
	parents := []arn.ARN{arn.Site(d.SiteID)}
	for _, raw := range req.Parents {
		if p, err := arn.Parse(raw); err == nil && p.Service == "projects" && len(p.Path) == 1 && p.Leaf().Type == "project" {
			parents = append(parents, p)
			break
		}
	}
	return h.Authz.Check(ctx, PermFileManage, model.FileARN(d.SiteID, d.ID), parents...)
}

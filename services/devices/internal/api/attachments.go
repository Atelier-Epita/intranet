package api

import (
	"net/http"

	"github.com/gin-gonic/gin"

	"github.com/Atelier-Epita/intranet/pkg/arn"
	"github.com/Atelier-Epita/intranet/pkg/httpx"
	"github.com/Atelier-Epita/intranet/pkg/problem"
	"github.com/Atelier-Epita/intranet/services/devices/internal/model"
)

// AttachmentRequest is the body of POST /internal/v1/attachments/authorize.
type AttachmentRequest struct {
	Owner   string   `json:"owner" binding:"required,max=256"`
	Parents []string `json:"parents" binding:"max=8"`
	Action  string   `json:"action" binding:"required,oneof=read write"`
}

var errNoAttachment = problem.NotFound("owner_not_found", "unknown attachment owner")

// authorizeAttachment answers the files service for device files (design libraries): reading needs
// devices.device.read on the device, writing devices.file.manage on the device library (with the
// project parent given by the uploader, so project roles may hold it).
func (h *Handler) authorizeAttachment(c *gin.Context) {
	var in AttachmentRequest
	if !httpx.BindJSON(c, &in) {
		return
	}
	o, err := arn.Parse(in.Owner)
	if err != nil || o.Service != "devices" || len(o.Path) != 1 || o.Leaf().Type != "device" {
		httpx.Fail(c, errNoAttachment)
		return
	}
	ctx := c.Request.Context()
	d, err := h.Devices.Load(ctx, o.Leaf().ID)
	if err != nil || d.SiteID != o.Site {
		httpx.Fail(c, errNoAttachment)
		return
	}
	if in.Action == "read" {
		if h.check(c, PermRead, d.ARN(), model.SiteARN(d.SiteID)) {
			c.Status(http.StatusNoContent)
		}
		return
	}
	parents := []arn.ARN{model.SiteARN(d.SiteID)}
	for _, raw := range in.Parents {
		if p, err := arn.Parse(raw); err == nil && p.Service == "projects" && len(p.Path) == 1 && p.Leaf().Type == "project" {
			parents = append(parents, p)
			break
		}
	}
	if h.check(c, PermFileManage, model.FileARN(d.SiteID, d.ID), parents...) {
		c.Status(http.StatusNoContent)
	}
}

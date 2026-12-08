package api

import (
	"net/http"

	"github.com/gin-gonic/gin"

	"github.com/Atelier-Epita/intranet/pkg/arn"
	"github.com/Atelier-Epita/intranet/pkg/httpx"
	"github.com/Atelier-Epita/intranet/pkg/problem"
)

// AttachmentRequest is the body of POST /internal/v1/attachments/authorize.
type AttachmentRequest struct {
	Owner   string   `json:"owner" binding:"required,max=256"`
	Parents []string `json:"parents" binding:"max=8"`
	Action  string   `json:"action" binding:"required,oneof=read write create"`
}

var errNoAttachment = problem.NotFound("owner_not_found", "unknown attachment owner")

// authorizeAttachment answers the files service when projects.file.read/write was denied:
// members may read the files of their project, the owner may also write them. Whoever may produce an
// order reads its files (machine files, production sheet, mockups) and adds some (the machine file of
// one garment), without changing or deleting the others.
func (h *Handler) authorizeAttachment(c *gin.Context) {
	var in AttachmentRequest
	if !httpx.BindJSON(c, &in) {
		return
	}
	ctx := c.Request.Context()
	o, err := arn.Parse(in.Owner)
	if err != nil || o.Service != "projects" || len(o.Path) != 1 || o.Leaf().Type != "project" {
		httpx.Fail(c, errNoAttachment)
		return
	}
	p, err := h.Projects.Load(ctx, o.Leaf().ID)
	switch {
	case err != nil:
		httpx.Fail(c, err)
		return
	case p.SiteID != o.Site:
		httpx.Fail(c, errNoAttachment)
		return
	}
	u := uid(ctx)
	if p.IsOwner(u) || (in.Action == "read" && p.IsMember(u)) {
		c.Status(http.StatusNoContent)
		return
	}
	if in.Action != "write" {
		articles, err := h.Orders.Articles(ctx, p)
		if err != nil {
			httpx.Fail(c, err)
			return
		}
		if len(articles) > 0 && h.canOrder(PermOrderProduce)(ctx, p) == nil {
			c.Status(http.StatusNoContent)
			return
		}
	}
	httpx.Fail(c, problem.Forbidden("permission denied"))
}

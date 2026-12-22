package api

import (
	"context"
	"net/http"

	"github.com/gin-gonic/gin"

	"github.com/Atelier-Epita/intranet/pkg/attachment"
	"github.com/Atelier-Epita/intranet/pkg/httpx"
	"github.com/Atelier-Epita/intranet/services/sales/internal/production"
)

func (h *Handler) registerItems(g *gin.RouterGroup) {
	g.GET("", h.listItems)
	g.GET("/by-code/:code", func(c *gin.Context) {
		it, err := h.Production.ByCode(c.Request.Context(), c.Param("code"))
		if it, ok := loaded(h, c, PermItemRead, it, err); ok {
			h.sendDetail(c, http.StatusOK, it, nil)
		}
	})
	g.GET("/:id", func(c *gin.Context) {
		if it, ok := h.loadItem(c, PermItemRead); ok {
			h.sendDetail(c, http.StatusOK, it, nil)
		}
	})
	g.PATCH("/:id", bind(func(c *gin.Context, in production.ItemPatch) {
		if it, ok := h.loadItem(c, PermItemUpdate); ok {
			it, err := h.Production.UpdateItem(c.Request.Context(), it, in)
			h.sendDetail(c, http.StatusOK, it, err)
		}
	}))
	g.POST("/:id/failure", bind(func(c *gin.Context, in production.FailureInput) {
		if it, ok := h.loadItem(c, PermItemReportFailure); ok {
			f, err := h.Production.ReportFailure(c.Request.Context(), it, in)
			httpx.Write(c, http.StatusCreated, f, err)
		}
	}))
	g.POST("/:id/ungroup", func(c *gin.Context) {
		if it, ok := h.loadItem(c, PermItemUpdate); ok {
			httpx.NoContent(c, h.Production.Ungroup(c.Request.Context(), it))
		}
	})
	g.POST("/:id/tasks", bind(func(c *gin.Context, in production.TaskInput) {
		if it, ok := h.loadItem(c, PermItemUpdateTask); ok {
			t, err := h.Production.AddTask(c.Request.Context(), it, in)
			httpx.Write(c, http.StatusCreated, t, err)
		}
	}))
	g.GET("/:id/history", func(c *gin.Context) {
		if it, ok := h.loadItem(c, PermItemRead); ok {
			evs, err := h.Production.History(c.Request.Context(), it)
			httpx.Write(c, http.StatusOK, listOf(evs), err)
		}
	})
	g.GET("/:id/label.svg", func(c *gin.Context) {
		it, ok := h.loadItem(c, PermItemRead)
		if !ok {
			return
		}
		svg, err := h.Production.Label(c.Request.Context(), it, c.Query("template"))
		if err != nil {
			httpx.Fail(c, err)
			return
		}
		c.Header("Cache-Control", "private, no-store")
		c.Data(http.StatusOK, "image/svg+xml", svg)
	})
}

// authorizeAttachment answers the files service about the files of production items (holders of the
// permission on their project). The files of products only need the permissions of the catalogue.
func (h *Handler) authorizeAttachment(ctx context.Context, req attachment.Request) error {
	if req.Owner.Leaf().Type != production.ItemType {
		return attachment.ErrUnknownOwner
	}
	it, err := h.Production.Item(ctx, req.Owner.Leaf().ID)
	return attachment.Check(ctx, h.Authz, req, it, err)
}

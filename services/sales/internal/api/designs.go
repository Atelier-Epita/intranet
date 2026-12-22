package api

import (
	"net/http"

	"github.com/gin-gonic/gin"

	"github.com/Atelier-Epita/intranet/pkg/httpx"
	"github.com/Atelier-Epita/intranet/services/sales/internal/production"
)

// loadDesign loads the design of the path and checks an item permission on its order's production.
func (h *Handler) loadDesign(c *gin.Context, perm string) (production.Design, bool) {
	d, err := h.Production.Design(c.Request.Context(), c.Param("id"))
	_, ok := loaded(h, c, perm, orderProduction{d.SiteID, d.OrderID, d.ProjectID}, err)
	return d, ok
}

// registerDesigns mounts the designs attached in bulk to the items of orders.
func (h *Handler) registerDesigns(g *gin.RouterGroup) {
	g.GET("/orders/:id/designs", func(c *gin.Context) {
		if o, ok := h.orderItems(c, PermItemRead); ok {
			ds, err := h.Production.Designs(c.Request.Context(), o.ID)
			httpx.Write(c, http.StatusOK, listOf(ds), err)
		}
	})
	g.POST("/orders/:id/designs", bind(func(c *gin.Context, in production.DesignInput) {
		if o, ok := h.orderItems(c, PermItemUpdate); ok {
			ds, err := h.Production.Attach(c.Request.Context(), o.ID, in)
			httpx.Write(c, http.StatusCreated, listOf(ds), err)
		}
	}))
	g.PATCH("/designs/:id", bind(func(c *gin.Context, in production.DesignPatch) {
		if d, ok := h.loadDesign(c, PermItemUpdate); ok {
			d, err := h.Production.Rescope(c.Request.Context(), d, in)
			httpx.Write(c, http.StatusOK, d, err)
		}
	}))
	g.DELETE("/designs/:id", func(c *gin.Context) {
		if d, ok := h.loadDesign(c, PermItemUpdate); ok {
			httpx.NoContent(c, h.Production.RemoveDesign(c.Request.Context(), d))
		}
	})
}

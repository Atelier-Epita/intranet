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
	if err == nil {
		err = h.Authz.Check(c.Request.Context(), perm, production.ItemARN(d.SiteID, d.OrderID), production.Parents(d.SiteID, d.ProjectID)...)
	}
	if err != nil {
		httpx.Fail(c, err)
		return d, false
	}
	return d, true
}

// registerFailures mounts the failure report and the bulk designs.
func (h *Handler) registerFailures(g *gin.RouterGroup) {
	g.POST("/items/:id/failure", func(c *gin.Context) {
		var in production.FailureInput
		if !httpx.BindJSON(c, &in) {
			return
		}
		if it, ok := h.loadItem(c, PermItemReportFailure); ok {
			f, err := h.Production.ReportFailure(c.Request.Context(), it, in)
			respond(c, http.StatusCreated, f, err)
		}
	})
	g.GET("/orders/:id/designs", func(c *gin.Context) {
		if o, ok := h.orderItems(c, PermItemRead); ok {
			ds, err := h.Production.Designs(c.Request.Context(), o.ID)
			respond(c, http.StatusOK, gin.H{"items": ds}, err)
		}
	})
	g.POST("/orders/:id/designs", func(c *gin.Context) {
		var in production.DesignInput
		if !httpx.BindJSON(c, &in) {
			return
		}
		if o, ok := h.orderItems(c, PermItemUpdate); ok {
			ds, err := h.Production.Attach(c.Request.Context(), o.ID, in)
			respond(c, http.StatusCreated, gin.H{"items": ds}, err)
		}
	})
	g.PATCH("/designs/:id", func(c *gin.Context) {
		var in production.DesignPatch
		if !httpx.BindJSON(c, &in) {
			return
		}
		if d, ok := h.loadDesign(c, PermItemUpdate); ok {
			d, err := h.Production.Rescope(c.Request.Context(), d, in)
			respond(c, http.StatusOK, d, err)
		}
	})
	g.DELETE("/designs/:id", func(c *gin.Context) {
		if d, ok := h.loadDesign(c, PermItemUpdate); ok {
			done(c, h.Production.RemoveDesign(c.Request.Context(), d))
		}
	})
}

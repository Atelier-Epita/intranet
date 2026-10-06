package api

import (
	"net/http"

	"github.com/gin-gonic/gin"

	"github.com/Atelier-Epita/intranet/pkg/arn"
	"github.com/Atelier-Epita/intranet/pkg/httpx"
	"github.com/Atelier-Epita/intranet/pkg/problem"
	"github.com/Atelier-Epita/intranet/services/inventory/internal/item"
	"github.com/Atelier-Epita/intranet/services/inventory/internal/location"
)

func (h *Handler) registerLocations(g *gin.RouterGroup) {
	g.GET("/locations", h.listLocations)
	g.POST("/locations", h.createLocation)
	g.GET("/locations/export.csv", h.exportLocations)
	g.POST("/locations/import", h.importLocations)
	g.GET("/locations/:id", h.getLocation)
	g.PATCH("/locations/:id", h.updateLocation)
	g.DELETE("/locations/:id", h.deleteLocation)
	g.POST("/locations/:id/move", h.moveLocation)
	g.GET("/sites/:site/location-types", h.listTypes)
	g.POST("/sites/:site/location-types", h.createType)
	g.PATCH("/location-types/:id", h.updateType)
	g.DELETE("/location-types/:id", h.deleteType)
}

type locationQuery struct {
	Site   string `form:"site" binding:"max=64"`
	Parent string `form:"parent" binding:"max=64"`
	Under  string `form:"under" binding:"max=64"`
	Query  string `form:"q" binding:"max=128"`
}

func (h *Handler) locationFilter(c *gin.Context) (location.Filter, bool) {
	var q locationQuery
	if !httpx.BindQuery(c, &q) {
		return location.Filter{}, false
	}
	f := location.Filter{Site: q.Site, Parent: q.Parent, Under: q.Under, Query: q.Query}
	var ok bool
	f.Scope, ok = h.scope(c, PermLocationRead)
	return f, ok
}

func (h *Handler) listLocations(c *gin.Context) {
	p, after, ok := params(c)
	if !ok {
		return
	}
	f, ok := h.locationFilter(c)
	if !ok {
		return
	}
	ls, err := h.Locations.List(c.Request.Context(), f, after, p.Limit+1)
	respond(c, ls, err, p.Limit, func(l location.Location) string { return l.ID })
}

// loadLocation loads :id and checks perm on it.
func (h *Handler) loadLocation(c *gin.Context, perm string) (location.Location, bool) {
	l, err := h.Locations.Get(c.Request.Context(), c.Param("id"))
	if err != nil {
		httpx.Fail(c, err)
		return l, false
	}
	return l, h.check(c, perm, location.ARN(l.SiteID, l.ID), siteParent(l.SiteID))
}

func (h *Handler) createLocation(c *gin.Context) {
	var in location.Input
	if !httpx.BindJSON(c, &in) {
		return
	}
	if !item.ValidSite(in.SiteID) {
		httpx.Fail(c, problem.Validation(map[string]string{"site_id": "site"}))
		return
	}
	if h.check(c, PermLocationCreate, location.ARN(in.SiteID, arn.Wildcard), siteParent(in.SiteID)) {
		reply[location.Location](c, http.StatusCreated)(h.Locations.Create(c.Request.Context(), in))
	}
}

func (h *Handler) getLocation(c *gin.Context) {
	if l, ok := h.loadLocation(c, PermLocationRead); ok {
		reply[location.View](c, http.StatusOK)(h.Locations.View(c.Request.Context(), l))
	}
}

func (h *Handler) updateLocation(c *gin.Context) {
	var p location.Patch
	if !httpx.BindJSON(c, &p) {
		return
	}
	if l, ok := h.loadLocation(c, PermLocationUpdate); ok {
		reply[location.Location](c, http.StatusOK)(h.Locations.Update(c.Request.Context(), l.ID, p))
	}
}

func (h *Handler) deleteLocation(c *gin.Context) {
	l, ok := h.loadLocation(c, PermLocationDelete)
	if !ok {
		return
	}
	if err := h.Locations.Delete(c.Request.Context(), l.ID); err != nil {
		httpx.Fail(c, err)
		return
	}
	c.Status(http.StatusNoContent)
}

type moveLocationBody struct {
	ParentID string `json:"parent_id" binding:"max=64"`
}

func (h *Handler) moveLocation(c *gin.Context) {
	var b moveLocationBody
	if !httpx.BindJSON(c, &b) {
		return
	}
	if l, ok := h.loadLocation(c, PermLocationUpdate); ok {
		reply[location.Location](c, http.StatusOK)(h.Locations.Move(c.Request.Context(), l.ID, b.ParentID))
	}
}

func (h *Handler) listTypes(c *gin.Context) {
	site, ok := validSiteParam(c)
	if !ok || !h.check(c, PermLocationRead, location.ARN(site, arn.Wildcard), siteParent(site)) {
		return
	}
	ts, err := h.Locations.Types(c.Request.Context(), site)
	if err != nil {
		httpx.Fail(c, err)
		return
	}
	c.JSON(http.StatusOK, gin.H{"items": ts})
}

func (h *Handler) createType(c *gin.Context) {
	var in location.TypeInput
	site, ok := validSiteParam(c)
	if !ok || !httpx.BindJSON(c, &in) || !h.check(c, PermLocationUpdate, location.ARN(site, arn.Wildcard), siteParent(site)) {
		return
	}
	reply[location.Type](c, http.StatusCreated)(h.Locations.CreateType(c.Request.Context(), site, in))
}

// typeSite loads the site of :id and checks location management on it.
func (h *Handler) typeSite(c *gin.Context) bool {
	site, err := h.Locations.TypeSite(c.Request.Context(), c.Param("id"))
	if err != nil {
		httpx.Fail(c, err)
		return false
	}
	return h.check(c, PermLocationUpdate, location.ARN(site, arn.Wildcard), siteParent(site))
}

func (h *Handler) updateType(c *gin.Context) {
	var in location.TypeInput
	if httpx.BindJSON(c, &in) && h.typeSite(c) {
		reply[location.Type](c, http.StatusOK)(h.Locations.UpdateType(c.Request.Context(), c.Param("id"), in))
	}
}

func (h *Handler) deleteType(c *gin.Context) {
	if !h.typeSite(c) {
		return
	}
	if err := h.Locations.DeleteType(c.Request.Context(), c.Param("id")); err != nil {
		httpx.Fail(c, err)
		return
	}
	c.Status(http.StatusNoContent)
}

package api

import (
	"net/http"

	"github.com/gin-gonic/gin"

	"github.com/Atelier-Epita/intranet/pkg/arn"
	"github.com/Atelier-Epita/intranet/pkg/httpx"
	"github.com/Atelier-Epita/intranet/services/members/internal/membership"
)

func (h *Handler) registerStatuses(g *gin.RouterGroup) {
	g.GET("/statuses", h.listStatuses)
	g.POST("/statuses", h.createStatus)
	g.PATCH("/statuses/:sid", h.updateStatus)
	g.DELETE("/statuses/:sid", h.deleteStatus)
}

func (h *Handler) registerMandates(g *gin.RouterGroup) {
	g.GET("/:id/mandates", h.listMandates)
	g.POST("/:id/mandates", h.createMandate)
	g.PUT("/:id/mandates/:mid", h.updateMandate)
	g.DELETE("/:id/mandates/:mid", h.deleteMandate)
}

func (h *Handler) listStatuses(c *gin.Context) {
	p, after, ok := params(c)
	if !ok {
		return
	}
	ss, err := h.Membership.ListStatuses(c.Request.Context(), after, p.Limit+1)
	respond(c, ss, err, p.Limit, func(s membership.Status) string { return s.ID })
}

func (h *Handler) createStatus(c *gin.Context) {
	var in membership.StatusInput
	if !httpx.BindJSON(c, &in) || !h.check(c, PermStatus, membership.StatusARN(arn.Wildcard)) {
		return
	}
	reply(c, http.StatusCreated)(h.Membership.CreateStatus(c.Request.Context(), in))
}

func (h *Handler) updateStatus(c *gin.Context) {
	var p membership.StatusPatch
	if !httpx.BindJSON(c, &p) || !h.check(c, PermStatus, membership.StatusARN(c.Param("sid"))) {
		return
	}
	reply(c, http.StatusOK)(h.Membership.UpdateStatus(c.Request.Context(), c.Param("sid"), p))
}

func (h *Handler) deleteStatus(c *gin.Context) {
	if !h.check(c, PermStatus, membership.StatusARN(c.Param("sid"))) {
		return
	}
	noContent(c, h.Membership.DeleteStatus(c.Request.Context(), c.Param("sid")))
}

func noContent(c *gin.Context, err error) {
	if err != nil {
		httpx.Fail(c, err)
		return
	}
	c.Status(http.StatusNoContent)
}

func (h *Handler) terms(c *gin.Context) {
	p, after, ok := params(c)
	if !ok {
		return
	}
	id, ok := h.requireSelfOrRead(c)
	if !ok {
		return
	}
	ts, err := h.Membership.ListTerms(c.Request.Context(), id, after, p.Limit+1)
	respond(c, ts, err, p.Limit, func(t membership.Term) string { return t.ID })
}

func (h *Handler) listMandates(c *gin.Context) {
	p, after, ok := params(c)
	if !ok {
		return
	}
	id, ok := h.requireSelfOrRead(c)
	if !ok {
		return
	}
	ms, err := h.Membership.ListMandates(c.Request.Context(), id, after, p.Limit+1)
	respond(c, ms, err, p.Limit, func(m membership.Mandate) string { return m.ID })
}

func (h *Handler) createMandate(c *gin.Context) {
	var in membership.MandateInput
	if !httpx.BindJSON(c, &in) {
		return
	}
	if m, ok := h.loadMember(c, PermUpdate, false); ok {
		reply(c, http.StatusCreated)(h.Membership.CreateMandate(c.Request.Context(), m.ID, in))
	}
}

func (h *Handler) updateMandate(c *gin.Context) {
	var in membership.MandateInput
	if !httpx.BindJSON(c, &in) {
		return
	}
	if m, ok := h.loadMember(c, PermUpdate, false); ok {
		reply(c, http.StatusOK)(h.Membership.UpdateMandate(c.Request.Context(), m.ID, c.Param("mid"), in))
	}
}

func (h *Handler) deleteMandate(c *gin.Context) {
	if m, ok := h.loadMember(c, PermUpdate, false); ok {
		noContent(c, h.Membership.DeleteMandate(c.Request.Context(), m.ID, c.Param("mid")))
	}
}

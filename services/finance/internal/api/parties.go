package api

import (
	"net/http"

	"github.com/gin-gonic/gin"

	"github.com/Atelier-Epita/intranet/pkg/arn"
	"github.com/Atelier-Epita/intranet/pkg/httpx"
	"github.com/Atelier-Epita/intranet/services/finance/internal/access"
	"github.com/Atelier-Epita/intranet/services/finance/internal/party"
)

type partyQuery struct {
	Query string `form:"q" binding:"max=200"`
	Kind  string `form:"kind" binding:"omitempty,oneof=entreprise particulier administration"`
	User  string `form:"user_id" binding:"max=64"`
}

// registerParties mounts the CRUD of customers or suppliers (global resources: permissions are
// checked on the organisation-wide pattern atl:finance:*:<role>/*).
func (h *Handler) registerParties(g *gin.RouterGroup, s *party.Service) {
	perm := func(action string) string { return "finance." + s.Role + "." + action }
	all := access.Collection(s.Role, arn.Wildcard)
	allow := func(c *gin.Context, action string) bool {
		if err := h.authz(c.Request.Context()).Check(c.Request.Context(), perm(action), all); err != nil {
			httpx.Fail(c, err)
			return false
		}
		return true
	}
	load := func(c *gin.Context, action string) (party.Party, bool) {
		if !allow(c, action) {
			return party.Party{}, false
		}
		p, err := s.Load(c.Request.Context(), c.Param("id"))
		if err != nil {
			httpx.Fail(c, err)
			return p, false
		}
		return p, true
	}
	g.GET("", func(c *gin.Context) {
		p, after, ok := params(c)
		var q partyQuery
		if !ok || !httpx.BindQuery(c, &q) || !allow(c, "read") {
			return
		}
		items, err := s.List(c.Request.Context(), party.Filter{Query: q.Query, Kind: q.Kind, UserID: q.User}, after, p.Limit+1)
		if err != nil {
			httpx.Fail(c, err)
			return
		}
		page(c, items, p.Limit, func(p party.Party) string { return p.ID })
	})
	g.POST("", func(c *gin.Context) {
		var in party.Input
		if !httpx.BindJSON(c, &in) || !allow(c, "create") {
			return
		}
		p, err := s.Create(c.Request.Context(), in)
		respond(c, http.StatusCreated, p, err)
	})
	g.GET("/:id", func(c *gin.Context) {
		if p, ok := load(c, "read"); ok {
			c.JSON(http.StatusOK, p)
		}
	})
	g.PUT("/:id", func(c *gin.Context) {
		var in party.Input
		if !httpx.BindJSON(c, &in) {
			return
		}
		if p, ok := load(c, "update"); ok {
			p, err := s.Update(c.Request.Context(), p, in)
			respond(c, http.StatusOK, p, err)
		}
	})
	g.DELETE("/:id", func(c *gin.Context) {
		if p, ok := load(c, "delete"); ok {
			if err := s.Delete(c.Request.Context(), p); err != nil {
				httpx.Fail(c, err)
				return
			}
			c.Status(http.StatusNoContent)
		}
	})
}

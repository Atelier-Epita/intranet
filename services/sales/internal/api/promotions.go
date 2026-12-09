package api

import (
	"net/http"

	"github.com/gin-gonic/gin"

	"github.com/Atelier-Epita/intranet/pkg/httpx"
	"github.com/Atelier-Epita/intranet/services/sales/internal/promotion"
)

type promotionQuery struct {
	Query   string `form:"q" binding:"max=200"`
	Active  string `form:"active" binding:"omitempty,oneof=true false"`
	Deleted bool   `form:"deleted"`
}

func (h *Handler) registerPromotions(g *gin.RouterGroup) {
	load := func(c *gin.Context, perm string, deleted bool) (promotion.Promotion, bool) {
		if !h.allow(c, perm, promotion.Type) {
			return promotion.Promotion{}, false
		}
		p, err := h.Promotions.Load(c.Request.Context(), c.Param("id"), deleted)
		if err != nil {
			httpx.Fail(c, err)
			return p, false
		}
		return p, true
	}
	g.GET("", func(c *gin.Context) {
		pg, after, ok := params(c)
		var q promotionQuery
		if !ok || !httpx.BindQuery(c, &q) || !h.allow(c, PermPromotionRead, promotion.Type) {
			return
		}
		if q.Deleted && !h.allow(c, PermPromotionDelete, promotion.Type) {
			return
		}
		f := promotion.Filter{Query: q.Query, Deleted: q.Deleted}
		if q.Active != "" {
			active := q.Active == "true"
			f.Active = &active
		}
		items, err := h.Promotions.List(c.Request.Context(), f, after, pg.Limit+1)
		if err != nil {
			httpx.Fail(c, err)
			return
		}
		page(c, items, pg.Limit, func(p promotion.Promotion) string { return p.ID })
	})
	g.POST("", func(c *gin.Context) {
		var in promotion.Input
		if !httpx.BindJSON(c, &in) || !h.allow(c, PermPromotionCreate, promotion.Type) {
			return
		}
		p, err := h.Promotions.Create(c.Request.Context(), in)
		respond(c, http.StatusCreated, p, err)
	})
	g.GET("/:id", func(c *gin.Context) {
		if p, ok := load(c, PermPromotionRead, false); ok {
			c.JSON(http.StatusOK, p)
		}
	})
	g.PUT("/:id", func(c *gin.Context) {
		var in promotion.Input
		if !httpx.BindJSON(c, &in) {
			return
		}
		if p, ok := load(c, PermPromotionUpdate, false); ok {
			p, err := h.Promotions.Update(c.Request.Context(), p, in)
			respond(c, http.StatusOK, p, err)
		}
	})
	g.DELETE("/:id", func(c *gin.Context) {
		if p, ok := load(c, PermPromotionDelete, false); ok {
			done(c, h.Promotions.Delete(c.Request.Context(), p))
		}
	})
	g.POST("/:id/restore", func(c *gin.Context) {
		if p, ok := load(c, PermPromotionDelete, true); ok {
			p, err := h.Promotions.Restore(c.Request.Context(), p)
			respond(c, http.StatusOK, p, err)
		}
	})
}

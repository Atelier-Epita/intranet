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
		return found(c, p, err)
	}
	g.GET("", func(c *gin.Context) {
		limit, after, order, ok := httpx.SortParams(c, promotion.Sorts)
		var q promotionQuery
		if !ok || !httpx.BindQuery(c, &q) || !h.allowList(c, PermPromotionRead, PermPromotionDelete, promotion.Type, q.Deleted) {
			return
		}
		ps, err := h.Promotions.List(c.Request.Context(), promotion.Filter{Order: order, Query: q.Query, Active: flag(q.Active), Deleted: q.Deleted},
			after, limit+1)
		httpx.WriteSorted(c, ps, err, limit, order, func(p promotion.Promotion) string { return p.ID })
	})
	g.POST("", bind(func(c *gin.Context, in promotion.Input) {
		if h.allow(c, PermPromotionCreate, promotion.Type) {
			p, err := h.Promotions.Create(c.Request.Context(), in)
			httpx.Write(c, http.StatusCreated, p, err)
		}
	}))
	g.GET("/:id", func(c *gin.Context) {
		if p, ok := load(c, PermPromotionRead, false); ok {
			c.JSON(http.StatusOK, p)
		}
	})
	g.PUT("/:id", bind(func(c *gin.Context, in promotion.Input) {
		if p, ok := load(c, PermPromotionUpdate, false); ok {
			p, err := h.Promotions.Update(c.Request.Context(), p, in)
			httpx.Write(c, http.StatusOK, p, err)
		}
	}))
	g.DELETE("/:id", func(c *gin.Context) {
		if p, ok := load(c, PermPromotionDelete, false); ok {
			httpx.NoContent(c, h.Promotions.Delete(c.Request.Context(), p))
		}
	})
	g.POST("/:id/restore", func(c *gin.Context) {
		if p, ok := load(c, PermPromotionDelete, true); ok {
			p, err := h.Promotions.Restore(c.Request.Context(), p)
			httpx.Write(c, http.StatusOK, p, err)
		}
	})
}

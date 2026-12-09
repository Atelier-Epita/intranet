package api

import (
	"net/http"

	"github.com/gin-gonic/gin"

	"github.com/Atelier-Epita/intranet/pkg/httpx"
	"github.com/Atelier-Epita/intranet/services/sales/internal/catalog"
)

type trashQuery struct {
	Deleted bool `form:"deleted"`
}

func (h *Handler) registerCategories(g *gin.RouterGroup) {
	load := func(c *gin.Context, perm string) (catalog.Category, bool) {
		if !h.allow(c, perm, catalog.TypeProduct) {
			return catalog.Category{}, false
		}
		cat, err := h.Catalog.LoadCategory(c.Request.Context(), c.Param("id"))
		if err != nil {
			httpx.Fail(c, err)
			return cat, false
		}
		return cat, true
	}
	g.GET("", func(c *gin.Context) {
		p, after, ok := params(c)
		var q trashQuery
		if !ok || !httpx.BindQuery(c, &q) || !h.allow(c, PermProductRead, catalog.TypeProduct) {
			return
		}
		if q.Deleted && !h.allow(c, PermProductDelete, catalog.TypeProduct) {
			return
		}
		items, err := h.Catalog.ListCategories(c.Request.Context(), q.Deleted, after, p.Limit+1)
		if err != nil {
			httpx.Fail(c, err)
			return
		}
		page(c, items, p.Limit, func(v catalog.Category) string { return v.ID })
	})
	g.POST("", func(c *gin.Context) {
		var in catalog.CategoryInput
		if !httpx.BindJSON(c, &in) || !h.allow(c, PermProductCreate, catalog.TypeProduct) {
			return
		}
		cat, err := h.Catalog.CreateCategory(c.Request.Context(), in)
		respond(c, http.StatusCreated, cat, err)
	})
	g.GET("/:id", func(c *gin.Context) {
		if cat, ok := load(c, PermProductRead); ok {
			c.JSON(http.StatusOK, cat)
		}
	})
	g.PUT("/:id", func(c *gin.Context) {
		var in catalog.CategoryInput
		if !httpx.BindJSON(c, &in) {
			return
		}
		if cat, ok := load(c, PermProductUpdate); ok {
			cat, err := h.Catalog.UpdateCategory(c.Request.Context(), cat, in)
			respond(c, http.StatusOK, cat, err)
		}
	})
	g.DELETE("/:id", func(c *gin.Context) {
		if cat, ok := load(c, PermProductDelete); ok {
			done(c, h.Catalog.DeleteCategory(c.Request.Context(), cat))
		}
	})
	g.POST("/:id/restore", func(c *gin.Context) {
		if !h.allow(c, PermProductDelete, catalog.TypeProduct) {
			return
		}
		ctx := c.Request.Context()
		cat, err := h.Catalog.LoadDeletedCategory(ctx, c.Param("id"))
		if err == nil {
			cat, err = h.Catalog.RestoreCategory(ctx, cat)
		}
		respond(c, http.StatusOK, cat, err)
	})
}

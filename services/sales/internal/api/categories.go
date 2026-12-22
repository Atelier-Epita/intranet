package api

import (
	"net/http"

	"github.com/gin-gonic/gin"

	"github.com/Atelier-Epita/intranet/pkg/httpx"
	"github.com/Atelier-Epita/intranet/services/sales/internal/catalog"
)

func (h *Handler) registerCategories(g *gin.RouterGroup) {
	load := func(c *gin.Context, perm string) (catalog.Category, bool) {
		if !h.allow(c, perm, catalog.TypeProduct) {
			return catalog.Category{}, false
		}
		cat, err := h.Catalog.LoadCategory(c.Request.Context(), c.Param("id"))
		return found(c, cat, err)
	}
	g.GET("", func(c *gin.Context) {
		limit, after, ok := httpx.PageParams(c)
		var q struct {
			Deleted bool `form:"deleted"`
		}
		if !ok || !httpx.BindQuery(c, &q) || !h.allowList(c, PermProductRead, PermProductDelete, catalog.TypeProduct, q.Deleted) {
			return
		}
		cats, err := h.Catalog.ListCategories(c.Request.Context(), q.Deleted, after, limit+1)
		httpx.WritePage(c, cats, err, limit, func(v catalog.Category) string { return v.ID })
	})
	g.POST("", bind(func(c *gin.Context, in catalog.CategoryInput) {
		if h.allow(c, PermProductCreate, catalog.TypeProduct) {
			cat, err := h.Catalog.CreateCategory(c.Request.Context(), in)
			httpx.Write(c, http.StatusCreated, cat, err)
		}
	}))
	g.GET("/:id", func(c *gin.Context) {
		if cat, ok := load(c, PermProductRead); ok {
			c.JSON(http.StatusOK, cat)
		}
	})
	g.PUT("/:id", bind(func(c *gin.Context, in catalog.CategoryInput) {
		if cat, ok := load(c, PermProductUpdate); ok {
			cat, err := h.Catalog.UpdateCategory(c.Request.Context(), cat, in)
			httpx.Write(c, http.StatusOK, cat, err)
		}
	}))
	g.DELETE("/:id", func(c *gin.Context) {
		if cat, ok := load(c, PermProductDelete); ok {
			httpx.NoContent(c, h.Catalog.DeleteCategory(c.Request.Context(), cat))
		}
	})
	g.POST("/:id/restore", func(c *gin.Context) {
		if !h.allow(c, PermProductDelete, catalog.TypeProduct) {
			return
		}
		cat, err := h.Catalog.LoadDeletedCategory(c.Request.Context(), c.Param("id"))
		if err == nil {
			cat, err = h.Catalog.RestoreCategory(c.Request.Context(), cat)
		}
		httpx.Write(c, http.StatusOK, cat, err)
	})
}

package api

import (
	"net/http"

	"github.com/gin-gonic/gin"

	"github.com/Atelier-Epita/intranet/pkg/httpx"
	"github.com/Atelier-Epita/intranet/services/sales/internal/catalog"
)

type productQuery struct {
	Query    string `form:"q" binding:"max=200"`
	Category string `form:"category_id" binding:"max=26"`
	Kind     string `form:"kind" binding:"omitempty,oneof=good service design"`
	Active   string `form:"active" binding:"omitempty,oneof=true false"`
	Deleted  bool   `form:"deleted"`
}

// loadProduct checks perm and loads the product of the path.
func (h *Handler) loadProduct(c *gin.Context, perm string) (catalog.Product, bool) {
	if !h.allow(c, perm, catalog.TypeProduct) {
		return catalog.Product{}, false
	}
	p, err := h.Catalog.LoadProduct(c.Request.Context(), c.Param("id"))
	return found(c, p, err)
}

func (h *Handler) registerProducts(g *gin.RouterGroup) {
	g.GET("", h.listProducts)
	g.POST("", bind(func(c *gin.Context, in catalog.ProductInput) {
		if h.allow(c, PermProductCreate, catalog.TypeProduct) {
			p, err := h.Catalog.CreateProduct(c.Request.Context(), in)
			httpx.Write(c, http.StatusCreated, p, err)
		}
	}))
	g.POST("/bulk", bind(func(c *gin.Context, in catalog.BulkInput) {
		perm := PermProductUpdate
		if in.Destructive() {
			perm = PermProductDelete
		}
		if h.allow(c, perm, catalog.TypeProduct) {
			c.JSON(http.StatusOK, gin.H{"results": h.Catalog.BulkProducts(c.Request.Context(), in)})
		}
	}))
	g.GET("/export.csv", h.exportProducts)
	g.POST("/import", h.importProducts)
	g.GET("/:id", func(c *gin.Context) {
		if p, ok := h.loadProduct(c, PermProductRead); ok {
			c.JSON(http.StatusOK, p)
		}
	})
	g.PUT("/:id", bind(func(c *gin.Context, in catalog.ProductInput) {
		if p, ok := h.loadProduct(c, PermProductUpdate); ok {
			p, err := h.Catalog.UpdateProduct(c.Request.Context(), p, in)
			httpx.Write(c, http.StatusOK, p, err)
		}
	}))
	g.DELETE("/:id", func(c *gin.Context) {
		if p, ok := h.loadProduct(c, PermProductDelete); ok {
			httpx.NoContent(c, h.Catalog.DeleteProduct(c.Request.Context(), p))
		}
	})
	g.POST("/:id/restore", func(c *gin.Context) {
		if !h.allow(c, PermProductDelete, catalog.TypeProduct) {
			return
		}
		p, err := h.Catalog.LoadDeletedProduct(c.Request.Context(), c.Param("id"))
		if err == nil {
			p, err = h.Catalog.RestoreProduct(c.Request.Context(), p)
		}
		httpx.Write(c, http.StatusOK, p, err)
	})
	h.registerAssets(g)
}

func (h *Handler) listProducts(c *gin.Context) {
	limit, after, ok := httpx.PageParams(c)
	var q productQuery
	if !ok || !httpx.BindQuery(c, &q) || !h.allowList(c, PermProductRead, PermProductDelete, catalog.TypeProduct, q.Deleted) {
		return
	}
	ps, err := h.Catalog.ListProducts(c.Request.Context(), catalog.ProductFilter{Query: q.Query, CategoryID: q.Category, Kind: q.Kind,
		Active: flag(q.Active), Deleted: q.Deleted}, after, limit+1)
	httpx.WritePage(c, ps, err, limit, func(p catalog.Product) string { return p.ID })
}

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

func (q productQuery) filter() catalog.ProductFilter {
	f := catalog.ProductFilter{Query: q.Query, CategoryID: q.Category, Kind: q.Kind, Deleted: q.Deleted}
	if q.Active != "" {
		active := q.Active == "true"
		f.Active = &active
	}
	return f
}

// loadProduct checks perm and loads the product of the path.
func (h *Handler) loadProduct(c *gin.Context, perm string) (catalog.Product, bool) {
	if !h.allow(c, perm, catalog.TypeProduct) {
		return catalog.Product{}, false
	}
	p, err := h.Catalog.LoadProduct(c.Request.Context(), c.Param("id"))
	if err != nil {
		httpx.Fail(c, err)
		return p, false
	}
	return p, true
}

func (h *Handler) registerProducts(g *gin.RouterGroup) {
	g.GET("", h.listProducts)
	g.POST("", func(c *gin.Context) {
		var in catalog.ProductInput
		if !httpx.BindJSON(c, &in) || !h.allow(c, PermProductCreate, catalog.TypeProduct) {
			return
		}
		p, err := h.Catalog.CreateProduct(c.Request.Context(), in)
		respond(c, http.StatusCreated, p, err)
	})
	g.POST("/bulk", h.bulkProducts)
	g.GET("/export.csv", h.exportProducts)
	g.POST("/import", h.importProducts)
	g.GET("/:id", func(c *gin.Context) {
		if p, ok := h.loadProduct(c, PermProductRead); ok {
			c.JSON(http.StatusOK, p)
		}
	})
	g.PUT("/:id", func(c *gin.Context) {
		var in catalog.ProductInput
		if !httpx.BindJSON(c, &in) {
			return
		}
		if p, ok := h.loadProduct(c, PermProductUpdate); ok {
			p, err := h.Catalog.UpdateProduct(c.Request.Context(), p, in)
			respond(c, http.StatusOK, p, err)
		}
	})
	g.DELETE("/:id", func(c *gin.Context) {
		if p, ok := h.loadProduct(c, PermProductDelete); ok {
			done(c, h.Catalog.DeleteProduct(c.Request.Context(), p))
		}
	})
	g.POST("/:id/restore", func(c *gin.Context) {
		if !h.allow(c, PermProductDelete, catalog.TypeProduct) {
			return
		}
		ctx := c.Request.Context()
		p, err := h.Catalog.LoadDeletedProduct(ctx, c.Param("id"))
		if err == nil {
			p, err = h.Catalog.RestoreProduct(ctx, p)
		}
		respond(c, http.StatusOK, p, err)
	})
	h.registerAssets(g)
}

func (h *Handler) listProducts(c *gin.Context) {
	p, after, ok := params(c)
	var q productQuery
	if !ok || !httpx.BindQuery(c, &q) || !h.allow(c, PermProductRead, catalog.TypeProduct) {
		return
	}
	if q.Deleted && !h.allow(c, PermProductDelete, catalog.TypeProduct) {
		return
	}
	items, err := h.Catalog.ListProducts(c.Request.Context(), q.filter(), after, p.Limit+1)
	if err != nil {
		httpx.Fail(c, err)
		return
	}
	page(c, items, p.Limit, func(v catalog.Product) string { return v.ID })
}

func (h *Handler) bulkProducts(c *gin.Context) {
	var in catalog.BulkInput
	if !httpx.BindJSON(c, &in) {
		return
	}
	perm := PermProductUpdate
	if in.Destructive() {
		perm = PermProductDelete
	}
	if !h.allow(c, perm, catalog.TypeProduct) {
		return
	}
	c.JSON(http.StatusOK, gin.H{"results": h.Catalog.BulkProducts(c.Request.Context(), in)})
}

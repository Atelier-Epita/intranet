package api

import (
	"net/http"

	"github.com/gin-gonic/gin"

	"github.com/Atelier-Epita/intranet/pkg/httpx"
	"github.com/Atelier-Epita/intranet/pkg/pagination"
	"github.com/Atelier-Epita/intranet/services/sales/internal/catalog"
)

type productQuery struct {
	Query       string `form:"q" binding:"max=200"`
	Category    string `form:"category_id" binding:"max=26"`
	Descendants bool   `form:"descendants"`
	Kind        string `form:"kind" binding:"omitempty,oneof=good service design"`
	Active      string `form:"active" binding:"omitempty,oneof=true false"`
	Deleted     bool   `form:"deleted"`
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
	g.GET("/:id/configuration", func(c *gin.Context) {
		if p, ok := h.loadProduct(c, PermProductRead); ok {
			t, err := h.Catalog.Tree(c.Request.Context())
			httpx.Write(c, http.StatusOK, t.Configure(p), err)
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

// listProducts pages by ID, or by position then ID in a single category.
func (h *Handler) listProducts(c *gin.Context) {
	page, err := pagination.Parse(c.Query("limit"), c.Query("cursor"))
	if err != nil {
		httpx.Fail(c, err)
		return
	}
	order, err := catalog.ProductSorts.Parse(c.Query("sort"), page.After)
	if err != nil {
		httpx.Fail(c, err)
		return
	}
	var q productQuery
	if !httpx.BindQuery(c, &q) || !h.allowList(c, PermProductRead, PermProductDelete, catalog.TypeProduct, q.Deleted) {
		return
	}
	f := catalog.ProductFilter{Order: order, Query: q.Query, CategoryID: q.Category, Descendants: q.Descendants, Kind: q.Kind,
		Active: flag(q.Active), Deleted: q.Deleted}
	ps, err := h.Catalog.ListProducts(c.Request.Context(), f, page.After, page.Limit+1)
	if err != nil {
		httpx.Fail(c, err)
		return
	}
	if order != nil {
		httpx.WriteSorted(c, ps, nil, page.Limit, order, nil)
		return
	}
	c.JSON(http.StatusOK, pagination.NewPage(ps, page.Limit, f.Cursor))
}

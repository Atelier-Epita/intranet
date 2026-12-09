package api

import (
	"net/http"

	"github.com/gin-gonic/gin"

	"github.com/Atelier-Epita/intranet/pkg/httpx"
	"github.com/Atelier-Epita/intranet/services/sales/internal/catalog"
)

// registerAssets mounts the assets of a product. Both the product permission (read) and the
// asset permission of the action are required.
func (h *Handler) registerAssets(g *gin.RouterGroup) {
	product := func(c *gin.Context, perm string) (catalog.Product, bool) {
		if !h.allow(c, perm, catalog.TypeAsset) {
			return catalog.Product{}, false
		}
		return h.loadProduct(c, PermProductRead)
	}
	asset := func(c *gin.Context, perm string) (catalog.Asset, bool) {
		p, ok := product(c, perm)
		if !ok {
			return catalog.Asset{}, false
		}
		a, err := h.Catalog.LoadAsset(c.Request.Context(), p, c.Param("asset"))
		if err != nil {
			httpx.Fail(c, err)
			return a, false
		}
		return a, true
	}
	g.GET("/:id/assets", func(c *gin.Context) {
		pg, after, ok := params(c)
		if !ok {
			return
		}
		p, ok := product(c, PermAssetRead)
		if !ok {
			return
		}
		items, err := h.Catalog.ListAssets(c.Request.Context(), p, after, pg.Limit+1)
		if err != nil {
			httpx.Fail(c, err)
			return
		}
		page(c, items, pg.Limit, func(v catalog.Asset) string { return v.ID })
	})
	g.POST("/:id/assets", func(c *gin.Context) {
		var in catalog.AssetInput
		if !httpx.BindJSON(c, &in) {
			return
		}
		if p, ok := product(c, PermAssetCreate); ok {
			a, err := h.Catalog.CreateAsset(c.Request.Context(), p, in)
			respond(c, http.StatusCreated, a, err)
		}
	})
	g.PATCH("/:id/assets/:asset", func(c *gin.Context) {
		var in catalog.AssetInput
		if !httpx.BindJSON(c, &in) {
			return
		}
		if a, ok := asset(c, PermAssetUpdate); ok {
			a, err := h.Catalog.UpdateAsset(c.Request.Context(), a, in)
			respond(c, http.StatusOK, a, err)
		}
	})
	g.DELETE("/:id/assets/:asset", func(c *gin.Context) {
		if a, ok := asset(c, PermAssetDelete); ok {
			done(c, h.Catalog.DeleteAsset(c.Request.Context(), a))
		}
	})
}

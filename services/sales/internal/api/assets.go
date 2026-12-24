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
	asset := func(c *gin.Context, perm string) (catalog.Product, catalog.Asset, bool) {
		p, ok := product(c, perm)
		if !ok {
			return p, catalog.Asset{}, false
		}
		a, err := h.Catalog.LoadAsset(c.Request.Context(), p, c.Param("asset"))
		a, ok = found(c, a, err)
		return p, a, ok
	}
	g.GET("/:id/assets", func(c *gin.Context) {
		limit, after, ok := httpx.PageParams(c)
		if !ok {
			return
		}
		if p, ok := product(c, PermAssetRead); ok {
			as, err := h.Catalog.ListAssets(c.Request.Context(), p, after, limit+1)
			httpx.WritePage(c, as, err, limit, func(a catalog.Asset) string { return a.ID })
		}
	})
	g.POST("/:id/assets", bind(func(c *gin.Context, in catalog.AssetInput) {
		if p, ok := product(c, PermAssetCreate); ok {
			a, err := h.Catalog.CreateAsset(c.Request.Context(), p, in)
			httpx.Write(c, http.StatusCreated, a, err)
		}
	}))
	g.PATCH("/:id/assets/:asset", bind(func(c *gin.Context, in catalog.AssetInput) {
		if p, a, ok := asset(c, PermAssetUpdate); ok {
			a, err := h.Catalog.UpdateAsset(c.Request.Context(), p, a, in)
			httpx.Write(c, http.StatusOK, a, err)
		}
	}))
	g.DELETE("/:id/assets/:asset", func(c *gin.Context) {
		if _, a, ok := asset(c, PermAssetDelete); ok {
			httpx.NoContent(c, h.Catalog.DeleteAsset(c.Request.Context(), a))
		}
	})
}

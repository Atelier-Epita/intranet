// Package api exposes the sales REST API under /v1/sales and the files delegate endpoint.
package api

import (
	"github.com/gin-gonic/gin"

	"github.com/Atelier-Epita/intranet/pkg/arn"
	"github.com/Atelier-Epita/intranet/pkg/attachment"
	"github.com/Atelier-Epita/intranet/pkg/authzclient"
	"github.com/Atelier-Epita/intranet/pkg/httpx"
	"github.com/Atelier-Epita/intranet/pkg/principal"
	"github.com/Atelier-Epita/intranet/services/sales/internal/catalog"
	"github.com/Atelier-Epita/intranet/services/sales/internal/dashboard"
	"github.com/Atelier-Epita/intranet/services/sales/internal/order"
	"github.com/Atelier-Epita/intranet/services/sales/internal/production"
	"github.com/Atelier-Epita/intranet/services/sales/internal/promotion"
	"github.com/Atelier-Epita/intranet/services/sales/internal/purchasing"
	"github.com/Atelier-Epita/intranet/services/sales/internal/stock"
	"github.com/Atelier-Epita/intranet/services/sales/internal/store"
)

// Permissions (see pkg/catalog). Catalogue permissions are global: they are checked on the
// organisation-wide patterns atl:sales:*:product/* and atl:sales:*:asset/*. Categories and their
// attribute schemas are part of the catalogue and use the product permissions.
const (
	PermProductRead   = "sales.product.read"
	PermProductCreate = "sales.product.create"
	PermProductUpdate = "sales.product.update"
	PermProductDelete = "sales.product.delete"
	PermAssetRead     = "sales.asset.read"
	PermAssetCreate   = "sales.asset.create"
	PermAssetUpdate   = "sales.asset.update"
	PermAssetDelete   = "sales.asset.delete"

	PermPromotionRead   = "sales.promotion.read"
	PermPromotionCreate = "sales.promotion.create"
	PermPromotionUpdate = "sales.promotion.update"
	PermPromotionDelete = "sales.promotion.delete"

	// Production items: project permissions, checked on the item with its site and project as parents.
	PermItemRead          = "sales.item.read"
	PermItemUpdate        = "sales.item.update"
	PermItemUpdateTask    = "sales.item.update_task"
	PermItemReportFailure = "sales.item.report_failure"
	PermItemPrint         = "sales.item.print"

	// PermDashboardRead shows the costs of orders: purchase links, trace and margin.
	PermDashboardRead = "sales.dashboard.read"
)

// Handler serves the API.
type Handler struct {
	Catalog    *catalog.Service
	Promotions *promotion.Service
	Orders     *order.Service
	Production *production.Service
	Purchasing *purchasing.Service
	Dashboard  *dashboard.Service
	Stock      *stock.Service
	Authz      authzclient.Authorizer
}

// Register mounts the routes under /v1/sales and the files delegate endpoint.
func (h *Handler) Register(r gin.IRouter) {
	g := r.Group("/v1/sales", principal.RequireAuth())
	h.registerCategories(g.Group("/categories"))
	h.registerProducts(g.Group("/products"))
	h.registerPromotions(g.Group("/promotions"))
	h.registerOrders(g.Group("/orders"))
	h.registerProduction(g)
	h.registerDesigns(g)
	h.registerPurchasing(g)
	h.registerDashboard(g)
	h.registerStock(g)
	attachment.Register(r, store.Service, h.authorizeAttachment)
}

// allow checks a global permission on the collection of typ; false when a response was sent.
func (h *Handler) allow(c *gin.Context, perm, typ string) bool {
	if err := h.Authz.Check(c.Request.Context(), perm, catalog.Collection(typ)); err != nil {
		httpx.Fail(c, err)
		return false
	}
	return true
}

// allowList checks the read permission of a list, and the delete one to see the deleted documents.
func (h *Handler) allowList(c *gin.Context, read, del, typ string, deleted bool) bool {
	return h.allow(c, read, typ) && (!deleted || h.allow(c, del, typ))
}

// flag parses an optional true or false query parameter, already validated.
func flag(v string) *bool {
	if v == "" {
		return nil
	}
	return new(v == "true")
}

// bind decodes the body and calls fn with it.
func bind[T any](fn func(c *gin.Context, in T)) gin.HandlerFunc {
	return func(c *gin.Context) {
		var in T
		if httpx.BindJSON(c, &in) {
			fn(c, in)
		}
	}
}

// resource is a site-owned document, checked with its authz parents.
type resource interface {
	ARN() arn.ARN
	Parents() []arn.ARN
}

// loaded checks perm on a document just loaded; false when a response was sent.
func loaded[T resource](h *Handler, c *gin.Context, perm string, v T, err error) (T, bool) {
	if err == nil {
		err = h.Authz.Check(c.Request.Context(), perm, v.ARN(), v.Parents()...)
	}
	if err != nil {
		httpx.Fail(c, err)
	}
	return v, err == nil
}

// found reports whether err is nil, or sends it.
func found[T any](c *gin.Context, v T, err error) (T, bool) {
	if err != nil {
		httpx.Fail(c, err)
	}
	return v, err == nil
}

// listOf is the answer of the lists that are not paginated.
func listOf[T any](list []T) gin.H { return gin.H{"items": list} }

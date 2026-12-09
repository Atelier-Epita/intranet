// Package api exposes the sales REST API under /v1/sales.
package api

import (
	"context"
	"net/http"

	"github.com/gin-gonic/gin"

	"github.com/Atelier-Epita/intranet/pkg/arn"
	"github.com/Atelier-Epita/intranet/pkg/httpx"
	"github.com/Atelier-Epita/intranet/pkg/pagination"
	"github.com/Atelier-Epita/intranet/pkg/principal"
	"github.com/Atelier-Epita/intranet/services/sales/internal/catalog"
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
)

// Authorizer asks authz for decisions.
type Authorizer interface {
	Check(ctx context.Context, permission string, target arn.ARN, parents ...arn.ARN) error
}

// Handler serves the API.
type Handler struct {
	Catalog *catalog.Service
	Authz   Authorizer
}

// Register mounts the routes under /v1/sales.
func (h *Handler) Register(r gin.IRouter) {
	g := r.Group("/v1/sales", principal.RequireAuth())
	h.registerCategories(g.Group("/categories"))
	h.registerProducts(g.Group("/products"))
}

// allow checks a global permission on the collection of typ; false when a response was sent.
func (h *Handler) allow(c *gin.Context, perm, typ string) bool {
	if err := h.Authz.Check(c.Request.Context(), perm, catalog.Collection(typ)); err != nil {
		httpx.Fail(c, err)
		return false
	}
	return true
}

// params parses the pagination query parameters; after is the last ID seen.
func params(c *gin.Context) (pagination.Params, string, bool) {
	p, err := pagination.Parse(c.Query("limit"), c.Query("cursor"))
	if err != nil {
		httpx.Fail(c, err)
		return p, "", false
	}
	after := ""
	if p.After != nil {
		after = p.After.ID
	}
	return p, after, true
}

// page writes a page of items fetched with limit+1.
func page[T any](c *gin.Context, items []T, limit int, id func(T) string) {
	c.JSON(http.StatusOK, pagination.NewPage(items, limit, func(v T) pagination.Cursor { return pagination.Cursor{ID: id(v)} }))
}

// respond writes v with status, or the error.
func respond(c *gin.Context, status int, v any, err error) {
	if err != nil {
		httpx.Fail(c, err)
		return
	}
	c.JSON(status, v)
}

// done answers 204, or the error.
func done(c *gin.Context, err error) {
	if err != nil {
		httpx.Fail(c, err)
		return
	}
	c.Status(http.StatusNoContent)
}

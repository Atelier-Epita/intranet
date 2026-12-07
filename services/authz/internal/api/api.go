// Package api exposes the authz REST API.
package api

import (
	"context"
	"net/http"
	"strings"

	"github.com/gin-gonic/gin"

	"github.com/Atelier-Epita/intranet/pkg/arn"
	"github.com/Atelier-Epita/intranet/pkg/catalog"
	"github.com/Atelier-Epita/intranet/pkg/httpx"
	"github.com/Atelier-Epita/intranet/pkg/pagination"
	"github.com/Atelier-Epita/intranet/pkg/principal"
	"github.com/Atelier-Epita/intranet/pkg/problem"
	"github.com/Atelier-Epita/intranet/services/authz/internal/apikeys"
	"github.com/Atelier-Epita/intranet/services/authz/internal/mfa"
	"github.com/Atelier-Epita/intranet/services/authz/internal/roles"
	"github.com/Atelier-Epita/intranet/services/authz/internal/store"
)

// Authorizer checks permissions of the principal in ctx and lists its permissions.
type Authorizer interface {
	Check(ctx context.Context, permission string, target arn.ARN, parents ...arn.ARN) error
	Effective(ctx context.Context, p principal.Principal) ([]string, bool, error)
}

// Handler serves the API.
type Handler struct {
	Authz  Authorizer
	Roles  *roles.Service
	Keys   *apikeys.Service
	Store  *store.Store
	MFA    *mfa.Service
	StepUp StepUp
}

// Collection ARNs.
var (
	rolesARN  = arn.New("authz", arn.Wildcard, "role", arn.Wildcard)
	keysARN   = arn.New("authz", arn.Wildcard, "apikey", arn.Wildcard)
	loginsARN = arn.New("authz", arn.Wildcard, "login", arn.Wildcard)
)

// Register mounts the routes.
func (h *Handler) Register(r gin.IRouter) {
	r.GET("/v1/public/settings", h.publicSettings)
	r.GET(contactImagePath, h.contactImage)
	g := r.Group("/v1/authz", principal.RequireAuth())
	g.GET("/permissions", h.permissions)
	g.GET("/me/permissions", h.myPermissions)
	g.GET("/me/assignments", h.myAssignments)
	g.GET("/me/logins", h.myLogins)
	g.GET("/logins", h.logins)
	g.GET("/assignments", h.assignments)
	g.GET("/directory/roles", h.directoryRoles)
	h.registerRoles(g.Group("/roles"), roleRoutes{h: h})
	h.registerRoles(g.Group("/projects/:id/roles"), roleRoutes{h: h, project: true})
	h.registerKeys(g)
	h.registerMFA(g)
	h.registerSettings(g.Group("/settings"))
	h.registerDeviceKeys(r)
}

// allow checks a permission and fails the request when denied.
func (h *Handler) allow(c *gin.Context, perm string, target arn.ARN) bool {
	if err := h.Authz.Check(c.Request.Context(), perm, target); err != nil {
		httpx.Fail(c, err)
		return false
	}
	return true
}

// pageParams parses the pagination query parameters.
func pageParams(c *gin.Context) (pagination.Params, bool) {
	p, err := pagination.Parse(c.Query("limit"), c.Query("cursor"))
	if err != nil {
		httpx.Fail(c, err)
		return p, false
	}
	return p, true
}

func after(p pagination.Params) string {
	if p.After == nil {
		return ""
	}
	return p.After.ID
}

// respondPage writes a page of items fetched with limit+1.
func respondPage[T any](c *gin.Context, items []T, limit int, id func(T) string) {
	c.JSON(http.StatusOK, pagination.NewPage(items, limit, func(t T) pagination.Cursor {
		return pagination.Cursor{ID: id(t)}
	}))
}

// userOnly rejects principals that are not users (API keys, services).
func userOnly(c *gin.Context) (principal.Principal, bool) {
	p := principal.FromContext(c.Request.Context())
	if p.Kind != principal.KindUser {
		httpx.Fail(c, problem.Forbidden("only users can use this endpoint"))
		return p, false
	}
	return p, true
}

type permissionView struct {
	Name      string        `json:"name"`
	Scope     catalog.Scope `json:"scope"`
	Elevated  bool          `json:"elevated"`
	Sensitive bool          `json:"sensitive"`
}

func (h *Handler) permissions(c *gin.Context) {
	p, ok := pageParams(c)
	if !ok {
		return
	}
	scope, service := c.Query("scope"), c.Query("service")
	var out []permissionView
	for _, perm := range catalog.All() {
		if (scope != "" && string(perm.Scope) != scope) || (service != "" && perm.Service() != service) ||
			(p.After != nil && strings.Compare(perm.Name, p.After.ID) <= 0) {
			continue
		}
		out = append(out, permissionView{Name: perm.Name, Scope: perm.Scope, Elevated: perm.Elevated, Sensitive: perm.Sensitive})
		if len(out) > p.Limit {
			break
		}
	}
	respondPage(c, out, p.Limit, func(v permissionView) string { return v.Name })
}

func (h *Handler) myPermissions(c *gin.Context) {
	names, admin, err := h.Authz.Effective(c.Request.Context(), principal.FromContext(c.Request.Context()))
	if err != nil {
		httpx.Fail(c, problem.Unavailable("authorization unavailable").Wrap(err))
		return
	}
	c.JSON(http.StatusOK, gin.H{"permissions": names, "can_admin_mode": admin})
}

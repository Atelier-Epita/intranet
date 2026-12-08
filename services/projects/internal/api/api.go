// Package api exposes the projects REST API and the files delegate endpoint.
package api

import (
	"context"
	"net/http"

	"github.com/gin-gonic/gin"

	"github.com/Atelier-Epita/intranet/pkg/arn"
	"github.com/Atelier-Epita/intranet/pkg/authzclient"
	"github.com/Atelier-Epita/intranet/pkg/httpx"
	"github.com/Atelier-Epita/intranet/pkg/pagination"
	"github.com/Atelier-Epita/intranet/pkg/principal"
	"github.com/Atelier-Epita/intranet/pkg/problem"
	"github.com/Atelier-Epita/intranet/services/projects/internal/order"
	"github.com/Atelier-Epita/intranet/services/projects/internal/project"
	"github.com/Atelier-Epita/intranet/services/projects/internal/work"
)

// Permissions (see pkg/catalog).
const (
	PermRead        = "projects.project.read"
	PermCreate      = "projects.project.create"
	PermUpdate      = "projects.project.update"
	PermDelete      = "projects.project.delete"
	PermReadAll     = "projects.project.read_all"
	PermManageRoles = "projects.project.manage_roles"
	PermAPIKeys     = "projects.apikey.manage"
	PermFileRead    = "projects.file.read"
	PermFileWrite   = "projects.file.write"

	PermOrderRead    = "projects.order.read"
	PermOrderManage  = "projects.order.manage"
	PermOrderProduce = "projects.order.produce"
)

// Authorizer asks authz for decisions.
type Authorizer interface {
	Check(ctx context.Context, permission string, target arn.ARN, parents ...arn.ARN) error
	Lookup(ctx context.Context, permission string) (authzclient.Scope, error)
}

// Handler serves the API.
type Handler struct {
	Projects *project.Service
	Work     *work.Service
	Orders   *order.Service
	Authz    Authorizer
}

// Register mounts the routes under /v1/projects and the internal ones under /internal/v1.
func (h *Handler) Register(r gin.IRouter) {
	g := r.Group("/v1/projects", principal.RequireAuth())
	g.GET("", h.list)
	g.POST("", h.create)
	g.GET("/:id", h.get)
	g.PATCH("/:id", h.update)
	g.DELETE("/:id", h.remove)
	g.POST("/:id/status", h.status)
	g.POST("/:id/provision", h.provision)
	h.registerWork(g)
	h.registerOrders(g)
	h.registerIntake(r, g)
	r.Group("/internal/v1", principal.RequireAuth()).POST("/attachments/authorize", h.authorizeAttachment)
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

func uid(ctx context.Context) string { return principal.FromContext(ctx).UserID() }

func denied(err error) bool {
	s := problem.From(err).Status
	return s == http.StatusForbidden || s == http.StatusUnauthorized
}

// canRead allows owners, members, projects.project.read holders and read_all in admin mode.
// Unreadable projects are reported as not found.
func (h *Handler) canRead(ctx context.Context, p project.Project) error {
	if p.IsOwner(uid(ctx)) || p.IsMember(uid(ctx)) {
		return nil
	}
	err := h.Authz.Check(ctx, PermRead, p.ARN(), p.Parents()...)
	if err == nil || !denied(err) {
		return err
	}
	if principal.FromContext(ctx).AdminMode {
		if aerr := h.Authz.Check(ctx, PermReadAll, p.ARN(), p.Parents()...); aerr == nil || !denied(aerr) {
			return aerr
		}
	}
	return problem.NotFound("project_not_found", "project not found")
}

// authorize allows the owner (every project permission) or holders of perm on p.
func (h *Handler) authorize(ctx context.Context, perm string, p project.Project) error {
	if p.IsOwner(uid(ctx)) {
		return nil
	}
	return h.Authz.Check(ctx, perm, p.ARN(), p.Parents()...)
}

// canEditWork allows project members and projects.project.update holders to edit needs and products.
func (h *Handler) canEditWork(ctx context.Context, p project.Project) error {
	if p.IsMember(uid(ctx)) {
		return nil
	}
	return h.authorize(ctx, PermUpdate, p)
}

// load returns the readable project of the path.
func (h *Handler) load(c *gin.Context) (project.Project, bool) {
	ctx := c.Request.Context()
	p, err := h.Projects.Load(ctx, c.Param("id"))
	if err == nil {
		err = h.canRead(ctx, p)
	}
	if err != nil {
		httpx.Fail(c, err)
		return p, false
	}
	return p, true
}

// loadFor returns the readable project of the path when the caller passes check.
func (h *Handler) loadFor(c *gin.Context, check func(context.Context, project.Project) error) (project.Project, bool) {
	p, ok := h.load(c)
	if !ok {
		return p, false
	}
	if err := check(c.Request.Context(), p); err != nil {
		httpx.Fail(c, err)
		return p, false
	}
	return p, true
}

func (h *Handler) can(perm string) func(context.Context, project.Project) error {
	return func(ctx context.Context, p project.Project) error { return h.authorize(ctx, perm, p) }
}

// capabilities computes what the caller may do on p (authz errors count as denied).
func (h *Handler) capabilities(ctx context.Context, p project.Project) *project.Capabilities {
	allowed := func(perm string) bool { return h.Authz.Check(ctx, perm, p.ARN(), p.Parents()...) == nil }
	owner, member := p.IsOwner(uid(ctx)), p.IsMember(uid(ctx))
	c := &project.Capabilities{
		Update: owner || allowed(PermUpdate), Delete: owner || allowed(PermDelete),
		ManageRoles: allowed(PermManageRoles), ManageAPIKeys: allowed(PermAPIKeys),
		FilesRead: owner || member || allowed(PermFileRead), FilesWrite: owner || allowed(PermFileWrite),
	}
	c.EditNeeds = member || c.Update
	return c
}

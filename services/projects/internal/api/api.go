// Package api exposes the projects REST API and the files delegate endpoint.
package api

import (
	"context"

	"github.com/gin-gonic/gin"

	"github.com/Atelier-Epita/intranet/pkg/attachment"
	"github.com/Atelier-Epita/intranet/pkg/authzclient"
	"github.com/Atelier-Epita/intranet/pkg/httpx"
	"github.com/Atelier-Epita/intranet/pkg/principal"
	"github.com/Atelier-Epita/intranet/pkg/problem"
	"github.com/Atelier-Epita/intranet/services/projects/internal/preset"
	"github.com/Atelier-Epita/intranet/services/projects/internal/production"
	"github.com/Atelier-Epita/intranet/services/projects/internal/project"
	"github.com/Atelier-Epita/intranet/services/projects/internal/store"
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

	PermItemRead          = "projects.item.read"
	PermItemUpdate        = "projects.item.update"
	PermItemUpdateTask    = "projects.item.update_task"
	PermItemReportFailure = "projects.item.report_failure"
	PermItemPrint         = "projects.item.print"
	PermPresetManage      = "projects.preset.manage"
)

// Handler serves the API.
type Handler struct {
	Projects   *project.Service
	Work       *work.Service
	Presets    *preset.Service
	Production *production.Service
	Authz      authzclient.Authorizer
}

// Register mounts the routes under /v1/projects and the internal ones under /internal/v1.
func (h *Handler) Register(r gin.IRouter) {
	g := r.Group("/v1/projects", principal.RequireAuth())
	g.GET("", h.list)
	g.POST("", h.create)
	g.GET("/me/tasks", principal.RequireUser(), h.myTasks)
	g.GET("/:id", h.get)
	g.PATCH("/:id", h.update)
	g.DELETE("/:id", h.remove)
	g.POST("/:id/status", h.status)
	g.POST("/:id/provision", h.provision)
	h.registerWork(g)
	h.registerPresets(g.Group("/presets"))
	h.registerProduction(g)
	h.registerItems(g)
	attachment.Register(r, store.Service, h.authorizeAttachment)
}

// uid returns the signed-in user, whose own projects need no permission ("" for API keys).
func uid(ctx context.Context) string { return principal.FromContext(ctx).SessionUserID() }

// canRead allows owners, members, projects.project.read holders and read_all in admin mode.
// Unreadable projects are reported as not found.
func (h *Handler) canRead(ctx context.Context, p project.Project) error {
	if p.IsOwner(uid(ctx)) || p.IsMember(uid(ctx)) {
		return nil
	}
	err := h.Authz.Check(ctx, PermRead, p.ARN(), p.Parents()...)
	if err == nil || !authzclient.Denied(err) {
		return err
	}
	if principal.FromContext(ctx).AdminMode {
		if aerr := h.Authz.Check(ctx, PermReadAll, p.ARN(), p.Parents()...); aerr == nil || !authzclient.Denied(aerr) {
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

type checkFn = func(context.Context, project.Project) error

// load returns the readable project of the path when the caller also passes check (nil to only read).
func (h *Handler) load(c *gin.Context, check checkFn) (project.Project, bool) {
	ctx := c.Request.Context()
	p, err := h.Projects.Load(ctx, c.Param("id"))
	if err == nil {
		err = h.canRead(ctx, p)
	}
	if err == nil && check != nil {
		err = check(ctx, p)
	}
	if err != nil {
		httpx.Fail(c, err)
		return p, false
	}
	return p, true
}

func (h *Handler) can(perm string) checkFn {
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

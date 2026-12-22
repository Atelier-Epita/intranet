// Package api exposes the members REST API.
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
	"github.com/Atelier-Epita/intranet/services/members/internal/history"
	"github.com/Atelier-Epita/intranet/services/members/internal/member"
	"github.com/Atelier-Epita/intranet/services/members/internal/membership"
	"github.com/Atelier-Epita/intranet/services/members/internal/training"
)

// Permissions (see pkg/catalog).
const (
	PermRead        = "members.member.read"
	PermCreate      = "members.member.create"
	PermUpdate      = "members.member.update"
	PermDelete      = "members.member.delete"
	PermReadPrivate = "members.member.read_private"
	PermExport      = "members.member.export"
	PermForceDelete = "members.member.force_delete"
	PermStatus      = "members.status.manage"
	PermTraining    = "members.training.manage"
	PermValidate    = "members.training.validate"
)

// Authorizer asks authz for decisions.
type Authorizer interface {
	Check(ctx context.Context, permission string, target arn.ARN, parents ...arn.ARN) error
	Lookup(ctx context.Context, permission string) (authzclient.Scope, error)
}

// Handler serves the API.
type Handler struct {
	Members    *member.Service
	Membership *membership.Service
	Trainings  *training.Service
	History    *history.Service
	Authz      Authorizer
}

// Register mounts routes under /v1/members and the files delegate.
func (h *Handler) Register(r gin.IRouter) {
	g := r.Group("/v1/members", principal.RequireAuth())
	g.GET("", h.list)
	g.POST("", h.create)
	g.GET("/directory", h.directory)
	g.GET("/me", h.me)
	g.GET("/me/export", h.gdprExport)
	g.PUT("/me/onboarding", h.completeOnboarding)
	g.GET("/export.csv", h.exportCSV)
	g.POST("/import", h.importCSV)
	g.POST("/bulk", h.bulk)
	g.POST("/sync/:id", h.sync)
	g.GET("/provisionings", h.listProvisionings)
	g.POST("/provisionings/:id/retry", h.retryProvisioning)
	h.registerStatuses(g)
	h.registerTrainings(g)
	g.GET("/:id", h.get)
	g.PATCH("/:id", h.update)
	g.DELETE("/:id", h.delete)
	g.POST("/:id/restore", h.restore)
	g.POST("/:id/onboarding", h.requestOnboarding)
	g.PUT("/:id/status", h.setStatus)
	g.GET("/:id/history", h.history)
	g.GET("/:id/terms", h.terms)
	h.registerMandates(g)
	h.registerValidations(g)
	r.Group("/internal/v1", principal.RequireAuth()).POST("/attachments/authorize", h.authorizeAttachment)
}

type pageQuery struct {
	Limit  string `form:"limit"`
	Cursor string `form:"cursor"`
}

// params parses pagination; after is the ID cursor ("" for the first page).
func params(c *gin.Context) (pagination.Params, string, bool) {
	var q pageQuery
	_ = c.ShouldBindQuery(&q)
	p, err := pagination.Parse(q.Limit, q.Cursor)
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

func byID[T any](id func(T) string) func(T) pagination.Cursor {
	return func(v T) pagination.Cursor { return pagination.Cursor{ID: id(v)} }
}

// respond writes a page or fails.
func respond[T any](c *gin.Context, items []T, err error, limit int, id func(T) string) {
	if err != nil {
		httpx.Fail(c, err)
		return
	}
	c.JSON(http.StatusOK, pagination.NewPage(items, limit, byID(id)))
}

// sessionUser returns the signed-in user, "" for other principals. An API key is not its owner: it
// is limited to its scopes, so rights held on one's own profile never apply to it.
func sessionUser(c *gin.Context) string {
	if p := principal.FromContext(c.Request.Context()); p.Kind == principal.KindUser {
		return p.ID
	}
	return ""
}

func isSelf(c *gin.Context, id string) bool {
	uid := sessionUser(c)
	return uid != "" && uid == id
}

func (h *Handler) check(c *gin.Context, perm string, target arn.ARN, parents ...arn.ARN) bool {
	if err := h.Authz.Check(c.Request.Context(), perm, target, parents...); err != nil {
		httpx.Fail(c, err)
		return false
	}
	return true
}

// loadMember loads :id and checks perm on it; members acting on themselves pass when allowSelf.
func (h *Handler) loadMember(c *gin.Context, perm string, allowSelf bool) (member.Member, bool) {
	m, err := h.Members.Load(c.Request.Context(), c.Param("id"))
	if err != nil {
		httpx.Fail(c, err)
		return m, false
	}
	if allowSelf && isSelf(c, m.ID) {
		return m, true
	}
	return m, h.check(c, perm, member.ARN(m.ID), member.SiteParents(m.SiteIDs)...)
}

// requireSelfOrRead authorizes reading the sub-resources of :id.
func (h *Handler) requireSelfOrRead(c *gin.Context) (string, bool) {
	m, ok := h.loadMember(c, PermRead, true)
	return m.ID, ok
}

func fail(c *gin.Context, p *problem.Problem) { httpx.Fail(c, p) }

// Package api exposes the members REST API.
package api

import (
	"github.com/gin-gonic/gin"

	"github.com/Atelier-Epita/intranet/pkg/arn"
	"github.com/Atelier-Epita/intranet/pkg/authzclient"
	"github.com/Atelier-Epita/intranet/pkg/httpx"
	"github.com/Atelier-Epita/intranet/pkg/principal"
	"github.com/Atelier-Epita/intranet/pkg/problem"
	"github.com/Atelier-Epita/intranet/services/members/internal/agreement"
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
	PermDocuments   = "members.document.manage"
)

// Handler serves the API.
type Handler struct {
	Members    *member.Service
	Membership *membership.Service
	Trainings  *training.Service
	Documents  *agreement.Service
	History    *history.Service
	Authz      authzclient.Authorizer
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
	h.registerDocuments(g)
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

// sessionUser returns the signed-in user, "" for other principals. An API key is not its owner: it
// is limited to its scopes, so rights held on one's own profile never apply to it.
func sessionUser(c *gin.Context) string {
	return principal.FromContext(c.Request.Context()).SessionUserID()
}

func isService(c *gin.Context, name string) bool {
	p := principal.FromContext(c.Request.Context())
	return p.Kind == principal.KindService && p.ID == name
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

// scope returns the caller's scope for perm and fails the request when it is empty.
func (h *Handler) scope(c *gin.Context, perm string) (authzclient.Scope, bool) {
	scope, err := h.Authz.Lookup(c.Request.Context(), perm)
	if err == nil && scope.Empty() {
		err = problem.Forbidden("permission denied")
	}
	if err != nil {
		httpx.Fail(c, err)
		return scope, false
	}
	return scope, true
}

// reply returns a function writing (value, error) results.
func reply(c *gin.Context, status int) func(any, error) {
	return func(v any, err error) { httpx.Write(c, status, v, err) }
}

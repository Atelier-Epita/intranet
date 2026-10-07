package api

import (
	"net/http"

	"github.com/gin-gonic/gin"

	"github.com/Atelier-Epita/intranet/pkg/arn"
	"github.com/Atelier-Epita/intranet/pkg/httpx"
	"github.com/Atelier-Epita/intranet/pkg/problem"
	"github.com/Atelier-Epita/intranet/services/authz/internal/model"
	"github.com/Atelier-Epita/intranet/services/authz/internal/roles"
	"github.com/Atelier-Epita/intranet/services/authz/internal/store"
)

// roleRoutes serves global roles (/roles) or the roles of one project (/projects/:id/roles).
type roleRoutes struct {
	h       *Handler
	project bool
}

func (h *Handler) registerRoles(g *gin.RouterGroup, rr roleRoutes) {
	g.GET("", rr.list)
	g.POST("", rr.create)
	g.GET("/:role", rr.get)
	g.PATCH("/:role", rr.update)
	g.DELETE("/:role", rr.remove)
	g.PUT("/:role/grants", rr.grants)
	g.GET("/:role/assignments", rr.listAssignments)
	g.POST("/:role/assignments", rr.assign)
	g.POST("/:role/assignments/remove", rr.unassign)
}

// projectARN returns the project of the request; the optional "site" query parameter
// lets site-level grants apply.
func projectARN(c *gin.Context) arn.ARN {
	site := c.Query("site")
	if site == "" || !roles.ValidID(site) {
		site = arn.Wildcard
	}
	return model.ProjectARN(site, c.Param("id"))
}

// gate authorizes perm on target, or project role management for project routes.
func (rr roleRoutes) gate(c *gin.Context, perm string, target arn.ARN) bool {
	if rr.project {
		if !roles.ValidID(c.Param("id")) {
			httpx.Fail(c, problem.NotFound("project_not_found", "project not found"))
			return false
		}
		return rr.h.allow(c, "projects.project.manage_roles", projectARN(c))
	}
	return rr.h.allow(c, perm, target)
}

// load authorizes perm on the role of the path and returns it.
func (rr roleRoutes) load(c *gin.Context, perm string) (model.Role, bool) {
	id := c.Param("role")
	if !rr.gate(c, perm, model.RoleARN(id)) {
		return model.Role{}, false
	}
	r, err := rr.h.Roles.Get(c.Request.Context(), id)
	if err == nil && rr.project && r.ProjectID != c.Param("id") {
		err = problem.NotFound("role_not_found", "role not found")
	}
	if err != nil {
		httpx.Fail(c, err)
		return r, false
	}
	return r, true
}

func (rr roleRoutes) list(c *gin.Context) {
	p, ok := pageParams(c)
	if !ok || !rr.gate(c, "authz.role.read", rolesARN) {
		return
	}
	f := store.RoleFilter{Scope: model.RoleScope(c.Query("scope")), ProjectID: c.Query("project_id")}
	if rr.project {
		f = store.RoleFilter{Scope: model.ScopeProject, ProjectID: c.Param("id")}
	}
	rs, err := rr.h.Roles.List(c.Request.Context(), f, after(p), p.Limit+1)
	if err != nil {
		httpx.Fail(c, err)
		return
	}
	respondPage(c, rs, p.Limit, func(r model.Role) string { return r.ID })
}

func (rr roleRoutes) create(c *gin.Context) {
	var in roles.Input
	if !rr.gate(c, "authz.role.create", rolesARN) || !httpx.BindJSON(c, &in) {
		return
	}
	in.Scope, in.ProjectID = model.ScopeGlobal, ""
	if rr.project {
		in.Scope, in.ProjectID, in.KeycloakRole = model.ScopeProject, c.Param("id"), ""
	}
	r, err := rr.h.Roles.Create(c.Request.Context(), in, false)
	if err != nil {
		httpx.Fail(c, err)
		return
	}
	c.JSON(http.StatusCreated, r)
}

func (rr roleRoutes) get(c *gin.Context) {
	if r, ok := rr.load(c, "authz.role.read"); ok {
		c.JSON(http.StatusOK, r)
	}
}

func (rr roleRoutes) update(c *gin.Context) {
	var p roles.Patch
	r, ok := rr.load(c, "authz.role.update")
	if !ok || !httpx.BindJSON(c, &p) {
		return
	}
	if rr.project {
		p.KeycloakRole = nil
	}
	r, err := rr.h.Roles.Update(c.Request.Context(), r.ID, p)
	if err != nil {
		httpx.Fail(c, err)
		return
	}
	c.JSON(http.StatusOK, r)
}

func (rr roleRoutes) remove(c *gin.Context) {
	r, ok := rr.load(c, "authz.role.delete")
	if !ok {
		return
	}
	if err := rr.h.Roles.Delete(c.Request.Context(), r.ID); err != nil {
		httpx.Fail(c, err)
		return
	}
	c.Status(http.StatusNoContent)
}

type grantsBody struct {
	Grants []model.Grant `json:"grants" binding:"max=500,dive"`
}

func (rr roleRoutes) grants(c *gin.Context) {
	var b grantsBody
	r, ok := rr.load(c, "authz.role.update")
	if !ok || !httpx.BindJSON(c, &b) {
		return
	}
	r, err := rr.h.Roles.ReplaceGrants(c.Request.Context(), r.ID, b.Grants)
	if err != nil {
		httpx.Fail(c, err)
		return
	}
	c.JSON(http.StatusOK, r)
}

func (rr roleRoutes) listAssignments(c *gin.Context) {
	p, ok := pageParams(c)
	if !ok {
		return
	}
	r, ok := rr.load(c, "authz.role.read")
	if !ok {
		return
	}
	as, err := rr.h.Roles.Assignments(c.Request.Context(), store.AssignmentFilter{RoleID: r.ID}, after(p), p.Limit+1)
	if err != nil {
		httpx.Fail(c, err)
		return
	}
	respondPage(c, as, p.Limit, func(a model.Assignment) string { return a.ID })
}

type subjectsBody struct {
	Subjects []roles.Subject `json:"subjects" binding:"required,min=1,max=200,dive"`
}

func (rr roleRoutes) assign(c *gin.Context) {
	var b subjectsBody
	r, ok := rr.load(c, "authz.role.assign")
	if !ok || !httpx.BindJSON(c, &b) {
		return
	}
	as, err := rr.h.Roles.Assign(c.Request.Context(), r.ID, b.Subjects, model.SourceManual)
	if err != nil {
		httpx.Fail(c, err)
		return
	}
	c.JSON(http.StatusOK, gin.H{"items": as})
}

func (rr roleRoutes) unassign(c *gin.Context) {
	var b subjectsBody
	r, ok := rr.load(c, "authz.role.assign")
	if !ok || !httpx.BindJSON(c, &b) {
		return
	}
	n, err := rr.h.Roles.Unassign(c.Request.Context(), r.ID, b.Subjects, "")
	if err != nil {
		httpx.Fail(c, err)
		return
	}
	c.JSON(http.StatusOK, gin.H{"removed": n})
}

// assignments lists the assignments of any subject.
func (h *Handler) assignments(c *gin.Context) {
	p, ok := pageParams(c)
	if !ok || !h.allow(c, "authz.role.read", rolesARN) {
		return
	}
	f := store.AssignmentFilter{SubjectKind: model.SubjectKind(c.Query("subject_kind")), SubjectID: c.Query("subject_id")}
	as, err := h.Roles.Assignments(c.Request.Context(), f, after(p), p.Limit+1)
	if err != nil {
		httpx.Fail(c, err)
		return
	}
	respondPage(c, as, p.Limit, func(a model.Assignment) string { return a.ID })
}

func (h *Handler) myAssignments(c *gin.Context) {
	p, ok := pageParams(c)
	if !ok {
		return
	}
	pr, ok := userOnly(c)
	if !ok {
		return
	}
	f := store.AssignmentFilter{SubjectKind: model.SubjectUser, SubjectID: pr.ID}
	as, err := h.Roles.Assignments(c.Request.Context(), f, after(p), p.Limit+1)
	if err != nil {
		httpx.Fail(c, err)
		return
	}
	respondPage(c, as, p.Limit, func(a model.Assignment) string { return a.ID })
}

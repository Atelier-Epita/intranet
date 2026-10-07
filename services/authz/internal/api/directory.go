package api

import (
	"net/http"

	"github.com/gin-gonic/gin"

	"github.com/Atelier-Epita/intranet/pkg/arn"
	"github.com/Atelier-Epita/intranet/pkg/httpx"
	"github.com/Atelier-Epita/intranet/pkg/principal"
	"github.com/Atelier-Epita/intranet/pkg/problem"
	"github.com/Atelier-Epita/intranet/services/authz/internal/model"
	"github.com/Atelier-Epita/intranet/services/authz/internal/roles"
	"github.com/Atelier-Epita/intranet/services/authz/internal/store"
)

// roleEntry is the public card of a role: no grants, no assignments.
type roleEntry struct {
	ID        string          `json:"id"`
	Name      string          `json:"name"`
	Scope     model.RoleScope `json:"scope"`
	ProjectID string          `json:"project_id,omitempty"`
}

type directoryQuery struct {
	Scope     string `form:"scope" binding:"omitempty,oneof=global project"`
	ProjectID string `form:"project_id" binding:"max=64"`
}

// directoryRoles lists role names for pickers (event invitations). Users need no grant for
// global roles; other principals need authz.role.read. Project roles are only listed for a
// project the caller can read (projects.project.read) or holds a role of.
func (h *Handler) directoryRoles(c *gin.Context) {
	p, ok := pageParams(c)
	if !ok {
		return
	}
	var q directoryQuery
	if !httpx.BindQuery(c, &q) {
		return
	}
	f := store.RoleFilter{Scope: model.ScopeGlobal}
	if q.Scope == string(model.ScopeProject) {
		if !roles.ValidID(q.ProjectID) {
			httpx.Fail(c, problem.Validation(map[string]string{"project_id": "required"}))
			return
		}
		f = store.RoleFilter{Scope: model.ScopeProject, ProjectID: q.ProjectID}
	}
	pr := principal.FromContext(c.Request.Context())
	if pr.Kind != principal.KindUser && !h.allow(c, "authz.role.read", rolesARN) {
		return
	}
	if f.Scope == model.ScopeProject && !h.canReadProject(c, pr, f.ProjectID) {
		return
	}
	rs, err := h.Roles.List(c.Request.Context(), f, after(p), p.Limit+1)
	if err != nil {
		httpx.Fail(c, err)
		return
	}
	out := make([]roleEntry, len(rs))
	for i, r := range rs {
		out[i] = roleEntry{ID: r.ID, Name: r.Name, Scope: r.Scope, ProjectID: r.ProjectID}
	}
	respondPage(c, out, p.Limit, func(e roleEntry) string { return e.ID })
}

// canReadProject allows projects.project.read holders and members of a role of the project.
func (h *Handler) canReadProject(c *gin.Context, pr principal.Principal, projectID string) bool {
	ctx := c.Request.Context()
	err := h.Authz.Check(ctx, "projects.project.read", model.ProjectARN(arn.Wildcard, projectID))
	if err == nil {
		return true
	}
	if problem.From(err).Status != http.StatusForbidden {
		httpx.Fail(c, err)
		return false
	}
	kind, id := model.SubjectUser, pr.ID
	if pr.Kind == principal.KindAPIKey {
		kind = model.SubjectAPIKey
	}
	held, herr := h.Roles.HoldsProjectRole(ctx, kind, id, projectID)
	switch {
	case herr != nil:
		httpx.Fail(c, herr)
	case !held:
		httpx.Fail(c, err)
	}
	return herr == nil && held
}

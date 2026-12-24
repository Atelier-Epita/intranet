package api

import (
	"context"
	"errors"
	"net/http"

	"github.com/gin-gonic/gin"

	"github.com/Atelier-Epita/intranet/pkg/arn"
	"github.com/Atelier-Epita/intranet/pkg/authzclient"
	"github.com/Atelier-Epita/intranet/pkg/httpx"
	"github.com/Atelier-Epita/intranet/pkg/principal"
	"github.com/Atelier-Epita/intranet/pkg/problem"
	"github.com/Atelier-Epita/intranet/services/projects/internal/project"
)

type listQuery struct {
	Site     string `form:"site" binding:"max=64"`
	Status   string `form:"status" binding:"max=32"`
	Mine     bool   `form:"mine"`
	Query    string `form:"q" binding:"max=200"`
	Tag      string `form:"tag" binding:"max=32"`
	Customer string `form:"customer" binding:"max=32"`
}

// scope returns the read scope of the caller: projects.project.read, plus read_all in admin mode.
func (h *Handler) scope(ctx context.Context) (authzclient.Scope, error) {
	s, err := h.Authz.Lookup(ctx, PermRead)
	if err != nil || s.All || !principal.FromContext(ctx).AdminMode {
		return s, err
	}
	all, err := h.Authz.Lookup(ctx, PermReadAll)
	if err != nil {
		return s, err
	}
	return s.Union(all), nil
}

func (h *Handler) list(c *gin.Context) {
	limit, after, order, ok := httpx.SortParams(c, project.Sorts)
	if !ok {
		return
	}
	var q listQuery
	if !httpx.BindQuery(c, &q) {
		return
	}
	if q.Status != "" && !project.ValidStatus(q.Status) {
		httpx.Fail(c, problem.Validation(map[string]string{"status": "invalid"}))
		return
	}
	ctx := c.Request.Context()
	f := project.Filter{Order: order, UserID: uid(ctx), Mine: q.Mine, Site: q.Site, Status: q.Status, Tag: q.Tag, Customer: q.Customer, Query: q.Query}
	if f.Mine && f.UserID == "" {
		httpx.Fail(c, problem.Forbidden("a user session is required"))
		return
	}
	if !f.Mine {
		s, err := h.scope(ctx)
		if err != nil {
			httpx.Fail(c, err)
			return
		}
		f.Scope = s
	}
	items, err := h.Projects.List(ctx, f, after, limit+1)
	httpx.WriteSorted(c, items, err, limit, order, func(p project.Project) string { return p.ID })
}

func (h *Handler) create(c *gin.Context) {
	var in project.Input
	if !httpx.BindJSON(c, &in) {
		return
	}
	ctx := c.Request.Context()
	needs, err := h.Presets.Apply(ctx, &in)
	var p project.Project
	if err == nil {
		p, err = h.Projects.Prepare(ctx, in)
	}
	if err == nil {
		err = h.Authz.Check(ctx, PermCreate, arn.New("projects", p.SiteID, "project", arn.Wildcard))
	}
	if err == nil {
		p, err = h.Projects.Create(ctx, p)
	}
	if err == nil {
		if err = h.Work.CreateNeeds(ctx, p, needs); err != nil {
			err = errors.Join(err, h.Projects.Delete(ctx, p)) // the caller may then create it again
		}
	}
	h.respond(c, http.StatusCreated, p, err)
}

func (h *Handler) get(c *gin.Context) {
	if p, ok := h.load(c, nil); ok {
		h.respond(c, http.StatusOK, p, nil)
	}
}

// respond writes p with the caller's capabilities, or fails with err.
func (h *Handler) respond(c *gin.Context, status int, p project.Project, err error) {
	if err == nil {
		p.Capabilities = h.capabilities(c.Request.Context(), p)
	}
	httpx.Write(c, status, p, err)
}

func (h *Handler) update(c *gin.Context) {
	var patch project.Patch
	if !httpx.BindJSON(c, &patch) {
		return
	}
	p, ok := h.load(c, h.can(PermUpdate))
	if !ok {
		return
	}
	p, err := h.Projects.Update(c.Request.Context(), p, patch)
	h.respond(c, http.StatusOK, p, err)
}

type statusBody struct {
	Status string `json:"status" binding:"required,max=32"`
}

func (h *Handler) status(c *gin.Context) {
	var b statusBody
	if !httpx.BindJSON(c, &b) {
		return
	}
	p, ok := h.load(c, h.can(PermUpdate))
	if !ok {
		return
	}
	p, err := h.Projects.ChangeStatus(c.Request.Context(), p, b.Status)
	h.respond(c, http.StatusOK, p, err)
}

func (h *Handler) provision(c *gin.Context) {
	if p, ok := h.load(c, h.can(PermUpdate)); ok {
		p, err := h.Projects.Provision(c.Request.Context(), p.ID)
		h.respond(c, http.StatusOK, p, err)
	}
}

func (h *Handler) remove(c *gin.Context) {
	if p, ok := h.load(c, h.can(PermDelete)); ok {
		httpx.NoContent(c, h.Projects.Delete(c.Request.Context(), p))
	}
}

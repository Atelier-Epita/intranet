package api

import (
	"context"
	"net/http"

	"github.com/gin-gonic/gin"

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
	return authzclient.Scope{All: all.All, Sites: append(s.Sites, all.Sites...),
		Projects: append(s.Projects, all.Projects...), IDs: append(s.IDs, all.IDs...)}, nil
}

func (h *Handler) list(c *gin.Context) {
	p, after, ok := params(c)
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
	f := project.Filter{UserID: uid(ctx), Mine: q.Mine, Site: q.Site, Status: q.Status, Tag: q.Tag, Customer: q.Customer, Query: q.Query}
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
	items, err := h.Projects.List(ctx, f, after, p.Limit+1)
	if err != nil {
		httpx.Fail(c, err)
		return
	}
	page(c, items, p.Limit, func(p project.Project) string { return p.ID })
}

func (h *Handler) create(c *gin.Context) {
	var in project.Input
	if !httpx.BindJSON(c, &in) {
		return
	}
	ctx := c.Request.Context()
	p, err := h.Projects.Prepare(ctx, in)
	if err == nil {
		err = h.Authz.Check(ctx, PermCreate, p.ARN(), p.Parents()...)
	}
	if err == nil {
		p, err = h.Projects.Create(ctx, p)
	}
	if err != nil {
		httpx.Fail(c, err)
		return
	}
	p.Capabilities = h.capabilities(ctx, p)
	c.JSON(http.StatusCreated, p)
}

func (h *Handler) get(c *gin.Context) {
	if p, ok := h.load(c); ok {
		p.Capabilities = h.capabilities(c.Request.Context(), p)
		c.JSON(http.StatusOK, p)
	}
}

// respond writes p with the caller's capabilities, or fails with err.
func (h *Handler) respond(c *gin.Context, p project.Project, err error) {
	if err != nil {
		httpx.Fail(c, err)
		return
	}
	p.Capabilities = h.capabilities(c.Request.Context(), p)
	c.JSON(http.StatusOK, p)
}

func (h *Handler) update(c *gin.Context) {
	var patch project.Patch
	if !httpx.BindJSON(c, &patch) {
		return
	}
	p, ok := h.loadFor(c, h.can(PermUpdate))
	if !ok {
		return
	}
	p, err := h.Projects.Update(c.Request.Context(), p, patch)
	h.respond(c, p, err)
}

type statusBody struct {
	Status string `json:"status" binding:"required,max=32"`
}

func (h *Handler) status(c *gin.Context) {
	var b statusBody
	if !httpx.BindJSON(c, &b) {
		return
	}
	p, ok := h.loadFor(c, h.can(PermUpdate))
	if !ok {
		return
	}
	p, err := h.Projects.ChangeStatus(c.Request.Context(), p, b.Status)
	h.respond(c, p, err)
}

func (h *Handler) provision(c *gin.Context) {
	p, ok := h.loadFor(c, h.can(PermUpdate))
	if !ok {
		return
	}
	p, err := h.Projects.Provision(c.Request.Context(), p.ID)
	h.respond(c, p, err)
}

func (h *Handler) remove(c *gin.Context) {
	p, ok := h.loadFor(c, h.can(PermDelete))
	if !ok {
		return
	}
	if err := h.Projects.Delete(c.Request.Context(), p); err != nil {
		httpx.Fail(c, err)
		return
	}
	c.Status(http.StatusNoContent)
}

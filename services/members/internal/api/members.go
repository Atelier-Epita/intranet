package api

import (
	"net/http"

	"github.com/gin-gonic/gin"

	"github.com/Atelier-Epita/intranet/pkg/httpx"
	"github.com/Atelier-Epita/intranet/pkg/principal"
	"github.com/Atelier-Epita/intranet/pkg/problem"
	"github.com/Atelier-Epita/intranet/services/members/internal/member"
)

type listQuery struct {
	Query          string `form:"q" binding:"max=128"`
	Status         string `form:"status" binding:"max=32"`
	Pole           string `form:"pole" binding:"max=32"`
	Site           string `form:"site" binding:"max=64"`
	IncludeDeleted bool   `form:"include_deleted"`
}

// filter builds the member filter of a list or export request.
func (h *Handler) filter(c *gin.Context, perm string) (member.Filter, bool) {
	var q listQuery
	if !httpx.BindQuery(c, &q) {
		return member.Filter{}, false
	}
	f := member.Filter{Query: q.Query, Status: q.Status, Pole: q.Pole, Site: q.Site, IncludeDeleted: q.IncludeDeleted}
	scope, err := h.Authz.Lookup(c.Request.Context(), perm)
	if err != nil {
		httpx.Fail(c, err)
		return f, false
	}
	if scope.Empty() {
		fail(c, problem.Forbidden("permission denied"))
		return f, false
	}
	f.Scope = scope
	if q.IncludeDeleted && !h.check(c, PermDelete, member.Collection) {
		return f, false
	}
	return f, true
}

func (h *Handler) list(c *gin.Context) {
	p, after, ok := params(c)
	if !ok {
		return
	}
	f, ok := h.filter(c, PermRead)
	if !ok {
		return
	}
	vs, err := h.Members.List(c.Request.Context(), f, after, p.Limit+1)
	respond(c, vs, err, p.Limit, func(v member.View) string { return v.ID })
}

func (h *Handler) create(c *gin.Context) {
	var in member.Input
	if !httpx.BindJSON(c, &in) {
		return
	}
	if !h.check(c, PermCreate, member.Collection, member.SiteParents(in.SiteIDs)...) {
		return
	}
	res, err := h.Members.Create(c.Request.Context(), in)
	switch {
	case err != nil:
		httpx.Fail(c, err)
	case res.Member != nil:
		c.JSON(http.StatusCreated, res)
	default:
		c.JSON(http.StatusAccepted, res)
	}
}

// me returns the caller's profile; API keys get their owner's, without private fields.
func (h *Handler) me(c *gin.Context) {
	ctx := c.Request.Context()
	uid := principal.FromContext(ctx).UserID() //nolint:forbidigo // keys only get the public profile
	if uid == "" {
		fail(c, problem.Forbidden("only users have a member profile"))
		return
	}
	m, err := h.Members.EnsureSelf(ctx, uid)
	if err != nil {
		httpx.Fail(c, err)
		return
	}
	if !isSelf(c, m.ID) {
		c.JSON(http.StatusOK, member.ViewOf(m))
		return
	}
	reply(c, http.StatusOK)(h.Members.PrivateView(ctx, m)) //nolint:forbidigo // self, checked above
}

func (h *Handler) get(c *gin.Context) {
	m, ok := h.loadMember(c, PermRead, true)
	if !ok {
		return
	}
	if !isSelf(c, m.ID) {
		if c.Query("private") != "true" {
			c.JSON(http.StatusOK, member.ViewOf(m))
			return
		}
		if !h.check(c, PermReadPrivate, member.ARN(m.ID), member.SiteParents(m.SiteIDs)...) {
			return
		}
		if err := h.Members.AuditRead(c.Request.Context(), PermReadPrivate, member.ARN(m.ID).String()); err != nil {
			httpx.Fail(c, err)
			return
		}
	}
	reply(c, http.StatusOK)(h.Members.PrivateView(c.Request.Context(), m)) //nolint:forbidigo // self or audited read_private
}

func (h *Handler) update(c *gin.Context) {
	var p member.Patch
	if !httpx.BindJSON(c, &p) {
		return
	}
	m, ok := h.loadMember(c, PermUpdate, !p.AdminOnly())
	if !ok {
		return
	}
	update := h.Members.Update
	if isSelf(c, m.ID) {
		update = h.Members.UpdateOwn //nolint:forbidigo // self, checked above
	}
	reply(c, http.StatusOK)(update(c.Request.Context(), m.ID, p))
}

// reply returns a function writing (value, error) results.
func reply(c *gin.Context, status int) func(any, error) {
	return func(v any, err error) {
		if err != nil {
			httpx.Fail(c, err)
			return
		}
		c.JSON(status, v)
	}
}

func (h *Handler) delete(c *gin.Context) {
	force := c.Query("force") == "true"
	perm := PermDelete
	if force {
		perm = PermForceDelete
	}
	m, ok := h.loadMember(c, perm, false)
	if !ok {
		return
	}
	if force {
		reply(c, http.StatusOK)(h.Members.Erase(c.Request.Context(), m.ID, true))
		return
	}
	reply(c, http.StatusOK)(h.Members.Delete(c.Request.Context(), m.ID))
}

func (h *Handler) restore(c *gin.Context) {
	if m, ok := h.loadMember(c, PermDelete, false); ok {
		reply(c, http.StatusOK)(h.Members.Restore(c.Request.Context(), m.ID))
	}
}

type statusBody struct {
	Status string `json:"status" binding:"required,max=32"`
}

func (h *Handler) setStatus(c *gin.Context) {
	var b statusBody
	if !httpx.BindJSON(c, &b) {
		return
	}
	if m, ok := h.loadMember(c, PermUpdate, false); ok {
		reply(c, http.StatusOK)(h.Members.ChangeStatus(c.Request.Context(), m.ID, b.Status))
	}
}

func (h *Handler) sync(c *gin.Context) {
	if !h.check(c, PermCreate, member.Collection) {
		return
	}
	reply(c, http.StatusOK)(h.Members.Sync(c.Request.Context(), c.Param("id")))
}

func (h *Handler) listProvisionings(c *gin.Context) {
	p, after, ok := params(c)
	if !ok || !h.check(c, PermCreate, member.Collection) {
		return
	}
	ps, err := h.Members.ListProvisionings(c.Request.Context(), after, p.Limit+1)
	respond(c, ps, err, p.Limit, func(v member.ProvisioningView) string { return v.ID })
}

func (h *Handler) retryProvisioning(c *gin.Context) {
	if !h.check(c, PermCreate, member.Collection) {
		return
	}
	res, err := h.Members.Retry(c.Request.Context(), c.Param("id"))
	switch {
	case err != nil:
		httpx.Fail(c, err)
	case res.Member != nil:
		c.JSON(http.StatusCreated, res)
	default:
		c.JSON(http.StatusAccepted, res)
	}
}

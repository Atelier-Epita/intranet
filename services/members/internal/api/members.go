package api

import (
	"context"
	"net/http"
	"slices"

	"github.com/gin-gonic/gin"

	"github.com/Atelier-Epita/intranet/pkg/arn"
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
	var ok bool
	if f.Scope, ok = h.scope(c, perm); !ok {
		return f, false
	}
	if q.IncludeDeleted && !h.check(c, PermDelete, member.Collection) {
		return f, false
	}
	return f, true
}

func (h *Handler) list(c *gin.Context) {
	limit, after, order, ok := httpx.SortParams(c, member.Sorts)
	if !ok {
		return
	}
	f, ok := h.filter(c, PermRead)
	if !ok {
		return
	}
	f.Order = order
	vs, err := h.Members.List(c.Request.Context(), f, after, limit+1)
	httpx.WriteSorted(c, vs, err, limit, order, func(v member.View) string { return v.ID })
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
	writeResult(c, res, err)
}

// writeResult answers 201 with the member, or 202 when its accounts could not be provisioned yet.
func writeResult(c *gin.Context, res member.Result, err error) {
	status := http.StatusCreated
	if res.Member == nil {
		status = http.StatusAccepted
	}
	httpx.Write(c, status, res, err)
}

// me returns the caller's profile; API keys get their owner's, without private fields.
func (h *Handler) me(c *gin.Context) {
	ctx := c.Request.Context()
	uid := principal.FromContext(ctx).UserID() //nolint:forbidigo // keys only get the public profile
	if uid == "" {
		httpx.Fail(c, problem.Forbidden("only users have a member profile"))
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
	m, ok := h.readMember(c, c.Param("id"))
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
	if err := h.mayAddSites(c.Request.Context(), m, p.SiteIDs); err != nil {
		httpx.Fail(c, err)
		return
	}
	update := h.Members.Update
	if isSelf(c, m.ID) {
		update = h.Members.UpdateOwn //nolint:forbidigo // self, checked above
	}
	reply(c, http.StatusOK)(update(c.Request.Context(), m.ID, p))
}

// mayAddSites checks members.member.update on the sites a patch adds to m.
func (h *Handler) mayAddSites(ctx context.Context, m member.Member, sites *[]string) error {
	if sites == nil || !member.ValidSites(*sites) { // the service refuses invalid ones
		return nil
	}
	for _, s := range *sites {
		if slices.Contains(m.SiteIDs, s) {
			continue
		}
		if err := h.Authz.Check(ctx, PermUpdate, member.ARN(m.ID), arn.Site(s)); err != nil {
			return err
		}
	}
	return nil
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
	limit, after, ok := httpx.PageParams(c)
	if !ok || !h.check(c, PermCreate, member.Collection) {
		return
	}
	ps, err := h.Members.ListProvisionings(c.Request.Context(), after, limit+1)
	httpx.WritePage(c, ps, err, limit, func(v member.ProvisioningView) string { return v.ID })
}

func (h *Handler) retryProvisioning(c *gin.Context) {
	if !h.check(c, PermCreate, member.Collection) {
		return
	}
	res, err := h.Members.Retry(c.Request.Context(), c.Param("id"))
	writeResult(c, res, err)
}

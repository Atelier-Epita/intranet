package api

import (
	"net/http"

	"github.com/gin-gonic/gin"

	"github.com/Atelier-Epita/intranet/pkg/httpx"
	"github.com/Atelier-Epita/intranet/pkg/pagination"
	"github.com/Atelier-Epita/intranet/pkg/principal"
	"github.com/Atelier-Epita/intranet/pkg/problem"
	"github.com/Atelier-Epita/intranet/services/events/internal/event"
)

type listQuery struct {
	Site    string `form:"site"`
	Project string `form:"project"`
	Mine    bool   `form:"mine"`
}

// filter reads the site/project/mine filters.
func filter(c *gin.Context) (event.Filter, bool) {
	var q listQuery
	if !httpx.BindQuery(c, &q) {
		return event.Filter{}, false
	}
	f := event.Filter{Site: q.Site, Project: q.Project}
	if q.Mine {
		uid, ok := userID(c)
		if !ok {
			return f, false
		}
		f.CreatedBy = uid
	}
	return f, true
}

func (h *Handler) list(c *gin.Context) {
	p, ok := params(c)
	if !ok {
		return
	}
	f, ok := filter(c)
	if !ok {
		return
	}
	a, err := h.access(c.Request.Context())
	if err != nil {
		httpx.Fail(c, err)
		return
	}
	after := ""
	if p.After != nil {
		after = p.After.ID
	}
	items, err := h.Events.List(c.Request.Context(), a, f, after, p.Limit+1)
	if err != nil {
		httpx.Fail(c, err)
		return
	}
	for i := range items {
		items[i] = items[i].View()
	}
	c.JSON(http.StatusOK, pagination.NewPage(items, p.Limit, func(e event.Event) pagination.Cursor {
		return pagination.Cursor{ID: e.ID}
	}))
}

func (h *Handler) create(c *gin.Context) {
	var d event.Details
	if !httpx.BindJSON(c, &d) {
		return
	}
	ctx := c.Request.Context()
	e, err := h.Events.Prepare(ctx, d)
	if err != nil {
		httpx.Fail(c, err)
		return
	}
	if err := h.Authz.Check(ctx, PermCreate, e.ARN(), e.Parents()...); err != nil {
		httpx.Fail(c, err)
		return
	}
	if e, err = h.Events.Create(ctx, e); err != nil {
		httpx.Fail(c, err)
		return
	}
	c.JSON(http.StatusCreated, e.View())
}

// load returns :id when the caller may read it; unreadable private events are not found.
func (h *Handler) load(c *gin.Context) (event.Event, bool) {
	ctx := c.Request.Context()
	e, err := h.Events.Load(ctx, c.Param("id"))
	if err != nil {
		httpx.Fail(c, err)
		return e, false
	}
	uid := principal.FromContext(ctx).UserID()
	if e.Visibility == event.Public || (uid != "" && uid == e.CreatedBy) {
		return e, true
	}
	for _, perm := range []string{PermReadPrivate, PermManageAll} {
		ok, err := allowed(h, c, perm, e)
		if err != nil {
			httpx.Fail(c, err)
			return e, false
		}
		if ok {
			return e, true
		}
	}
	httpx.Fail(c, problem.NotFound("event_not_found", "event not found"))
	return e, false
}

func allowed(h *Handler, c *gin.Context, perm string, e event.Event) (bool, error) {
	err := h.Authz.Check(c.Request.Context(), perm, e.ARN(), e.Parents()...)
	if p := problem.From(err); err != nil && (p.Status == http.StatusForbidden || p.Status == http.StatusUnauthorized) {
		return false, nil
	}
	return err == nil, err
}

func (h *Handler) get(c *gin.Context) {
	if e, ok := h.load(c); ok {
		c.JSON(http.StatusOK, e.View())
	}
}

func (h *Handler) update(c *gin.Context) {
	var p event.Patch
	if !httpx.BindJSON(c, &p) {
		return
	}
	e, ok := h.load(c)
	if !ok || !h.authorize(c, PermUpdate, e, true) {
		return
	}
	next, fields, err := h.Events.Apply(e, p)
	if err != nil {
		httpx.Fail(c, err)
		return
	}
	// Moving an event to another site or project requires creating it there.
	if (next.SiteID != e.SiteID || next.ProjectID != e.ProjectID) && !h.authorize(c, PermCreate, next, false) {
		return
	}
	if next, err = h.Events.Update(c.Request.Context(), next, fields); err != nil {
		httpx.Fail(c, err)
		return
	}
	c.JSON(http.StatusOK, next.View())
}

func (h *Handler) remove(c *gin.Context) {
	e, ok := h.load(c)
	if !ok || !h.authorize(c, PermDelete, e, true) {
		return
	}
	if err := h.Events.Delete(c.Request.Context(), e); err != nil {
		httpx.Fail(c, err)
		return
	}
	c.Status(http.StatusNoContent)
}

func (h *Handler) occurrences(c *gin.Context) {
	p, ok := params(c)
	if !ok {
		return
	}
	from, to, ok := h.window(c, MaxWindow)
	if !ok {
		return
	}
	f, ok := filter(c)
	if !ok {
		return
	}
	a, err := h.access(c.Request.Context())
	if err != nil {
		httpx.Fail(c, err)
		return
	}
	page, err := h.Events.Occurrences(c.Request.Context(), from, to, a, f, p)
	if err != nil {
		httpx.Fail(c, err)
		return
	}
	c.JSON(http.StatusOK, page)
}

package api

import (
	"net/http"

	"github.com/gin-gonic/gin"

	"github.com/Atelier-Epita/intranet/pkg/httpx"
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
		f.CreatedBy = principal.FromContext(c.Request.Context()).UserID() //nolint:forbidigo // narrows a list filtered by visibility
		if f.CreatedBy == "" {
			httpx.Fail(c, problem.Forbidden("a user account is required"))
			return f, false
		}
	}
	return f, true
}

func (h *Handler) list(c *gin.Context) {
	limit, after, ok := httpx.PageParams(c)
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
	items, err := h.Events.List(c.Request.Context(), a, f, after, limit+1)
	httpx.WritePage(c, items, err, limit, func(e event.Event) string { return e.ID })
}

func (h *Handler) create(c *gin.Context) {
	var d event.Details
	if !httpx.BindJSON(c, &d) {
		return
	}
	ctx := c.Request.Context()
	e, err := h.Events.Prepare(ctx, d)
	if err == nil {
		err = h.Authz.Check(ctx, PermCreate, e.ARN(), e.Parents()...)
	}
	if err == nil {
		e, err = h.Events.Create(ctx, e)
	}
	httpx.Write(c, http.StatusCreated, e.View(), err)
}

// load returns :id and the caller's view of it (redacted when only busy-visible); events the
// caller cannot see at all are not found.
func (h *Handler) load(c *gin.Context) (event.Event, event.Event, bool) {
	ctx := c.Request.Context()
	e, err := h.Events.Load(ctx, c.Param("id"))
	var a event.Access
	if err == nil && e.Visibility != event.Public {
		a, err = h.access(ctx)
	}
	if err != nil {
		httpx.Fail(c, err)
		return e, e, false
	}
	v, ok := a.View(e)
	if !ok {
		httpx.Fail(c, event.ErrNotFound)
	}
	return e, v, ok
}

func (h *Handler) get(c *gin.Context) {
	if _, v, ok := h.load(c); ok {
		c.JSON(http.StatusOK, v)
	}
}

func (h *Handler) update(c *gin.Context) {
	var p event.Patch
	if !httpx.BindJSON(c, &p) {
		return
	}
	if p.Version == nil {
		var ok bool
		if p.Version, ok = expectedVersion(c); !ok {
			return
		}
	}
	e, _, ok := h.load(c)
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
	next, err = h.Events.Update(c.Request.Context(), next, fields)
	httpx.Write(c, http.StatusOK, next.View(), err)
}

func (h *Handler) remove(c *gin.Context) {
	expected, ok := expectedVersion(c)
	if !ok {
		return
	}
	e, _, ok := h.load(c)
	if !ok || !h.authorize(c, PermDelete, e, true) {
		return
	}
	err := event.CheckVersion(e, expected)
	if err == nil {
		err = h.Events.Delete(c.Request.Context(), e)
	}
	httpx.NoContent(c, err)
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
	httpx.Write(c, http.StatusOK, page, err)
}

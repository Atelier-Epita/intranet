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
		f.CreatedBy = principal.FromContext(c.Request.Context()).UserID() //nolint:forbidigo // narrows a list filtered by visibility
		if f.CreatedBy == "" {
			httpx.Fail(c, problem.Forbidden("a user account is required"))
			return f, false
		}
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

// load returns :id and the caller's view of it (redacted when only busy-visible); events the
// caller cannot see at all are not found.
func (h *Handler) load(c *gin.Context) (event.Event, event.Event, bool) {
	ctx := c.Request.Context()
	e, err := h.Events.Load(ctx, c.Param("id"))
	if err != nil {
		httpx.Fail(c, err)
		return e, e, false
	}
	a := event.Access{}
	if e.Visibility != event.Public {
		if a, err = h.access(ctx); err != nil {
			httpx.Fail(c, err)
			return e, e, false
		}
	}
	v, ok := a.View(e)
	if !ok {
		httpx.Fail(c, problem.NotFound("event_not_found", "event not found"))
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
	if next, err = h.Events.Update(c.Request.Context(), next, fields); err != nil {
		httpx.Fail(c, err)
		return
	}
	c.JSON(http.StatusOK, next.View())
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
	if err := event.CheckVersion(e, expected); err != nil {
		httpx.Fail(c, err)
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

package api

import (
	"context"
	"net/http"
	"slices"

	"github.com/gin-gonic/gin"

	"github.com/Atelier-Epita/intranet/pkg/authzclient"
	"github.com/Atelier-Epita/intranet/pkg/httpx"
	"github.com/Atelier-Epita/intranet/pkg/problem"
	"github.com/Atelier-Epita/intranet/services/projects/internal/production"
	"github.com/Atelier-Epita/intranet/services/projects/internal/project"
)

// itemView is an item with its tasks, options, units and what the caller may do on it.
type itemView struct {
	production.Item
	Tasks        []production.Task `json:"tasks"`
	Options      []itemView        `json:"options"`
	Children     []itemView        `json:"children,omitempty"`
	Capabilities map[string]bool   `json:"capabilities"`
}

// itemPerms are the permissions reported as capabilities of items.
var itemPerms = map[string]string{
	"update": PermItemUpdate, "update_task": PermItemUpdateTask, "report_failure": PermItemReportFailure, "print": PermItemPrint,
}

func itemAllowed(sc authzclient.Scope, it production.Item) bool {
	return sc.All || slices.Contains(sc.Sites, it.SiteID) || slices.Contains(sc.Projects, it.ProjectID) || slices.Contains(sc.IDs, it.ID)
}

// itemViews decorates items of p with the caller's capabilities, from one scope lookup per permission.
func (h *Handler) itemViews(c *gin.Context, p project.Project, vs []production.View) ([]itemView, error) {
	ctx := c.Request.Context()
	scopes, owner := map[string]authzclient.Scope{}, p.IsOwner(uid(ctx))
	for name, perm := range itemPerms {
		if owner {
			scopes[name] = authzclient.Scope{All: true}
			continue
		}
		sc, err := h.Authz.Lookup(ctx, perm)
		if err != nil {
			return nil, err
		}
		scopes[name] = sc
	}
	var decorate func(vs []production.View) []itemView
	decorate = func(vs []production.View) []itemView {
		out := make([]itemView, len(vs))
		for i, v := range vs {
			out[i] = itemView{Item: v.Item, Tasks: v.Tasks, Options: decorate(v.Options), Children: decorate(v.Children), Capabilities: map[string]bool{}}
			for name, sc := range scopes {
				out[i].Capabilities[name] = v.Live() && itemAllowed(sc, v.Item)
			}
		}
		return out
	}
	return decorate(vs), nil
}

// sendDetail answers an item of p with its tasks, options and units.
func (h *Handler) sendDetail(c *gin.Context, status int, p project.Project, it production.Item, err error) {
	var v production.View
	if err == nil {
		v, err = h.Production.Detail(c.Request.Context(), it)
	}
	var vs []itemView
	if err == nil {
		vs, err = h.itemViews(c, p, []production.View{v})
	}
	if err != nil {
		httpx.Fail(c, err)
		return
	}
	c.JSON(status, vs[0])
}

// authorizeTarget returns the project of an item or task when the caller has perm on it. Without the
// permission to read it, the item is reported as not found.
func (h *Handler) authorizeTarget(ctx context.Context, perm string, v target) (project.Project, error) {
	missing := problem.NotFound("item_not_found", "production item not found")
	p, err := h.Projects.Load(ctx, v.Project())
	if err != nil {
		if problem.From(err).Status == http.StatusNotFound {
			err = missing
		}
		return p, err
	}
	if p.IsOwner(uid(ctx)) {
		return p, nil
	}
	if err := h.Authz.Check(ctx, PermItemRead, v.ARN(), v.Parents()...); err != nil {
		if authzclient.Denied(err) {
			err = missing
		}
		return p, err
	}
	if perm == PermItemRead {
		return p, nil
	}
	return p, h.Authz.Check(ctx, perm, v.ARN(), v.Parents()...)
}

func loaded[T target](h *Handler, c *gin.Context, perm string, v T, err error) (T, project.Project, bool) {
	var p project.Project
	if err == nil {
		p, err = h.authorizeTarget(c.Request.Context(), perm, v)
	}
	if err != nil {
		httpx.Fail(c, err)
	}
	return v, p, err == nil
}

func (h *Handler) loadItem(c *gin.Context, perm string) (production.Item, project.Project, bool) {
	it, err := h.Production.Item(c.Request.Context(), c.Param("id"))
	return loaded(h, c, perm, it, err)
}

func (h *Handler) loadTask(c *gin.Context, perm string) (production.Task, bool) {
	t, err := h.Production.Task(c.Request.Context(), c.Param("id"))
	t, _, ok := loaded(h, c, perm, t, err)
	return t, ok
}

type taskStatusInput struct {
	Status  string `json:"status" binding:"required,max=16"`
	Cascade bool   `json:"cascade"`
}

// registerItems mounts the items and tasks, addressed without their project (scanned codes).
func (h *Handler) registerItems(g *gin.RouterGroup) {
	g.GET("/items/by-code/:code", func(c *gin.Context) {
		it, err := h.Production.ByCode(c.Request.Context(), c.Param("code"))
		if it, p, ok := loaded(h, c, PermItemRead, it, err); ok {
			h.sendDetail(c, http.StatusOK, p, it, nil)
		}
	})
	g.GET("/items/:id", func(c *gin.Context) {
		if it, p, ok := h.loadItem(c, PermItemRead); ok {
			h.sendDetail(c, http.StatusOK, p, it, nil)
		}
	})
	g.PATCH("/items/:id", bind(func(c *gin.Context, in production.ItemPatch) {
		// Following the work needs update_task, anything else update; a patch doing both needs both.
		perms := []string{PermItemUpdate}
		if in.Status != nil {
			perms = append(perms, PermItemUpdateTask)
			if in.Notes == nil {
				perms = perms[1:]
			}
		}
		it, p, ok := h.loadItem(c, perms[0])
		if !ok {
			return
		}
		if len(perms) > 1 {
			if _, err := h.authorizeTarget(c.Request.Context(), perms[1], it); err != nil {
				httpx.Fail(c, err)
				return
			}
		}
		it, err := h.Production.UpdateItem(c.Request.Context(), it, in)
		h.sendDetail(c, http.StatusOK, p, it, err)
	}))
	g.POST("/items/:id/failure", bind(func(c *gin.Context, in production.FailureInput) {
		if it, p, ok := h.loadItem(c, PermItemReportFailure); ok {
			in.CanBuy = in.Rebuy && h.canEditWork(c.Request.Context(), p) == nil
			f, err := h.Production.ReportFailure(c.Request.Context(), p, it, in)
			httpx.Write(c, http.StatusCreated, f, err)
		}
	}))
	g.POST("/items/:id/ungroup", func(c *gin.Context) {
		if it, _, ok := h.loadItem(c, PermItemUpdate); ok {
			httpx.NoContent(c, h.Production.Ungroup(c.Request.Context(), it))
		}
	})
	g.POST("/items/:id/tasks", bind(func(c *gin.Context, in production.TaskInput) {
		if it, _, ok := h.loadItem(c, PermItemUpdateTask); ok {
			t, err := h.Production.AddTask(c.Request.Context(), it, in)
			httpx.Write(c, http.StatusCreated, t, err)
		}
	}))
	g.GET("/items/:id/history", func(c *gin.Context) {
		if it, _, ok := h.loadItem(c, PermItemRead); ok {
			evs, err := h.Production.History(c.Request.Context(), it)
			httpx.Write(c, http.StatusOK, listOf(evs), err)
		}
	})
	g.GET("/items/:id/label.svg", h.label)
	g.POST("/tasks/:id/status", bind(func(c *gin.Context, in taskStatusInput) {
		if t, ok := h.loadTask(c, PermItemUpdateTask); ok {
			ts, err := h.Production.SetStatus(c.Request.Context(), t, in.Status, in.Cascade)
			httpx.Write(c, http.StatusOK, listOf(ts), err)
		}
	}))
	g.PATCH("/tasks/:id", bind(func(c *gin.Context, in production.TaskPatch) {
		if t, ok := h.loadTask(c, PermItemUpdateTask); ok {
			t, err := h.Production.Update(c.Request.Context(), t, in)
			httpx.Write(c, http.StatusOK, t, err)
		}
	}))
}

func (h *Handler) label(c *gin.Context) {
	it, p, ok := h.loadItem(c, PermItemRead)
	if !ok {
		return
	}
	svg, err := h.Production.Label(c.Request.Context(), p, it, c.Query("template"))
	if err != nil {
		httpx.Fail(c, err)
		return
	}
	c.Header("Cache-Control", "private, no-store")
	c.Data(http.StatusOK, "image/svg+xml", svg)
}

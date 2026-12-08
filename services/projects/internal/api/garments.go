package api

import (
	"context"
	"net/http"
	"slices"

	"github.com/gin-gonic/gin"

	"github.com/Atelier-Epita/intranet/pkg/httpx"
	"github.com/Atelier-Epita/intranet/pkg/problem"
	"github.com/Atelier-Epita/intranet/services/projects/internal/order"
	"github.com/Atelier-Epita/intranet/services/projects/internal/project"
	"github.com/Atelier-Epita/intranet/services/projects/internal/store"
)

// actor identifies the member reporting work on an order.
func (h *Handler) actor(ctx context.Context, p project.Project) (order.Actor, error) {
	who := order.Actor{UserID: uid(ctx), Manager: h.canOrder(PermOrderManage)(ctx, p) == nil}
	if who.UserID == "" {
		return who, problem.Forbidden("a user account is required")
	}
	return who, nil
}

func byID(projects []project.Project) map[string]project.Project {
	out := map[string]project.Project{}
	for _, p := range projects {
		out[p.ID] = p
	}
	return out
}

// availableGarments lists what the caller may reserve across the orders in production.
func (h *Handler) availableGarments(c *gin.Context) {
	pg, after, ok := params(c)
	if !ok {
		return
	}
	ctx := c.Request.Context()
	f := order.GarmentFilter{Technique: c.Query("technique"), Query: c.Query("q")}
	if f.Technique != "" && !slices.Contains(order.Techniques, f.Technique) {
		httpx.Fail(c, problem.Validation(map[string]string{"technique": "oneof"}))
		return
	}
	running, err := h.visibleOrders(ctx, PermOrderProduce, project.StatusOngoing, "", maxRunning)
	if err != nil {
		httpx.Fail(c, err)
		return
	}
	projects := byID(running)
	if only := c.Query("project"); only != "" {
		p, found := projects[only]
		projects = map[string]project.Project{}
		if found {
			projects[only] = p
		}
	}
	out, err := h.Orders.Available(ctx, projects, f, after, pg.Limit+1)
	if err != nil {
		httpx.Fail(c, err)
		return
	}
	page(c, out, pg.Limit, func(g order.Garment) string { return g.ID })
}

type reservation struct {
	// Garment is null when the caller holds nothing.
	Garment *order.Garment `json:"garment"`
}

// held returns the garment reserved by userID and its order. A reservation left on an order that
// is deleted or no longer in production is released, so it never blocks its holder.
func (h *Handler) held(ctx context.Context, userID string) (*order.Item, project.Project, error) {
	var p project.Project
	if userID == "" {
		return nil, p, nil
	}
	it, found, err := h.Orders.Reserved(ctx, userID)
	if err != nil || !found {
		return nil, p, err
	}
	p, found, err = store.Get[project.Project](ctx, h.Orders.Store.Projects, store.ByID(it.ProjectID))
	switch {
	case err != nil:
		return nil, p, problem.Unavailable("project store unavailable").Wrap(err)
	case !found:
		return nil, p, nil
	case p.DeletedAt != nil || p.Status != project.StatusOngoing:
		return nil, p, h.Orders.Release(ctx, p, it.ID, order.Actor{UserID: userID})
	}
	return &it, p, nil
}

// reservation returns the garment held by the caller.
func (h *Handler) reservation(c *gin.Context) {
	ctx := c.Request.Context()
	it, p, err := h.held(ctx, uid(ctx))
	if err != nil {
		httpx.Fail(c, err)
		return
	}
	if it == nil {
		c.JSON(http.StatusOK, reservation{})
		return
	}
	g, err := h.Orders.Garment(ctx, p, it.ID)
	if err != nil {
		httpx.Fail(c, err)
		return
	}
	c.JSON(http.StatusOK, reservation{Garment: &g})
}

func (h *Handler) garment(c *gin.Context) {
	p, ok := h.loadFor(c, h.canOrder(PermOrderRead))
	if !ok {
		return
	}
	g, err := h.Orders.Garment(c.Request.Context(), p, c.Param("sub"))
	if err != nil {
		httpx.Fail(c, err)
		return
	}
	c.JSON(http.StatusOK, g)
}

func (h *Handler) reserve(c *gin.Context) {
	p, ok := h.loadFor(c, h.canOrder(PermOrderProduce))
	if !ok {
		return
	}
	ctx := c.Request.Context()
	who, err := h.actor(ctx, p)
	if err == nil {
		_, _, err = h.held(ctx, who.UserID)
	}
	if err == nil {
		_, err = h.Orders.Reserve(ctx, p, c.Param("sub"), who.UserID)
	}
	if err != nil {
		httpx.Fail(c, err)
		return
	}
	c.Status(http.StatusNoContent)
}

func (h *Handler) release(c *gin.Context) {
	p, ok := h.loadFor(c, h.canOrder(PermOrderProduce))
	if !ok {
		return
	}
	ctx := c.Request.Context()
	who, err := h.actor(ctx, p)
	if err == nil {
		err = h.Orders.Release(ctx, p, c.Param("sub"), who)
	}
	if err != nil {
		httpx.Fail(c, err)
		return
	}
	c.Status(http.StatusNoContent)
}

func (h *Handler) orderStats(c *gin.Context) {
	p, ok := h.loadFor(c, h.canOrder(PermOrderManage))
	if !ok {
		return
	}
	s, err := h.Orders.Stats(c.Request.Context(), p)
	if err != nil {
		httpx.Fail(c, err)
		return
	}
	c.JSON(http.StatusOK, s)
}

func (h *Handler) orderLog(c *gin.Context) {
	pg, before, ok := params(c)
	if !ok {
		return
	}
	p, ok := h.loadFor(c, h.canOrder(PermOrderManage))
	if !ok {
		return
	}
	events, err := h.Orders.Log(c.Request.Context(), p, before, pg.Limit+1)
	if err != nil {
		httpx.Fail(c, err)
		return
	}
	page(c, events, pg.Limit, func(e order.Event) string { return e.ID })
}

type techniqueStats struct {
	Techniques []order.TechniqueStats `json:"techniques"`
}

// techniqueStats gives the observed times across the orders the caller manages.
func (h *Handler) techniqueStats(c *gin.Context) {
	ctx := c.Request.Context()
	managed, err := h.visibleOrders(ctx, PermOrderManage, "", "", maxRunning)
	if err != nil {
		httpx.Fail(c, err)
		return
	}
	ids := make([]string, len(managed))
	for i, p := range managed {
		ids[i] = p.ID
	}
	rows, err := h.Orders.Techniques(ctx, ids)
	if err != nil {
		httpx.Fail(c, err)
		return
	}
	c.JSON(http.StatusOK, techniqueStats{Techniques: rows})
}

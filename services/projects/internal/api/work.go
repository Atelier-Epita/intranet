package api

import (
	"context"
	"net/http"
	"slices"

	"github.com/gin-gonic/gin"

	"github.com/Atelier-Epita/intranet/pkg/httpx"
	"github.com/Atelier-Epita/intranet/pkg/problem"
	"github.com/Atelier-Epita/intranet/services/projects/internal/project"
	"github.com/Atelier-Epita/intranet/services/projects/internal/work"
)

func (h *Handler) registerWork(g *gin.RouterGroup) {
	edit, update := h.canEditWork, h.can(PermUpdate)
	g.GET("/:id/needs", h.listNeeds)
	g.POST("/:id/needs", creation(h, edit, h.Work.CreateNeed))
	g.PATCH("/:id/needs/:sub", mutation(h, edit, http.StatusOK, h.Work.UpdateNeed))
	g.DELETE("/:id/needs/:sub", h.deleteSub(work.TypeNeed, edit))
	g.GET("/:id/products", list(h, h.Work.ListProducts, func(p work.Product) string { return p.ID }))
	g.POST("/:id/products", creation(h, edit, h.Work.CreateProduct))
	g.PATCH("/:id/products/:sub", mutation(h, edit, http.StatusOK, h.Work.UpdateProduct))
	g.DELETE("/:id/products/:sub", h.deleteSub(work.TypeProduct, edit))
	g.GET("/:id/costs", h.costs)
	g.GET("/:id/costs/entries", list(h, h.Work.ListCosts, func(e work.CostEntry) string { return e.ID }))
	g.POST("/:id/costs/entries", creation(h, update, h.Work.CreateCost))
	g.PATCH("/:id/costs/entries/:sub", mutation(h, update, http.StatusOK, h.Work.UpdateCost))
	g.DELETE("/:id/costs/entries/:sub", h.deleteSub(work.TypeCost, update))
}

// mutation binds a body of type B, loads the project for check and runs fn.
func mutation[B, T any](h *Handler, check checkFn, status int, fn func(ctx context.Context, p project.Project, sub string, b B) (T, error)) gin.HandlerFunc {
	return func(c *gin.Context) {
		var b B
		if !httpx.BindJSON(c, &b) {
			return
		}
		if p, ok := h.load(c, check); ok {
			out, err := fn(c.Request.Context(), p, c.Param("sub"), b)
			httpx.Write(c, status, out, err)
		}
	}
}

func creation[B, T any](h *Handler, check checkFn, fn func(ctx context.Context, p project.Project, b B) (T, error)) gin.HandlerFunc {
	return mutation(h, check, http.StatusCreated, func(ctx context.Context, p project.Project, _ string, b B) (T, error) {
		return fn(ctx, p, b)
	})
}

func (h *Handler) deleteSub(typ string, check checkFn) gin.HandlerFunc {
	return func(c *gin.Context) {
		if p, ok := h.load(c, check); ok {
			httpx.NoContent(c, h.Work.Delete(c.Request.Context(), typ, p, c.Param("sub")))
		}
	}
}

func list[T any](h *Handler, fn func(ctx context.Context, p project.Project, after string, limit int) ([]T, error), id func(T) string) gin.HandlerFunc {
	return func(c *gin.Context) {
		limit, after, ok := httpx.PageParams(c)
		if !ok {
			return
		}
		if p, ok := h.load(c, nil); ok {
			items, err := fn(c.Request.Context(), p, after, limit+1)
			httpx.WritePage(c, items, err, limit, id)
		}
	}
}

type needQuery struct {
	Status string `form:"status" binding:"max=32"`
	Kind   string `form:"kind" binding:"max=32"`
}

func (h *Handler) listNeeds(c *gin.Context) {
	limit, after, ok := httpx.PageParams(c)
	var q needQuery
	if !ok || !httpx.BindQuery(c, &q) {
		return
	}
	fields := map[string]string{}
	if q.Status != "" && !slices.Contains(work.NeedStatuses, q.Status) {
		fields["status"] = "oneof"
	}
	if q.Kind != "" && !slices.Contains(work.NeedKinds, q.Kind) {
		fields["kind"] = "oneof"
	}
	if len(fields) > 0 {
		httpx.Fail(c, problem.Validation(fields))
		return
	}
	if p, ok := h.load(c, nil); ok {
		items, err := h.Work.ListNeeds(c.Request.Context(), p, work.NeedFilter{Status: q.Status, Kind: q.Kind}, after, limit+1)
		httpx.WritePage(c, items, err, limit, func(n work.Need) string { return n.ID })
	}
}

func (h *Handler) costs(c *gin.Context) {
	if p, ok := h.load(c, nil); ok {
		s, err := h.Work.Costs(c.Request.Context(), p)
		httpx.Write(c, http.StatusOK, s, err)
	}
}

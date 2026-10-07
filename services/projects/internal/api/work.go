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
	g.GET("/:id/needs", h.listNeeds)
	g.POST("/:id/needs", h.createNeed)
	g.PATCH("/:id/needs/:sub", h.updateNeed)
	g.DELETE("/:id/needs/:sub", h.deleteSub(work.TypeNeed, h.canEditWork))
	g.GET("/:id/products", h.listProducts)
	g.POST("/:id/products", h.createProduct)
	g.PATCH("/:id/products/:sub", h.updateProduct)
	g.DELETE("/:id/products/:sub", h.deleteSub(work.TypeProduct, h.canEditWork))
	g.GET("/:id/costs", h.costs)
	g.GET("/:id/costs/entries", h.listCosts)
	g.POST("/:id/costs/entries", h.createCost)
	g.PATCH("/:id/costs/entries/:sub", h.updateCost)
	g.DELETE("/:id/costs/entries/:sub", h.deleteSub(work.TypeCost, h.can(PermUpdate)))
}

type checkFn = func(context.Context, project.Project) error

// mutation binds a body of type B, loads the project for check and runs fn.
func mutation[B, T any](h *Handler, check checkFn, status int, fn func(ctx context.Context, p project.Project, sub string, b B) (T, error)) gin.HandlerFunc {
	return func(c *gin.Context) {
		var b B
		if !httpx.BindJSON(c, &b) {
			return
		}
		p, ok := h.loadFor(c, check)
		if !ok {
			return
		}
		out, err := fn(c.Request.Context(), p, c.Param("sub"), b)
		if err != nil {
			httpx.Fail(c, err)
			return
		}
		c.JSON(status, out)
	}
}

func (h *Handler) createNeed(c *gin.Context) {
	mutation(h, h.canEditWork, http.StatusCreated, func(ctx context.Context, p project.Project, _ string, b work.NeedPatch) (work.Need, error) {
		return h.Work.CreateNeed(ctx, p, b)
	})(c)
}

func (h *Handler) updateNeed(c *gin.Context) {
	mutation(h, h.canEditWork, http.StatusOK, h.Work.UpdateNeed)(c)
}

func (h *Handler) createProduct(c *gin.Context) {
	mutation(h, h.canEditWork, http.StatusCreated, func(ctx context.Context, p project.Project, _ string, b work.ProductPatch) (work.Product, error) {
		return h.Work.CreateProduct(ctx, p, b)
	})(c)
}

func (h *Handler) updateProduct(c *gin.Context) {
	mutation(h, h.canEditWork, http.StatusOK, h.Work.UpdateProduct)(c)
}

func (h *Handler) createCost(c *gin.Context) {
	mutation(h, h.can(PermUpdate), http.StatusCreated, func(ctx context.Context, p project.Project, _ string, b work.CostPatch) (work.CostEntry, error) {
		return h.Work.CreateCost(ctx, p, b)
	})(c)
}

func (h *Handler) updateCost(c *gin.Context) {
	mutation(h, h.can(PermUpdate), http.StatusOK, h.Work.UpdateCost)(c)
}

func (h *Handler) deleteSub(typ string, check checkFn) gin.HandlerFunc {
	return func(c *gin.Context) {
		p, ok := h.loadFor(c, check)
		if !ok {
			return
		}
		if err := h.Work.Delete(c.Request.Context(), typ, p, c.Param("sub")); err != nil {
			httpx.Fail(c, err)
			return
		}
		c.Status(http.StatusNoContent)
	}
}

type needQuery struct {
	Status string `form:"status" binding:"max=32"`
	Kind   string `form:"kind" binding:"max=32"`
}

func (h *Handler) listNeeds(c *gin.Context) {
	pg, after, ok := params(c)
	if !ok {
		return
	}
	var q needQuery
	if !httpx.BindQuery(c, &q) {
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
	p, ok := h.load(c)
	if !ok {
		return
	}
	items, err := h.Work.ListNeeds(c.Request.Context(), p, work.NeedFilter{Status: q.Status, Kind: q.Kind}, after, pg.Limit+1)
	if err != nil {
		httpx.Fail(c, err)
		return
	}
	page(c, items, pg.Limit, func(n work.Need) string { return n.ID })
}

func (h *Handler) listProducts(c *gin.Context) {
	pg, after, ok := params(c)
	if !ok {
		return
	}
	p, ok := h.load(c)
	if !ok {
		return
	}
	items, err := h.Work.ListProducts(c.Request.Context(), p, after, pg.Limit+1)
	if err != nil {
		httpx.Fail(c, err)
		return
	}
	page(c, items, pg.Limit, func(n work.Product) string { return n.ID })
}

func (h *Handler) listCosts(c *gin.Context) {
	pg, after, ok := params(c)
	if !ok {
		return
	}
	p, ok := h.load(c)
	if !ok {
		return
	}
	items, err := h.Work.ListCosts(c.Request.Context(), p, after, pg.Limit+1)
	if err != nil {
		httpx.Fail(c, err)
		return
	}
	page(c, items, pg.Limit, func(n work.CostEntry) string { return n.ID })
}

func (h *Handler) costs(c *gin.Context) {
	p, ok := h.load(c)
	if !ok {
		return
	}
	s, err := h.Work.Costs(c.Request.Context(), p)
	if err != nil {
		httpx.Fail(c, err)
		return
	}
	c.JSON(http.StatusOK, s)
}

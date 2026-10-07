package api

import (
	"context"
	"net/http"

	"github.com/gin-gonic/gin"

	"github.com/Atelier-Epita/intranet/pkg/authzclient"
	"github.com/Atelier-Epita/intranet/pkg/httpx"
	"github.com/Atelier-Epita/intranet/pkg/problem"
	"github.com/Atelier-Epita/intranet/services/finance/internal/access"
	"github.com/Atelier-Epita/intranet/services/finance/internal/budget"
)

var errBudgetNotFound = problem.NotFound("budget_not_found", "budget not found")

func (h *Handler) registerBudgets(g *gin.RouterGroup) {
	g.GET("", h.listBudgets)
	g.POST("", func(c *gin.Context) {
		var in budget.Input
		if !httpx.BindJSON(c, &in) {
			return
		}
		ctx := c.Request.Context()
		b, err := h.Budgets.Prepare(ctx, in)
		if err == nil {
			err = h.authz(ctx).Check(ctx, access.BudgetManage, b.ARN(), b.Parents()...)
		}
		if err == nil {
			b, err = h.Budgets.Create(ctx, b)
		}
		sendDoc(h, c, http.StatusCreated, b, err, budgetCaps)
	})
	g.GET("/:id", func(c *gin.Context) {
		if b, ok := h.budget(c, false); ok {
			sendDoc(h, c, http.StatusOK, b, nil, budgetCaps)
		}
	})
	g.PATCH("/:id", func(c *gin.Context) {
		var in budget.Input
		if !httpx.BindJSON(c, &in) {
			return
		}
		if b, ok := h.budget(c, true); ok {
			b, err := h.Budgets.Update(c.Request.Context(), b, in)
			sendDoc(h, c, http.StatusOK, b, err, budgetCaps)
		}
	})
	g.DELETE("/:id", func(c *gin.Context) {
		if b, ok := h.budget(c, true); ok {
			if err := h.Budgets.Delete(c.Request.Context(), b); err != nil {
				httpx.Fail(c, err)
				return
			}
			c.Status(http.StatusNoContent)
		}
	})
}

// canReadBudget allows finance.budget.manage holders and, for project budgets, the holders of
// finance.purchase.read on the project (checked on a purchase of the project).
func (h *Handler) canReadBudget(ctx context.Context, b budget.Budget) error {
	return either(func() error { return h.authz(ctx).Check(ctx, access.BudgetManage, b.ARN(), b.Parents()...) }, func() error {
		if b.ProjectID == "" {
			return errBudgetNotFound
		}
		return h.authz(ctx).Check(ctx, access.PurchaseRead, access.ARN(access.TypePurchase, b.SiteID, b.ID), b.Parents()...)
	})
}

func (h *Handler) budget(c *gin.Context, manage bool) (budget.Budget, bool) {
	ctx := c.Request.Context()
	b, err := h.Budgets.Load(ctx, c.Param("id"))
	if err == nil {
		err = hidden(h.canReadBudget(ctx, b), errBudgetNotFound)
	}
	if err == nil && manage {
		err = h.authz(ctx).Check(ctx, access.BudgetManage, b.ARN(), b.Parents()...)
	}
	if err != nil {
		httpx.Fail(c, err)
		return b, false
	}
	return b, true
}

func (h *Handler) listBudgets(c *gin.Context) {
	p, after, ok := params(c)
	var q struct {
		Site    string `form:"site" binding:"max=64"`
		Project string `form:"project" binding:"max=32"`
		Year    int    `form:"year" binding:"omitempty,min=2000,max=2200"`
	}
	if !ok || !httpx.BindQuery(c, &q) {
		return
	}
	ctx := c.Request.Context()
	manage, err := h.Authz.Lookup(ctx, access.BudgetManage)
	var read authzclient.Scope
	if err == nil {
		read, err = h.Authz.Lookup(ctx, access.PurchaseRead)
	}
	if err != nil {
		httpx.Fail(c, err)
		return
	}
	scope := authzclient.Scope{All: manage.All, Sites: manage.Sites, IDs: manage.IDs,
		Projects: append(append([]string{}, manage.Projects...), read.Projects...)}
	items, err := h.Budgets.List(ctx, budget.Filter{Scope: scope, Site: q.Site, Project: q.Project, Year: q.Year}, after, p.Limit+1)
	if err != nil {
		httpx.Fail(c, err)
		return
	}
	sendPage(h, c, items, p.Limit, func(b budget.Budget) string { return b.ID }, budgetCaps)
}

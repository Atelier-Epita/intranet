package api

import (
	"context"
	"net/http"
	"time"

	"github.com/gin-gonic/gin"

	"github.com/Atelier-Epita/intranet/pkg/authzclient"
	"github.com/Atelier-Epita/intranet/pkg/httpx"
	"github.com/Atelier-Epita/intranet/pkg/problem"
	"github.com/Atelier-Epita/intranet/services/finance/internal/access"
	"github.com/Atelier-Epita/intranet/services/finance/internal/budget"
	"github.com/Atelier-Epita/intranet/services/finance/internal/expense"
	"github.com/Atelier-Epita/intranet/services/finance/internal/purchase"
)

func (h *Handler) budgets() docs[budget.Budget] {
	return docs[budget.Budget]{h: h, load: h.Budgets.Load, read: h.canReadBudget,
		notFound: problem.NotFound("budget_not_found", "budget not found"), caps: budgetCaps}
}

func (h *Handler) registerBudgets(g *gin.RouterGroup) {
	d, manage := h.budgets(), can[budget.Budget](h, access.BudgetManage)
	g.GET("", h.listBudgets)
	g.POST("", create(d, manage, h.Budgets.Prepare,
		func(ctx context.Context, b budget.Budget, _ budget.Input) (budget.Budget, error) {
			return h.Budgets.Create(ctx, b)
		}))
	g.GET("/:id", d.get)
	g.PATCH("/:id", change(d, http.StatusOK, required, manage, h.Budgets.Update))
	g.DELETE("/:id", d.remove(manage, h.Budgets.Delete))
}

// canReadBudget allows finance.budget.manage holders and, for project budgets, the holders of
// finance.purchase.read on the project (checked on a purchase of the project).
func (h *Handler) canReadBudget(ctx context.Context, b budget.Budget) error {
	err := can[budget.Budget](h, access.BudgetManage)(ctx, b)
	if err == nil || !authzclient.Denied(err) || b.ProjectID == "" {
		return err
	}
	return h.authz(ctx).Check(ctx, access.PurchaseRead, access.ARN(access.TypePurchase, b.SiteID, b.ID), b.Parents()...)
}

// charge is what a purchase or an expense claim charges to a budget; year is its fiscal year.
type charge struct {
	budget, site, project string
	year                  int
}

func (h *Handler) purchaseCharge(ctx context.Context, p purchase.Purchase) charge {
	return charge{p.BudgetID, p.SiteID, p.ProjectID, h.Budgets.YearOf(ctx, p.CreatedAt)}
}

func (h *Handler) expenseCharge(ctx context.Context, e expense.Expense) charge {
	date, _ := time.Parse(time.DateOnly, e.Date) // checked with the other fields
	return charge{e.BudgetID, e.SiteID, e.ProjectID, h.Budgets.YearOf(ctx, date)}
}

// mayCharge checks the budget of a document: one the caller may read, of the same site and fiscal year, and of
// the same project or of none. before is the charge of the stored document, accepted unchanged.
func (h *Handler) mayCharge(ctx context.Context, now, before charge) error {
	if now.budget == "" || now == before {
		return nil
	}
	b, err := h.Budgets.Load(ctx, now.budget)
	if err == nil {
		err = h.canReadBudget(ctx, b)
	}
	switch {
	case err != nil && !authzclient.Denied(err) && problem.From(err).Status != http.StatusNotFound:
		return err
	case err != nil || b.SiteID != now.site || b.FiscalYear != now.year || b.ProjectID != "" && b.ProjectID != now.project:
		return problem.Validation(map[string]string{"budget_id": "invalid"})
	}
	return nil
}

// budgetScope is the scope of the budgets the caller may read, see canReadBudget.
func (h *Handler) budgetScope(ctx context.Context) (authzclient.Scope, error) {
	manage, err := h.Authz.Lookup(ctx, access.BudgetManage)
	if err != nil {
		return manage, err
	}
	read, err := h.Authz.Lookup(ctx, access.PurchaseRead)
	return manage.Union(authzclient.Scope{Projects: read.Projects}), err
}

func (h *Handler) listBudgets(c *gin.Context) {
	limit, after, order, ok := httpx.SortParams(c, budget.Sorts)
	var q struct {
		Site    string `form:"site" binding:"max=64"`
		Project string `form:"project" binding:"max=32"`
		Year    int    `form:"year" binding:"omitempty,min=2000,max=2200"`
	}
	if !ok || !httpx.BindQuery(c, &q) {
		return
	}
	ctx := c.Request.Context()
	scope, err := h.budgetScope(ctx)
	if err != nil {
		httpx.Fail(c, err)
		return
	}
	items, err := h.Budgets.List(ctx, budget.Filter{Order: order, Scope: scope, Site: q.Site, Project: q.Project, Year: q.Year}, after, limit+1)
	h.budgets().sendPage(c, items, err, limit, order)
}

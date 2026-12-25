package api

import (
	"context"
	"net/http"

	"github.com/gin-gonic/gin"

	"github.com/Atelier-Epita/intranet/pkg/httpx"
	"github.com/Atelier-Epita/intranet/pkg/principal"
	"github.com/Atelier-Epita/intranet/pkg/problem"
	"github.com/Atelier-Epita/intranet/services/finance/internal/access"
	"github.com/Atelier-Epita/intranet/services/finance/internal/expense"
)

func (h *Handler) expenses() docs[expense.Expense] {
	return docs[expense.Expense]{h: h, load: h.Expenses.Load, read: h.canReadExpense,
		notFound: problem.NotFound("expense_not_found", "expense claim not found"), caps: expenseCaps}
}

func (h *Handler) registerExpenses(g *gin.RouterGroup) {
	d, submit := h.expenses(), can[expense.Expense](h, access.ExpenseSubmit)
	g.GET("", h.listExpenses)
	g.POST("", create(d, submit, h.Expenses.Prepare,
		func(ctx context.Context, e expense.Expense, _ expense.Input) (expense.Expense, error) {
			if err := h.mayCharge(ctx, h.expenseCharge(ctx, e), charge{}); err != nil {
				return e, err
			}
			return h.Expenses.Create(ctx, e)
		}))
	g.GET("/:id", d.get)
	g.PATCH("/:id", change(d, http.StatusOK, required, h.requester, func(ctx context.Context, e expense.Expense, in expense.Input) (expense.Expense, error) {
		moved := e
		moved.ProjectID = in.ProjectID
		if err := move(ctx, submit, moved, e.ProjectID, in.ProjectID); err != nil {
			return e, err
		}
		moved.BudgetID, moved.Date = in.BudgetID, in.Date
		if err := h.mayCharge(ctx, h.expenseCharge(ctx, moved), h.expenseCharge(ctx, e)); err != nil {
			return e, err
		}
		return h.Expenses.Update(ctx, e, in)
	}))
	g.DELETE("/:id", d.remove(h.requester, h.Expenses.Delete))
	g.POST("/:id/submit", d.act(func(ctx context.Context, e expense.Expense) error {
		if err := h.requester(ctx, e); err != nil {
			return err
		}
		return submit(ctx, e)
	}, h.Expenses.Submit))
	decide := func(approve bool) gin.HandlerFunc {
		return change(d, http.StatusOK, required, h.expenseApprover, func(ctx context.Context, e expense.Expense, in decision) (expense.Expense, error) {
			if err := reviewed(in.Version, e.Version); err != nil {
				return e, err
			}
			return h.Expenses.Decide(ctx, e, approve, in.Comment)
		})
	}
	g.POST("/:id/approve", decide(true))
	g.POST("/:id/refuse", decide(false))
}

func (h *Handler) ownsExpense(ctx context.Context, e expense.Expense) bool {
	return h.owns(ctx, e.RequesterID, access.ExpenseSubmit, e)
}

func (h *Handler) requester(ctx context.Context, e expense.Expense) error {
	if !h.ownsExpense(ctx, e) {
		return problem.Forbidden("only the requester can change an expense claim")
	}
	return nil
}

// canReadExpense allows the requester and finance.expense.approve holders.
func (h *Handler) canReadExpense(ctx context.Context, e expense.Expense) error {
	if h.ownsExpense(ctx, e) {
		return nil
	}
	return can[expense.Expense](h, access.ExpenseApprove)(ctx, e)
}

// expenseApprover holds finance.expense.approve and is not the requester (no self-approval).
func (h *Handler) expenseApprover(ctx context.Context, e expense.Expense) error {
	if e.RequesterID == principal.FromContext(ctx).UserID() { //nolint:forbidigo // refuses self-approval, keys included
		return problem.Forbidden("an expense claim cannot be approved by its requester").WithCode("self_approval")
	}
	return can[expense.Expense](h, access.ExpenseApprove)(ctx, e)
}

func (h *Handler) listExpenses(c *gin.Context) {
	limit, after, order, ok := httpx.SortParams(c, expense.Sorts)
	var q workflowQuery
	if !ok || !httpx.BindQuery(c, &q) {
		return
	}
	ctx := c.Request.Context()
	user, scope, err := h.requests(ctx, q.Mine, access.ExpenseApprove)
	if err != nil {
		httpx.Fail(c, err)
		return
	}
	items, err := h.Expenses.List(ctx, expense.Filter{Order: order, Scope: scope, UserID: user, Mine: q.Mine, Site: q.Site, Project: q.Project,
		Status: q.Status, Budget: q.Budget}, after, limit+1)
	h.expenses().sendPage(c, items, err, limit, order)
}

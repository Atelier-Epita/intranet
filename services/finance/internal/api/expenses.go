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

// errNoSession rejects ?mine=true for API keys and services.
var errNoSession = problem.Forbidden("a user session is required")

var errNotRequester = problem.Forbidden("only the requester can change an expense claim")

func (h *Handler) registerExpenses(g *gin.RouterGroup) {
	g.GET("", h.listExpenses)
	g.POST("", h.createExpense)
	g.GET("/:id", func(c *gin.Context) {
		if e, ok := h.expense(c, nil); ok {
			sendDoc(h, c, http.StatusOK, e, nil, expenseCaps)
		}
	})
	g.PATCH("/:id", func(c *gin.Context) {
		var in expense.Input
		if !httpx.BindJSON(c, &in) {
			return
		}
		if e, ok := h.expense(c, h.requester); ok {
			e, err := h.Expenses.Update(c.Request.Context(), e, in)
			sendDoc(h, c, http.StatusOK, e, err, expenseCaps)
		}
	})
	g.DELETE("/:id", func(c *gin.Context) {
		if e, ok := h.expense(c, h.requester); ok {
			if err := h.Expenses.Delete(c.Request.Context(), e); err != nil {
				httpx.Fail(c, err)
				return
			}
			c.Status(http.StatusNoContent)
		}
	})
	g.POST("/:id/submit", func(c *gin.Context) {
		if e, ok := h.expense(c, h.submitter); ok {
			e, err := h.Expenses.Submit(c.Request.Context(), e)
			sendDoc(h, c, http.StatusOK, e, err, expenseCaps)
		}
	})
	decide := func(approve bool) gin.HandlerFunc {
		return func(c *gin.Context) {
			var d struct {
				Comment string `json:"comment" binding:"max=1000"`
			}
			if c.Request.ContentLength > 0 && !httpx.BindJSON(c, &d) {
				return
			}
			if e, ok := h.expense(c, h.expenseApprover); ok {
				e, err := h.Expenses.Decide(c.Request.Context(), e, approve, d.Comment)
				sendDoc(h, c, http.StatusOK, e, err, expenseCaps)
			}
		}
	}
	g.POST("/:id/approve", decide(true))
	g.POST("/:id/refuse", decide(false))
}

func (h *Handler) ownsExpense(ctx context.Context, e expense.Expense) bool {
	return h.owns(ctx, e.RequesterID, access.ExpenseSubmit, e.ARN(), e.Parents()...)
}

func (h *Handler) requester(ctx context.Context, e expense.Expense) error {
	if !h.ownsExpense(ctx, e) {
		return errNotRequester
	}
	return nil
}

// submitter is the requester holding finance.expense.submit on the claim site.
func (h *Handler) submitter(ctx context.Context, e expense.Expense) error {
	if err := h.requester(ctx, e); err != nil {
		return err
	}
	return h.authz(ctx).Check(ctx, access.ExpenseSubmit, e.ARN(), e.Parents()...)
}

// expenseApprover holds finance.expense.approve and is not the requester (no self-approval).
func (h *Handler) expenseApprover(ctx context.Context, e expense.Expense) error {
	if e.RequesterID == principal.FromContext(ctx).UserID() { //nolint:forbidigo // refuses self-approval, keys included
		return problem.Forbidden("an expense claim cannot be approved by its requester").WithCode("self_approval")
	}
	return h.authz(ctx).Check(ctx, access.ExpenseApprove, e.ARN(), e.Parents()...)
}

// expense loads the claim of the path for its requester or an approver, then applies check.
func (h *Handler) expense(c *gin.Context, check func(context.Context, expense.Expense) error) (expense.Expense, bool) {
	ctx := c.Request.Context()
	e, err := h.Expenses.Load(ctx, c.Param("id"))
	if err == nil && !h.ownsExpense(ctx, e) {
		err = hidden(h.authz(ctx).Check(ctx, access.ExpenseApprove, e.ARN(), e.Parents()...), errExpenseNotFound)
	}
	if err == nil && check != nil {
		err = check(ctx, e)
	}
	if err != nil {
		httpx.Fail(c, err)
		return e, false
	}
	return e, true
}

func (h *Handler) listExpenses(c *gin.Context) {
	p, after, ok := params(c)
	var q workflowQuery
	if !ok || !httpx.BindQuery(c, &q) {
		return
	}
	ctx := c.Request.Context()
	f := expense.Filter{UserID: session(ctx), Mine: q.Mine, Site: q.Site, Project: q.Project, Status: q.Status, Budget: q.Budget}
	if q.Mine && f.UserID == "" {
		httpx.Fail(c, errNoSession)
		return
	}
	if !q.Mine {
		scope, err := h.Authz.Lookup(ctx, access.ExpenseApprove)
		if err != nil {
			httpx.Fail(c, err)
			return
		}
		f.Scope = scope
	}
	items, err := h.Expenses.List(ctx, f, after, p.Limit+1)
	if err != nil {
		httpx.Fail(c, err)
		return
	}
	sendPage(h, c, items, p.Limit, func(e expense.Expense) string { return e.ID }, expenseCaps)
}

func (h *Handler) createExpense(c *gin.Context) {
	var in expense.Input
	if !httpx.BindJSON(c, &in) {
		return
	}
	ctx := c.Request.Context()
	e, err := h.Expenses.Prepare(ctx, in)
	if err == nil {
		err = h.authz(ctx).Check(ctx, access.ExpenseSubmit, e.ARN(), e.Parents()...)
	}
	if err == nil {
		e, err = h.Expenses.Create(ctx, e)
	}
	sendDoc(h, c, http.StatusCreated, e, err, expenseCaps)
}

package api

import (
	"cmp"
	"context"
	"net/http"

	"github.com/gin-gonic/gin"

	"github.com/Atelier-Epita/intranet/pkg/authzclient"
	"github.com/Atelier-Epita/intranet/pkg/httpx"
	"github.com/Atelier-Epita/intranet/pkg/principal"
	"github.com/Atelier-Epita/intranet/services/finance/internal/access"
	"github.com/Atelier-Epita/intranet/services/finance/internal/budget"
	"github.com/Atelier-Epita/intranet/services/finance/internal/summary"
)

// Approvals counts the documents awaiting the caller's decision (nil: not an approver).
type Approvals struct {
	Purchases *int64 `json:"purchases,omitempty"`
	Expenses  *int64 `json:"expenses,omitempty"`
}

// BudgetFigures lists the most consumed budgets of the current fiscal year.
type BudgetFigures struct {
	FiscalYear int             `json:"fiscal_year"`
	Items      []budget.Budget `json:"items"`
}

// Summary holds the dashboard figures; sections the caller may not see are omitted.
type Summary struct {
	Unpaid    *summary.Unpaid `json:"unpaid,omitempty"`
	Approvals *Approvals      `json:"approvals,omitempty"`
	Budgets   *BudgetFigures  `json:"budgets,omitempty"`
}

// section computes a part of the dashboard within the Lookup scope of a permission; it is left out
// when the scope is empty.
type section struct {
	perm string
	fill func(scope authzclient.Scope) error
}

// fill computes sections in order, stopping at the first failure.
func (h *Handler) fill(ctx context.Context, sections ...section) error {
	for _, s := range sections {
		scope, err := h.Authz.Lookup(ctx, s.perm)
		if err == nil && !scope.Empty() {
			err = s.fill(scope)
		}
		if err != nil {
			return err
		}
	}
	return nil
}

// summary serves GET /v1/finance/summary: every section is filtered by the caller's Lookup scope
// (unpaid: finance.invoice.read; approvals: finance.purchase.approve, finance.expense.approve,
// own requests and claims excluded; budgets: finance.budget.manage or finance.purchase.read on projects).
func (h *Handler) summary(c *gin.Context) {
	q := struct {
		Site string `form:"site" binding:"max=64"`
		Top  int    `form:"top" binding:"omitempty,min=1,max=20"`
	}{}
	if !httpx.BindQuery(c, &q) {
		return
	}
	ctx := c.Request.Context()
	sum := &summary.Service{Store: h.Store}
	var out Summary
	var pending Approvals
	err := h.fill(ctx, section{access.InvoiceRead, func(s authzclient.Scope) error {
		u, err := sum.Unpaid(ctx, s, q.Site, h.Invoices.Today())
		out.Unpaid = &u
		return err
	}}, section{access.PurchaseApprove, func(s authzclient.Scope) error {
		n, err := sum.PendingPurchases(ctx, s, q.Site, principal.FromContext(ctx).UserID()) //nolint:forbidigo // excludes own requests
		pending.Purchases = &n
		return err
	}}, section{access.ExpenseApprove, func(s authzclient.Scope) error {
		own := principal.FromContext(ctx).UserID() //nolint:forbidigo // excludes own claims
		n, err := sum.PendingExpenses(ctx, s, q.Site, own)
		pending.Expenses = &n
		return err
	}})
	if err != nil {
		httpx.Fail(c, err)
		return
	}
	if pending != (Approvals{}) {
		out.Approvals = &pending
	}
	scope, err := h.budgetScope(ctx)
	if err == nil && !scope.Empty() {
		year := h.Budgets.CurrentYear(ctx)
		var items []budget.Budget
		items, err = h.Budgets.Top(ctx, budget.Filter{Scope: scope, Site: q.Site, Year: year}, cmp.Or(q.Top, 5))
		withCaps(h, ctx, items, budgetCaps)
		out.Budgets = &BudgetFigures{FiscalYear: year, Items: items}
	}
	httpx.Write(c, http.StatusOK, out, err)
}

package api

import (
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

type summaryQuery struct {
	Site string `form:"site" binding:"max=64"`
	Top  int    `form:"top" binding:"omitempty,min=1,max=20"`
}

// summary serves GET /v1/finance/summary: every section is filtered by the caller's Lookup scope
// (unpaid: finance.invoice.read; approvals: finance.purchase.approve, finance.expense.approve,
// own claims excluded; budgets: finance.budget.manage or finance.purchase.read on projects).
func (h *Handler) summary(c *gin.Context) {
	var q summaryQuery
	if !httpx.BindQuery(c, &q) {
		return
	}
	if q.Top == 0 {
		q.Top = 5
	}
	ctx := c.Request.Context()
	scopes := map[string]authzclient.Scope{}
	for _, perm := range []string{access.InvoiceRead, access.PurchaseApprove, access.ExpenseApprove, access.BudgetManage, access.PurchaseRead} {
		s, err := h.Authz.Lookup(ctx, perm)
		if err != nil {
			httpx.Fail(c, err)
			return
		}
		scopes[perm] = s
	}
	sum := &summary.Service{Store: h.Store}
	out := Summary{}
	if s := scopes[access.InvoiceRead]; !s.Empty() {
		u, err := sum.Unpaid(ctx, s, q.Site, h.Invoices.Today())
		if err != nil {
			httpx.Fail(c, err)
			return
		}
		out.Unpaid = &u
	}
	ap := &Approvals{}
	if s := scopes[access.PurchaseApprove]; !s.Empty() {
		n, err := sum.PendingPurchases(ctx, s, q.Site)
		if err != nil {
			httpx.Fail(c, err)
			return
		}
		ap.Purchases = &n
	}
	if s := scopes[access.ExpenseApprove]; !s.Empty() {
		own := principal.FromContext(ctx).UserID() //nolint:forbidigo // excludes own claims
		n, err := sum.PendingExpenses(ctx, s, q.Site, own)
		if err != nil {
			httpx.Fail(c, err)
			return
		}
		ap.Expenses = &n
	}
	if ap.Purchases != nil || ap.Expenses != nil {
		out.Approvals = ap
	}
	manage, read := scopes[access.BudgetManage], scopes[access.PurchaseRead]
	scope := authzclient.Scope{All: manage.All, Sites: manage.Sites, IDs: manage.IDs,
		Projects: append(append([]string{}, manage.Projects...), read.Projects...)}
	if !scope.Empty() {
		year := h.Budgets.CurrentYear(ctx)
		items, err := h.Budgets.Top(ctx, budget.Filter{Scope: scope, Site: q.Site, Year: year}, q.Top)
		if err != nil {
			httpx.Fail(c, err)
			return
		}
		withCaps(h, ctx, items, budgetCaps)
		out.Budgets = &BudgetFigures{FiscalYear: year, Items: items}
	}
	c.JSON(http.StatusOK, out)
}

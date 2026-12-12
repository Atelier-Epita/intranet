package api

import (
	"net/http"

	"github.com/gin-gonic/gin"

	"github.com/Atelier-Epita/intranet/pkg/httpx"
	"github.com/Atelier-Epita/intranet/services/finance/internal/access"
	"github.com/Atelier-Epita/intranet/services/finance/internal/summary"
)

// Charts holds the dashboard chart series; sections the caller may not see are omitted.
type Charts struct {
	Cashflow []summary.MonthFlow     `json:"cashflow,omitempty"`
	Aging    []summary.AgingBucket   `json:"aging,omitempty"`
	Spending []summary.CategorySpend `json:"spending,omitempty"`
}

type chartsQuery struct {
	Site   string `form:"site" binding:"max=64"`
	Months int    `form:"months" binding:"omitempty,min=1,max=36"`
}

// charts serves GET /v1/finance/summary/charts: monthly cashflow (finance.payment.read), receivables
// aging (finance.invoice.read) and approved expense claims by category (finance.expense.approve).
func (h *Handler) charts(c *gin.Context) {
	var q chartsQuery
	if !httpx.BindQuery(c, &q) {
		return
	}
	if q.Months == 0 {
		q.Months = 12
	}
	ctx := c.Request.Context()
	today := h.Invoices.Today()
	sum := &summary.Service{Store: h.Store}
	out := Charts{}
	if s, err := h.Authz.Lookup(ctx, access.PaymentRead); err != nil {
		httpx.Fail(c, err)
		return
	} else if !s.Empty() {
		if out.Cashflow, err = sum.Cashflow(ctx, s, q.Site, today, q.Months); err != nil {
			httpx.Fail(c, err)
			return
		}
	}
	if s, err := h.Authz.Lookup(ctx, access.InvoiceRead); err != nil {
		httpx.Fail(c, err)
		return
	} else if !s.Empty() {
		if out.Aging, err = sum.Aging(ctx, s, q.Site, today); err != nil {
			httpx.Fail(c, err)
			return
		}
	}
	if s, err := h.Authz.Lookup(ctx, access.ExpenseApprove); err != nil {
		httpx.Fail(c, err)
		return
	} else if !s.Empty() {
		if out.Spending, err = sum.SpendByCategory(ctx, s, q.Site, today, q.Months); err != nil {
			httpx.Fail(c, err)
			return
		}
	}
	c.JSON(http.StatusOK, out)
}

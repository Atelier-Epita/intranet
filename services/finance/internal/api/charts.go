package api

import (
	"cmp"
	"net/http"

	"github.com/gin-gonic/gin"

	"github.com/Atelier-Epita/intranet/pkg/authzclient"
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

// charts serves GET /v1/finance/summary/charts: monthly cashflow (finance.payment.read), receivables
// aging (finance.invoice.read) and approved expense claims by category (finance.expense.approve).
func (h *Handler) charts(c *gin.Context) {
	q := struct {
		Site   string `form:"site" binding:"max=64"`
		Months int    `form:"months" binding:"omitempty,min=1,max=36"`
	}{}
	if !httpx.BindQuery(c, &q) {
		return
	}
	ctx, today, months := c.Request.Context(), h.Invoices.Today(), cmp.Or(q.Months, 12)
	sum := &summary.Service{Store: h.Store}
	var out Charts
	err := h.fill(ctx, section{access.PaymentRead, func(s authzclient.Scope) (err error) {
		out.Cashflow, err = sum.Cashflow(ctx, s, q.Site, today, months)
		return h.audited(ctx, err, h.Store.Record(ctx, "finance.cashflow.read",
			access.Collection(access.TypePayment, auditSite(q.Site)).String()))
	}}, section{access.InvoiceRead, func(s authzclient.Scope) (err error) {
		out.Aging, err = sum.Aging(ctx, s, q.Site, today)
		return err
	}}, section{access.ExpenseApprove, func(s authzclient.Scope) (err error) {
		out.Spending, err = sum.SpendByCategory(ctx, s, q.Site, today, months)
		return err
	}})
	httpx.Write(c, http.StatusOK, out, err)
}

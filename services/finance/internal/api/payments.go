package api

import (
	"net/http"

	"github.com/gin-gonic/gin"

	"github.com/Atelier-Epita/intranet/pkg/httpx"
	"github.com/Atelier-Epita/intranet/services/finance/internal/access"
	"github.com/Atelier-Epita/intranet/services/finance/internal/payment"
)

// registerPayments mounts payments and bank transactions. Payments and bank data are treasury
// operations: reading needs finance.invoice.read and writing finance.invoice.issue (sensitive)
// at site level.
func (h *Handler) registerPayments(g *gin.RouterGroup) {
	g.GET("/payments", h.listPayments)
	g.POST("/payments", h.recordPayment)
	g.GET("/payments/:id", func(c *gin.Context) {
		ctx := c.Request.Context()
		p, err := h.Payments.Load(ctx, c.Param("id"))
		if err == nil {
			err = hidden(h.Authz.Check(ctx, access.InvoiceRead, access.Collection(access.TypeInvoice, p.SiteID)), errPaymentNotFound)
		}
		respond(c, http.StatusOK, p, err)
	})
	t := g.Group("/bank-transactions")
	t.GET("", h.listTransactions)
	t.GET("/:id", func(c *gin.Context) {
		if tx, ok := h.transaction(c); ok {
			c.JSON(http.StatusOK, tx)
		}
	})
	t.POST("/:id/confirm", func(c *gin.Context) {
		var b struct {
			Allocations []payment.Allocation `json:"allocations" binding:"max=100"`
			Method      string               `json:"method" binding:"max=32"`
		}
		if !httpx.BindJSON(c, &b) {
			return
		}
		if tx, ok := h.transaction(c); ok {
			p, err := h.Payments.Confirm(c.Request.Context(), tx, b.Allocations, b.Method)
			respond(c, http.StatusCreated, p, err)
		}
	})
	t.POST("/:id/ignore", func(c *gin.Context) {
		if tx, ok := h.transaction(c); ok {
			if err := h.Payments.Ignore(c.Request.Context(), tx); err != nil {
				httpx.Fail(c, err)
				return
			}
			c.Status(http.StatusNoContent)
		}
	})
}

func (h *Handler) allowSite(c *gin.Context, perm, site string) bool {
	if err := h.Authz.Check(c.Request.Context(), perm, access.Collection(access.TypeInvoice, site)); err != nil {
		httpx.Fail(c, err)
		return false
	}
	return true
}

func (h *Handler) listPayments(c *gin.Context) {
	p, after, ok := params(c)
	if !ok {
		return
	}
	site, ok := siteParam(c)
	if !ok || !h.allowSite(c, access.InvoiceRead, site) {
		return
	}
	items, err := h.Payments.List(c.Request.Context(), []string{site}, c.Query("document"), after, p.Limit+1)
	if err != nil {
		httpx.Fail(c, err)
		return
	}
	page(c, items, p.Limit, func(p payment.Payment) string { return p.ID })
}

func (h *Handler) recordPayment(c *gin.Context) {
	var in payment.Input
	if !httpx.BindJSON(c, &in) || !h.allowSite(c, access.InvoiceIssue, in.SiteID) {
		return
	}
	p, err := h.Payments.Record(c.Request.Context(), in)
	respond(c, http.StatusCreated, p, err)
}

func (h *Handler) listTransactions(c *gin.Context) {
	p, after, ok := params(c)
	if !ok {
		return
	}
	site, ok := siteParam(c)
	if !ok || !h.allowSite(c, access.InvoiceIssue, site) {
		return
	}
	items, err := h.Payments.ListTransactions(c.Request.Context(), []string{site}, c.Query("status"), after, p.Limit+1)
	if err != nil {
		httpx.Fail(c, err)
		return
	}
	page(c, items, p.Limit, func(t payment.Transaction) string { return t.ID })
}

// transaction loads the bank transaction of the path for a treasurer of its site.
func (h *Handler) transaction(c *gin.Context) (payment.Transaction, bool) {
	tx, err := h.Payments.LoadTransaction(c.Request.Context(), c.Param("id"))
	if err != nil {
		httpx.Fail(c, err)
		return tx, false
	}
	return tx, h.allowSite(c, access.InvoiceIssue, tx.SiteID)
}

package api

import (
	"net/http"

	"github.com/gin-gonic/gin"

	"github.com/Atelier-Epita/intranet/pkg/httpx"
	"github.com/Atelier-Epita/intranet/pkg/ids"
	"github.com/Atelier-Epita/intranet/pkg/problem"
	"github.com/Atelier-Epita/intranet/services/finance/internal/access"
	"github.com/Atelier-Epita/intranet/services/finance/internal/category"
	"github.com/Atelier-Epita/intranet/services/finance/internal/payment"
)

// registerPayments mounts payments and bank transactions. Payments are read with
// finance.payment.read (project roles see the payments settling only their project documents)
// and recorded with finance.payment.record; bank transactions are read and matched with
// finance.payment.confirm. Both write permissions are sensitive and checked at site level.
func (h *Handler) registerPayments(g *gin.RouterGroup) {
	g.GET("/payments", h.listPayments)
	g.POST("/payments", h.recordPayment(access.PaymentRecord))
	g.POST("/payments/import", h.recordPayment(access.PaymentImport))
	g.GET("/payments/:id", func(c *gin.Context) {
		ctx := c.Request.Context()
		p, err := h.Payments.Load(ctx, c.Param("id"))
		if err == nil {
			err = hidden(can[payment.Payment](h, access.PaymentRead)(ctx, p), problem.NotFound("payment_not_found", "payment not found"))
		}
		err = h.audited(ctx, err, h.Store.Record(ctx, "finance.payment.read", p.ARN().String()))
		httpx.Write(c, http.StatusOK, p, err)
	})
	g.GET("/categories", h.listCategories)
	g.POST("/categories", h.createCategory)
	t := g.Group("/bank-transactions")
	t.GET("", h.listTransactions)
	t.GET("/:id", func(c *gin.Context) {
		if tx, ok := h.transaction(c); ok {
			ctx := c.Request.Context()
			httpx.Write(c, http.StatusOK, tx, h.audited(ctx, nil, h.Payments.TxRecord(ctx, "finance.transaction.read", tx).WithRef("transaction", tx.ID)))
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
			httpx.Write(c, http.StatusCreated, p, err)
		}
	})
	t.POST("/reclassify", h.reclassify)
	t.PUT("/:id/category", func(c *gin.Context) {
		var b struct {
			Category string `json:"category" binding:"required,max=64"`
		}
		if !httpx.BindJSON(c, &b) {
			return
		}
		if tx, ok := h.transaction(c); ok {
			httpx.NoContent(c, h.Payments.SetCategory(c.Request.Context(), tx, b.Category))
		}
	})
	t.POST("/:id/ignore", func(c *gin.Context) {
		if tx, ok := h.transaction(c); ok {
			httpx.NoContent(c, h.Payments.Ignore(c.Request.Context(), tx))
		}
	})
}

// reclassify recomputes the categories and suggestions of one page of the unreviewed history.
func (h *Handler) reclassify(c *gin.Context) {
	limit, after, ok := httpx.PageParams(c)
	if !ok {
		return
	}
	site, ok := siteParam(c)
	if !ok || !h.allowSite(c, access.PaymentConfirm, site) {
		return
	}
	items, err := h.Payments.Reclassify(c.Request.Context(), site, after, limit)
	type done struct {
		ID string `json:"id"`
	}
	out := make([]done, len(items))
	for i, t := range items {
		out[i] = done{ID: t.ID}
	}
	httpx.WritePage(c, out, err, limit, func(d done) string { return d.ID })
}

func (h *Handler) listCategories(c *gin.Context) {
	site, ok := siteParam(c)
	if !ok || !h.allowSite(c, access.PaymentConfirm, site) {
		return
	}
	items, err := h.Categories.List(c.Request.Context())
	httpx.Write(c, http.StatusOK, gin.H{"items": items}, err)
}

func (h *Handler) createCategory(c *gin.Context) {
	var in category.Input
	site, ok := siteParam(c)
	if !ok || !httpx.BindJSON(c, &in) || !h.allowSite(c, access.PaymentConfirm, site) {
		return
	}
	cat, err := h.Categories.Create(c.Request.Context(), in)
	httpx.Write(c, http.StatusCreated, cat, err)
}

func (h *Handler) allowSite(c *gin.Context, perm, site string) bool {
	if err := h.authz(c.Request.Context()).Check(c.Request.Context(), perm, access.Collection(access.TypePayment, site)); err != nil {
		httpx.Fail(c, err)
		return false
	}
	return true
}

func (h *Handler) listPayments(c *gin.Context) {
	limit, after, order, ok := httpx.SortParams(c, payment.Sorts)
	if !ok {
		return
	}
	site, ok := siteParam(c)
	if !ok {
		return
	}
	ctx := c.Request.Context()
	doc := c.Query("document")
	scope, err := h.Authz.Lookup(ctx, access.PaymentRead)
	if err != nil {
		httpx.Fail(c, err)
		return
	}
	items, err := h.Payments.List(ctx, payment.Filter{Order: order, Scope: scope, Site: site, Document: doc}, after, limit+1)
	rec := h.Store.Record(ctx, "finance.payment.list", access.Collection(access.TypePayment, auditSite(site)).String())
	if ids.Valid(doc) {
		rec = rec.WithRef("document", doc)
	}
	httpx.WriteSorted(c, items, h.audited(ctx, err, rec), limit, order, func(p payment.Payment) string { return p.ID })
}

// recordPayment records the payment of the body, past dates included, for a caller holding perm
// (finance.payment.record, or finance.payment.import for migrations).
func (h *Handler) recordPayment(perm string) gin.HandlerFunc {
	return func(c *gin.Context) {
		var in payment.Input
		if !httpx.BindJSON(c, &in) || !h.allowSite(c, perm, in.SiteID) {
			return
		}
		if in.BankTransactionID != "" && !h.allowSite(c, access.PaymentConfirm, in.SiteID) { // reconciles it
			return
		}
		p, err := h.Payments.Record(c.Request.Context(), in)
		httpx.Write(c, http.StatusCreated, p, err)
	}
}

func (h *Handler) listTransactions(c *gin.Context) {
	limit, after, order, ok := httpx.SortParams(c, payment.TxSorts)
	if !ok {
		return
	}
	site, ok := siteParam(c)
	if !ok || !h.allowSite(c, access.PaymentConfirm, site) {
		return
	}
	ctx := c.Request.Context()
	items, err := h.Payments.ListTransactions(ctx, payment.TxFilter{Order: order, Site: site, Status: c.Query("status"),
		PendingReview: c.Query("review") == "pending"}, after, limit+1)
	rec := h.Store.Record(ctx, "finance.transaction.list", access.Collection("transaction", auditSite(site)).String())
	httpx.WriteSorted(c, items, h.audited(ctx, err, rec), limit, order, func(t payment.Transaction) string { return t.ID })
}

// transaction loads the bank transaction of the path for a treasurer of its site.
func (h *Handler) transaction(c *gin.Context) (payment.Transaction, bool) {
	tx, err := h.Payments.LoadTransaction(c.Request.Context(), c.Param("id"))
	if err != nil {
		httpx.Fail(c, err)
		return tx, false
	}
	return tx, h.allowSite(c, access.PaymentConfirm, tx.SiteID)
}

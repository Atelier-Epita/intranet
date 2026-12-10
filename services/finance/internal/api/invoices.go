package api

import (
	"context"
	"crypto/sha256"
	"encoding/hex"
	"net/http"

	"github.com/gin-gonic/gin"

	"github.com/Atelier-Epita/intranet/pkg/httpx"
	"github.com/Atelier-Epita/intranet/pkg/problem"
	"github.com/Atelier-Epita/intranet/services/finance/internal/access"
	"github.com/Atelier-Epita/intranet/services/finance/internal/invoice"
)

var (
	errQuoteNotFound   = problem.NotFound("quote_not_found", "quote not found")
	errInvoiceNotFound = problem.NotFound("invoice_not_found", "invoice not found")
)

func (h *Handler) registerInvoices(g *gin.RouterGroup) {
	g.GET("", h.listInvoices)
	g.POST("", h.createInvoice)
	g.POST("/import", h.importInvoice)
	g.GET("/:id", func(c *gin.Context) {
		if inv, ok := h.invoice(c, access.InvoiceRead); ok {
			invs := []invoice.Invoice{inv}
			if err := h.withProvisional(c.Request.Context(), invs); err != nil {
				httpx.Fail(c, err)
				return
			}
			sendDoc(h, c, http.StatusOK, invs[0], nil, invoiceCaps)
		}
	})
	g.PATCH("/:id", func(c *gin.Context) {
		var in invoice.Input
		if !httpx.BindJSON(c, &in) {
			return
		}
		if inv, ok := h.invoice(c, access.InvoiceUpdate); ok {
			in.SiteID = inv.SiteID
			inv, err := h.Invoices.Update(c.Request.Context(), inv, in)
			sendDoc(h, c, http.StatusOK, inv, err, invoiceCaps)
		}
	})
	g.DELETE("/:id", func(c *gin.Context) {
		if inv, ok := h.invoice(c, access.InvoiceDelete); ok {
			if err := h.Invoices.Delete(c.Request.Context(), inv); err != nil {
				httpx.Fail(c, err)
				return
			}
			c.Status(http.StatusNoContent)
		}
	})
	g.POST("/:id/issue", func(c *gin.Context) {
		if inv, ok := h.invoice(c, access.InvoiceIssue); ok {
			inv, err := h.Invoices.Issue(c.Request.Context(), inv)
			sendDoc(h, c, http.StatusOK, inv, err, invoiceCaps)
		}
	})
	g.POST("/:id/archive", func(c *gin.Context) {
		if inv, ok := h.invoice(c, access.InvoiceIssue); ok {
			inv, err := h.Invoices.Archive(c.Request.Context(), inv)
			sendDoc(h, c, http.StatusOK, inv, err, invoiceCaps)
		}
	})
	g.POST("/:id/credit-notes", func(c *gin.Context) {
		var in invoice.CreditInput
		if !httpx.BindJSON(c, &in) {
			return
		}
		if inv, ok := h.invoice(c, access.InvoiceCreate); ok {
			cn, err := h.Invoices.CreditNote(c.Request.Context(), inv, in)
			sendDoc(h, c, http.StatusCreated, cn, err, invoiceCaps)
		}
	})
	g.GET("/:id/pdf", h.invoicePDF)
	g.GET("/:id/facturx.xml", func(c *gin.Context) {
		inv, ok := h.invoice(c, access.InvoiceRead)
		if !ok {
			return
		}
		if !inv.Issued() {
			httpx.Fail(c, problem.Conflict("invoice_not_issued", "drafts have no Factur-X data"))
			return
		}
		_, x, err := h.Invoices.FacturX(c.Request.Context(), inv)
		if err != nil {
			httpx.Fail(c, err)
			return
		}
		c.Data(http.StatusOK, "application/xml", x)
	})
}

// invoice loads the invoice of the path; unreadable invoices are reported as not found.
func (h *Handler) invoice(c *gin.Context, perm string) (invoice.Invoice, bool) {
	ctx := c.Request.Context()
	inv, err := h.Invoices.Load(ctx, c.Param("id"))
	if err == nil {
		err = hidden(h.authz(ctx).Check(ctx, access.InvoiceRead, inv.ARN(), inv.Parents()...), errInvoiceNotFound)
	}
	if err == nil && perm != access.InvoiceRead {
		err = h.authz(ctx).Check(ctx, perm, inv.ARN(), inv.Parents()...)
	}
	if err != nil {
		httpx.Fail(c, err)
		return inv, false
	}
	return inv, true
}

func (h *Handler) listInvoices(c *gin.Context) {
	p, after, ok := params(c)
	var q docQuery
	if !ok || !httpx.BindQuery(c, &q) {
		return
	}
	for k, v := range map[string]string{"due_before": q.DueBefore, "due_after": q.DueAfter} {
		if v != "" && !invoice.ValidDate(v) {
			httpx.Fail(c, problem.Validation(map[string]string{k: "date"}))
			return
		}
	}
	ctx := c.Request.Context()
	scope, err := h.Authz.Lookup(ctx, access.InvoiceRead)
	if err != nil {
		httpx.Fail(c, err)
		return
	}
	f := invoice.Filter{Scope: scope, Site: q.Site, Project: q.Project, Customer: q.Customer, Order: q.Order, Statuses: statuses(q.Status), Kind: q.Kind,
		Overdue: q.Overdue, DueBefore: q.DueBefore, DueAfter: q.DueAfter, Query: q.Q}
	items, err := h.Invoices.List(ctx, f, after, p.Limit+1)
	if err != nil {
		httpx.Fail(c, err)
		return
	}
	if err := h.withProvisional(ctx, items); err != nil {
		httpx.Fail(c, err)
		return
	}
	sendPage(h, c, items, p.Limit, func(i invoice.Invoice) string { return i.ID }, invoiceCaps)
}

// withProvisional sets the provisionally settled amount of the open invoices, capped at what is
// left to pay: bank transactions matched but not confirmed yet count as paid, flagged as such.
func (h *Handler) withProvisional(ctx context.Context, invs []invoice.Invoice) error {
	var ids []string
	for _, inv := range invs {
		if inv.Issued() && inv.Kind == invoice.KindInvoice && inv.DueCents() > 0 {
			ids = append(ids, inv.ID)
		}
	}
	provisional, err := h.Payments.Provisional(ctx, ids)
	if err != nil {
		return err
	}
	for i := range invs {
		invs[i].ProvisionalPaidCents = min(provisional[invs[i].ID], invs[i].DueCents())
	}
	return nil
}

func (h *Handler) createInvoice(c *gin.Context) {
	var in invoice.Input
	if !httpx.BindJSON(c, &in) {
		return
	}
	ctx := c.Request.Context()
	inv, err := h.Invoices.Prepare(ctx, in)
	if err == nil {
		err = h.authz(ctx).Check(ctx, access.InvoiceCreate, inv.ARN(), inv.Parents()...)
	}
	if err == nil {
		inv, err = h.Invoices.Create(ctx, inv)
	}
	sendDoc(h, c, http.StatusCreated, inv, err, invoiceCaps)
}

func (h *Handler) importInvoice(c *gin.Context) {
	var in invoice.ImportInput
	if !httpx.BindJSON(c, &in) {
		return
	}
	ctx := c.Request.Context()
	err := in.Legacy.Validate()
	var inv invoice.Invoice
	if err == nil {
		inv, err = h.Invoices.Prepare(ctx, in.Input)
	}
	if err == nil {
		err = h.authz(ctx).Check(ctx, access.InvoiceImport, inv.ARN(), inv.Parents()...)
	}
	if err == nil {
		inv, err = h.Invoices.Import(ctx, inv, in.Legacy)
	}
	sendDoc(h, c, http.StatusCreated, inv, err, invoiceCaps)
}

// invoicePDF serves the watermarked preview of a draft, or the Factur-X PDF of an issued
// invoice (rendering is deterministic: the bytes equal the archived file, see X-Content-SHA256).
func (h *Handler) invoicePDF(c *gin.Context) {
	inv, ok := h.invoice(c, access.InvoiceRead)
	if !ok {
		return
	}
	ctx := c.Request.Context()
	var b []byte
	var err error
	name := "draft-" + inv.ID
	if inv.Issued() {
		b, _, err = h.Invoices.FacturX(ctx, inv)
		name = inv.Number
	} else {
		b, err = h.Invoices.Preview(ctx, inv)
	}
	if err != nil {
		httpx.Fail(c, err)
		return
	}
	sum := sha256.Sum256(b)
	c.Header("X-Content-SHA256", hex.EncodeToString(sum[:]))
	c.Header("Content-Disposition", `inline; filename="`+name+`.pdf"`)
	c.Data(http.StatusOK, "application/pdf", b)
}

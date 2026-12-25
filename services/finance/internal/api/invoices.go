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
	"github.com/Atelier-Epita/intranet/services/finance/internal/valid"
)

// invoicePreview is a form not saved yet; ID is the draft being edited, if any.
type invoicePreview struct {
	invoice.Input
	ID string `json:"id"`
}

func (h *Handler) invoices() docs[invoice.Invoice] {
	return docs[invoice.Invoice]{h: h, load: h.Invoices.Load, read: can[invoice.Invoice](h, access.InvoiceRead),
		notFound: problem.NotFound("invoice_not_found", "invoice not found"), caps: invoiceCaps}
}

func (h *Handler) registerInvoices(g *gin.RouterGroup) {
	d, update := h.invoices(), can[invoice.Invoice](h, access.InvoiceUpdate)
	issue := can[invoice.Invoice](h, access.InvoiceIssue)
	g.GET("", h.listInvoices)
	g.POST("/preview", preview(either(can[invoice.Invoice](h, access.InvoiceCreate), update),
		func(ctx context.Context, in invoicePreview) (invoice.Invoice, error) {
			known, err := d.edited(ctx, in.ID)
			if err == nil {
				err = h.mayName(ctx, in.CustomerID, known.CustomerID)
			}
			if err != nil {
				return known, err
			}
			return h.Invoices.PrepareFrom(ctx, in.Input, known.Lines)
		}, h.Invoices.Preview))
	g.POST("", create(d, can[invoice.Invoice](h, access.InvoiceCreate), h.Invoices.Prepare,
		func(ctx context.Context, inv invoice.Invoice, _ invoice.Input) (invoice.Invoice, error) {
			if err := h.mayName(ctx, inv.CustomerID, ""); err != nil {
				return inv, err
			}
			return h.Invoices.Create(ctx, inv)
		}))
	g.POST("/import", create(d, can[invoice.Invoice](h, access.InvoiceImport),
		func(ctx context.Context, in invoice.ImportInput) (invoice.Invoice, error) {
			if err := in.Validate(); err != nil {
				return invoice.Invoice{}, err
			}
			return h.Invoices.Prepare(ctx, in.Input)
		}, func(ctx context.Context, inv invoice.Invoice, in invoice.ImportInput) (invoice.Invoice, error) {
			if err := h.mayName(ctx, inv.CustomerID, ""); err != nil {
				return inv, err
			}
			return h.Invoices.Import(ctx, inv, in.Legacy)
		}))
	g.GET("/:id", func(c *gin.Context) {
		if inv, ok := d.find(c, nil); ok {
			one := []invoice.Invoice{inv}
			err := h.withProvisional(c.Request.Context(), one)
			d.send(c, http.StatusOK, one[0], err)
		}
	})
	g.PATCH("/:id", change(d, http.StatusOK, required, update, func(ctx context.Context, inv invoice.Invoice, in invoice.Input) (invoice.Invoice, error) {
		if inv.Kind != invoice.KindCreditNote { // credit notes stay in the project of their invoice
			moved := inv
			moved.ProjectID = in.ProjectID
			if err := move(ctx, update, moved, inv.ProjectID, in.ProjectID); err != nil {
				return inv, err
			}
			if err := h.mayName(ctx, in.CustomerID, inv.CustomerID); err != nil {
				return inv, err
			}
		}
		in.SiteID = inv.SiteID
		return h.Invoices.Update(ctx, inv, in)
	}))
	g.DELETE("/:id", d.remove(can[invoice.Invoice](h, access.InvoiceDelete), h.Invoices.Delete))
	type issued struct {
		Version int64 `json:"version" binding:"required"`
	}
	g.POST("/:id/issue", change(d, http.StatusOK, required, issue, func(ctx context.Context, inv invoice.Invoice, in issued) (invoice.Invoice, error) {
		if err := reviewed(in.Version, inv.Version); err != nil {
			return inv, err
		}
		return h.Invoices.Issue(ctx, inv)
	}))
	g.GET("/:id/checks", func(c *gin.Context) {
		if inv, ok := d.find(c, either(issue, update)); ok {
			report, err := h.Invoices.Check(c.Request.Context(), inv)
			httpx.Write(c, http.StatusOK, report, err)
		}
	})
	g.POST("/:id/archive", d.act(issue, h.Invoices.Archive))
	g.POST("/:id/transmit", d.act(issue, h.Invoices.Transmit))
	g.POST("/:id/credit-notes", change(d, http.StatusCreated, required, can[invoice.Invoice](h, access.InvoiceCreate), h.Invoices.CreditNote))
	g.GET("/:id/pdf", h.invoicePDF)
	g.GET("/:id/facturx.xml", func(c *gin.Context) {
		inv, ok := d.find(c, nil)
		if !ok {
			return
		}
		if !inv.Issued() {
			httpx.Fail(c, problem.Conflict("invoice_not_issued", "drafts have no Factur-X data"))
			return
		}
		x, err := h.Invoices.XML(c.Request.Context(), inv)
		if err != nil {
			httpx.Fail(c, err)
			return
		}
		c.Data(http.StatusOK, "application/xml", x)
	})
}

func (h *Handler) listInvoices(c *gin.Context) {
	limit, after, order, ok := httpx.SortParams(c, invoice.Sorts)
	var q docQuery
	if !ok || !httpx.BindQuery(c, &q) {
		return
	}
	for k, v := range map[string]string{"due_before": q.DueBefore, "due_after": q.DueAfter} {
		if v != "" && !valid.Date(v) {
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
	f := invoice.Filter{Sort: order, Scope: scope, Site: q.Site, Project: q.Project, Customer: q.Customer, Order: q.Order, Statuses: statuses(q.Status), Kind: q.Kind,
		Overdue: q.Overdue, DueBefore: q.DueBefore, DueAfter: q.DueAfter, Transmissions: statuses(q.Transmission), Query: q.Q}
	items, err := h.Invoices.List(ctx, f, after, limit+1)
	if err == nil {
		err = h.withProvisional(ctx, items)
	}
	h.invoices().sendPage(c, items, err, limit, order)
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

// invoicePDF serves the watermarked preview of a draft, or the Factur-X PDF of an issued
// invoice (the bytes equal the archived file, see X-Content-SHA256).
func (h *Handler) invoicePDF(c *gin.Context) {
	inv, ok := h.invoices().find(c, nil)
	if !ok || !tryPrint(c, &inv.Print, !inv.Issued()) {
		return
	}
	ctx := c.Request.Context()
	var b []byte
	var err error
	name := "draft-" + inv.ID
	if inv.Issued() {
		b, err = h.Invoices.PDF(ctx, inv)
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

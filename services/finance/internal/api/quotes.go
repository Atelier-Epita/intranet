package api

import (
	"context"
	"net/http"

	"github.com/gin-gonic/gin"

	"github.com/Atelier-Epita/intranet/pkg/httpx"
	"github.com/Atelier-Epita/intranet/pkg/problem"
	"github.com/Atelier-Epita/intranet/services/finance/internal/access"
	"github.com/Atelier-Epita/intranet/services/finance/internal/esign"
	"github.com/Atelier-Epita/intranet/services/finance/internal/invoice"
	"github.com/Atelier-Epita/intranet/services/finance/internal/quote"
)

type docQuery struct {
	Site      string `form:"site" binding:"max=64"`
	Project   string `form:"project" binding:"max=32"`
	Customer  string `form:"customer" binding:"max=32"`
	Order     string `form:"order" binding:"max=32"`
	Status    string `form:"status" binding:"max=200"`
	Kind      string `form:"kind" binding:"omitempty,oneof=invoice credit_note"`
	Q         string `form:"q" binding:"max=100"`
	Overdue   bool   `form:"overdue"`
	DueBefore string `form:"due_before" binding:"omitempty,len=10"`
	DueAfter  string `form:"due_after" binding:"omitempty,len=10"`
	// Transmission is for invoices only.
	Transmission string `form:"transmission" binding:"max=200"`
}

// quotePreview is a form not saved yet; ID is the draft being edited, if any.
type quotePreview struct {
	quote.Input
	ID string `json:"id"`
}

func (h *Handler) quotes() docs[quote.Quote] {
	return docs[quote.Quote]{h: h, load: h.Quotes.Load, read: can[quote.Quote](h, access.QuoteRead),
		notFound: problem.NotFound("quote_not_found", "quote not found"), caps: quoteCaps}
}

func (h *Handler) registerQuotes(g *gin.RouterGroup) {
	d, update := h.quotes(), can[quote.Quote](h, access.QuoteUpdate)
	g.GET("", h.listQuotes)
	g.POST("/preview", preview(either(can[quote.Quote](h, access.QuoteCreate), update),
		func(ctx context.Context, in quotePreview) (quote.Quote, error) {
			known, err := d.edited(ctx, in.ID)
			if err == nil {
				err = h.mayName(ctx, in.CustomerID, known.CustomerID)
			}
			if err != nil {
				return known, err
			}
			return h.Quotes.PrepareFrom(ctx, in.Input, known.Lines)
		}, h.Quotes.Render))
	registerSignature(g, d, h.Quotes.Esign, update, signable[quote.Quote]{request: h.Quotes.RequestSignature, refresh: h.Quotes.RefreshSignature,
		withdraw: h.Quotes.WithdrawSignature, current: func(q quote.Quote) *esign.Request { return q.Signing }})
	g.POST("", create(d, can[quote.Quote](h, access.QuoteCreate), h.Quotes.Prepare,
		func(ctx context.Context, q quote.Quote, _ quote.Input) (quote.Quote, error) {
			if err := h.mayName(ctx, q.CustomerID, ""); err != nil {
				return q, err
			}
			return h.Quotes.Create(ctx, q)
		}))
	g.GET("/:id", d.get)
	g.PATCH("/:id", change(d, http.StatusOK, required, update, func(ctx context.Context, q quote.Quote, in quote.Input) (quote.Quote, error) {
		moved := q
		moved.ProjectID = in.ProjectID
		if err := move(ctx, update, moved, q.ProjectID, in.ProjectID); err != nil {
			return q, err
		}
		if err := h.mayName(ctx, in.CustomerID, q.CustomerID); err != nil {
			return q, err
		}
		in.SiteID = q.SiteID
		return h.Quotes.Update(ctx, q, in)
	}))
	g.DELETE("/:id", d.remove(can[quote.Quote](h, access.QuoteDelete), h.Quotes.Delete))
	type status struct {
		Status string `json:"status" binding:"required,max=32"`
	}
	g.POST("/:id/status", change(d, http.StatusOK, required, update, func(ctx context.Context, q quote.Quote, in status) (quote.Quote, error) {
		return h.Quotes.ChangeStatus(ctx, q, in.Status)
	}))
	g.POST("/:id/convert", h.convertQuote)
	g.GET("/:id/pdf", func(c *gin.Context) {
		if q, ok := d.find(c, nil); ok {
			if !tryPrint(c, &q.Print, q.Status == quote.StatusDraft) {
				return
			}
			b, err := h.Quotes.Render(c.Request.Context(), q)
			if err != nil {
				httpx.Fail(c, err)
				return
			}
			c.Header("Content-Disposition", `inline; filename="`+q.Number+`.pdf"`)
			c.Data(http.StatusOK, "application/pdf", b)
		}
	})
}

func (h *Handler) listQuotes(c *gin.Context) {
	limit, after, order, ok := httpx.SortParams(c, quote.Sorts)
	var q docQuery
	if !ok || !httpx.BindQuery(c, &q) {
		return
	}
	ctx := c.Request.Context()
	scope, err := h.Authz.Lookup(ctx, access.QuoteRead)
	if err != nil {
		httpx.Fail(c, err)
		return
	}
	items, err := h.Quotes.List(ctx, quote.Filter{Sort: order, Scope: scope, Site: q.Site, Project: q.Project, Customer: q.Customer, Order: q.Order,
		Statuses: statuses(q.Status), Query: q.Q}, after, limit+1)
	h.quotes().sendPage(c, items, err, limit, order)
}

func (h *Handler) convertQuote(c *gin.Context) {
	q, ok := h.quotes().find(c, func(ctx context.Context, q quote.Quote) error {
		if err := can[quote.Quote](h, access.QuoteUpdate)(ctx, q); err != nil {
			return err
		}
		return h.authz(ctx).Check(ctx, access.InvoiceCreate, access.ARN(access.TypeInvoice, q.SiteID, q.ID), q.Parents()...)
	})
	if !ok {
		return
	}
	ctx := c.Request.Context()
	q, inv, err := h.Quotes.Convert(ctx, q)
	if err != nil {
		httpx.Fail(c, err)
		return
	}
	qs, invs := []quote.Quote{q}, []invoice.Invoice{inv}
	withCaps(h, ctx, qs, quoteCaps)
	withCaps(h, ctx, invs, invoiceCaps)
	c.JSON(http.StatusCreated, gin.H{"quote": qs[0], "invoice": invs[0]})
}

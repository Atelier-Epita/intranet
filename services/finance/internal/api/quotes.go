package api

import (
	"net/http"

	"github.com/gin-gonic/gin"

	"github.com/Atelier-Epita/intranet/pkg/httpx"
	"github.com/Atelier-Epita/intranet/services/finance/internal/access"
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
}

func (h *Handler) registerQuotes(g *gin.RouterGroup) {
	g.GET("", h.listQuotes)
	g.POST("", h.createQuote)
	g.GET("/:id", func(c *gin.Context) {
		if q, ok := h.quote(c, access.QuoteRead); ok {
			sendDoc(h, c, http.StatusOK, q, nil, quoteCaps)
		}
	})
	g.PATCH("/:id", func(c *gin.Context) {
		var in quote.Input
		if !httpx.BindJSON(c, &in) {
			return
		}
		if q, ok := h.quote(c, access.QuoteUpdate); ok {
			in.SiteID = q.SiteID
			q, err := h.Quotes.Update(c.Request.Context(), q, in)
			sendDoc(h, c, http.StatusOK, q, err, quoteCaps)
		}
	})
	g.DELETE("/:id", func(c *gin.Context) {
		if q, ok := h.quote(c, access.QuoteDelete); ok {
			if err := h.Quotes.Delete(c.Request.Context(), q); err != nil {
				httpx.Fail(c, err)
				return
			}
			c.Status(http.StatusNoContent)
		}
	})
	g.POST("/:id/status", func(c *gin.Context) {
		var b struct {
			Status string `json:"status" binding:"required,max=32"`
		}
		if !httpx.BindJSON(c, &b) {
			return
		}
		if q, ok := h.quote(c, access.QuoteUpdate); ok {
			q, err := h.Quotes.ChangeStatus(c.Request.Context(), q, b.Status)
			sendDoc(h, c, http.StatusOK, q, err, quoteCaps)
		}
	})
	g.POST("/:id/convert", h.convertQuote)
	g.GET("/:id/pdf", func(c *gin.Context) {
		if q, ok := h.quote(c, access.QuoteRead); ok {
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

// quote loads the quote of the path; unreadable quotes are reported as not found.
func (h *Handler) quote(c *gin.Context, perm string) (quote.Quote, bool) {
	ctx := c.Request.Context()
	q, err := h.Quotes.Load(ctx, c.Param("id"))
	if err == nil {
		err = hidden(h.authz(ctx).Check(ctx, access.QuoteRead, q.ARN(), q.Parents()...), errQuoteNotFound)
	}
	if err == nil && perm != access.QuoteRead {
		err = h.authz(ctx).Check(ctx, perm, q.ARN(), q.Parents()...)
	}
	if err != nil {
		httpx.Fail(c, err)
		return q, false
	}
	return q, true
}

func (h *Handler) listQuotes(c *gin.Context) {
	p, after, ok := params(c)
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
	f := quote.Filter{Scope: scope, Site: q.Site, Project: q.Project, Customer: q.Customer, Order: q.Order, Statuses: statuses(q.Status), Query: q.Q}
	items, err := h.Quotes.List(ctx, f, after, p.Limit+1)
	if err != nil {
		httpx.Fail(c, err)
		return
	}
	sendPage(h, c, items, p.Limit, func(q quote.Quote) string { return q.ID }, quoteCaps)
}

func (h *Handler) createQuote(c *gin.Context) {
	var in quote.Input
	if !httpx.BindJSON(c, &in) {
		return
	}
	ctx := c.Request.Context()
	q, err := h.Quotes.Prepare(ctx, in)
	if err == nil {
		err = h.authz(ctx).Check(ctx, access.QuoteCreate, q.ARN(), q.Parents()...)
	}
	if err == nil {
		q, err = h.Quotes.Create(ctx, q)
	}
	sendDoc(h, c, http.StatusCreated, q, err, quoteCaps)
}

func (h *Handler) convertQuote(c *gin.Context) {
	q, ok := h.quote(c, access.QuoteUpdate)
	if !ok {
		return
	}
	ctx := c.Request.Context()
	if err := h.authz(ctx).Check(ctx, access.InvoiceCreate, access.ARN(access.TypeInvoice, q.SiteID, q.ID), q.Parents()...); err != nil {
		httpx.Fail(c, err)
		return
	}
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

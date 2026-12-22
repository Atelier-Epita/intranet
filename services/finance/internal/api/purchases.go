package api

import (
	"context"
	"net/http"

	"github.com/gin-gonic/gin"

	"github.com/Atelier-Epita/intranet/pkg/httpx"
	"github.com/Atelier-Epita/intranet/pkg/principal"
	"github.com/Atelier-Epita/intranet/pkg/problem"
	"github.com/Atelier-Epita/intranet/services/finance/internal/access"
	"github.com/Atelier-Epita/intranet/services/finance/internal/purchase"
)

var (
	errPaymentNotFound  = problem.NotFound("payment_not_found", "payment not found")
	errPurchaseNotFound = problem.NotFound("purchase_not_found", "purchase not found")
	errExpenseNotFound  = problem.NotFound("expense_not_found", "expense claim not found")
)

type workflowQuery struct {
	Site    string `form:"site" binding:"max=64"`
	Project string `form:"project" binding:"max=32"`
	Status  string `form:"status" binding:"max=200"`
	Budget  string `form:"budget" binding:"max=32"`
	Mine    bool   `form:"mine"`
	Q       string `form:"q" binding:"max=100"`
}

func (h *Handler) registerPurchases(g *gin.RouterGroup) {
	g.GET("", h.listPurchases)
	g.POST("", h.createPurchase)
	g.GET("/:id", func(c *gin.Context) {
		if p, ok := h.purchase(c, nil); ok {
			sendDoc(h, c, http.StatusOK, p, nil, purchaseCaps)
		}
	})
	g.PATCH("/:id", func(c *gin.Context) {
		var in purchase.Input
		if !httpx.BindJSON(c, &in) {
			return
		}
		if p, ok := h.purchase(c, h.requesterOrApprover); ok {
			p, err := h.Purchases.Update(c.Request.Context(), p, in)
			sendDoc(h, c, http.StatusOK, p, err, purchaseCaps)
		}
	})
	move := func(to string, check func(context.Context, purchase.Purchase) error) gin.HandlerFunc {
		return func(c *gin.Context) {
			var d purchase.Decision
			if c.Request.ContentLength > 0 && !httpx.BindJSON(c, &d) {
				return
			}
			if p, ok := h.purchase(c, check); ok {
				p, err := h.Purchases.Move(c.Request.Context(), p, to, d)
				sendDoc(h, c, http.StatusOK, p, err, purchaseCaps)
			}
		}
	}
	g.POST("/:id/approve", move(purchase.StatusApproved, h.approver))
	g.POST("/:id/refuse", move(purchase.StatusRefused, h.approver))
	g.POST("/:id/order", move(purchase.StatusOrdered, h.requesterOrApprover))
	g.POST("/:id/receive", func(c *gin.Context) {
		var in purchase.ReceiveInput
		if c.Request.ContentLength > 0 && !httpx.BindJSON(c, &in) {
			return
		}
		if p, ok := h.purchase(c, h.requesterOrApprover); ok {
			p, err := h.Purchases.Receive(c.Request.Context(), p, in)
			sendDoc(h, c, http.StatusOK, p, err, purchaseCaps)
		}
	})
	g.POST("/:id/cancel", move(purchase.StatusCancelled, h.requesterOrApprover))
	g.POST("/:id/invoice", func(c *gin.Context) {
		var in purchase.InvoiceInput
		if !httpx.BindJSON(c, &in) {
			return
		}
		if p, ok := h.purchase(c, h.approver); ok {
			p, err := h.Purchases.AttachInvoice(c.Request.Context(), p, in)
			sendDoc(h, c, http.StatusOK, p, err, purchaseCaps)
		}
	})
}

// approver requires finance.purchase.approve (sensitive) on the purchase.
func (h *Handler) approver(ctx context.Context, p purchase.Purchase) error {
	return h.authz(ctx).Check(ctx, access.PurchaseApprove, p.ARN(), p.Parents()...)
}

// requesterOrApprover lets the requester (still allowed to request) or an approver act.
func (h *Handler) requesterOrApprover(ctx context.Context, p purchase.Purchase) error {
	return either(func() error {
		if p.RequestedBy != "" && p.RequestedBy == principal.FromContext(ctx).UserID() { //nolint:forbidigo // the permission is checked below
			return h.authz(ctx).Check(ctx, access.PurchaseRequest, p.ARN(), p.Parents()...)
		}
		return problem.Forbidden("not the requester")
	}, func() error { return h.approver(ctx, p) })
}

func (h *Handler) ownsPurchase(ctx context.Context, p purchase.Purchase) bool {
	return h.owns(ctx, p.RequestedBy, access.PurchaseRequest, p.ARN(), p.Parents()...)
}

// canReadPurchase allows the requester and finance.purchase.read holders (project scoped).
func (h *Handler) canReadPurchase(ctx context.Context, p purchase.Purchase) error {
	if h.ownsPurchase(ctx, p) {
		return nil
	}
	return hidden(h.authz(ctx).Check(ctx, access.PurchaseRead, p.ARN(), p.Parents()...), errPurchaseNotFound)
}

// purchase loads the readable purchase of the path, then applies check (nil: read only).
func (h *Handler) purchase(c *gin.Context, check func(context.Context, purchase.Purchase) error) (purchase.Purchase, bool) {
	ctx := c.Request.Context()
	p, err := h.Purchases.Load(ctx, c.Param("id"))
	if err == nil {
		err = h.canReadPurchase(ctx, p)
	}
	if err == nil && check != nil {
		err = check(ctx, p)
	}
	if err != nil {
		httpx.Fail(c, err)
		return p, false
	}
	return p, true
}

func (h *Handler) listPurchases(c *gin.Context) {
	p, after, ok := params(c)
	var q workflowQuery
	if !ok || !httpx.BindQuery(c, &q) {
		return
	}
	ctx := c.Request.Context()
	f := purchase.Filter{UserID: session(ctx), Mine: q.Mine, Site: q.Site, Project: q.Project, Statuses: statuses(q.Status), Budget: q.Budget, Query: q.Q}
	if q.Mine && f.UserID == "" {
		httpx.Fail(c, errNoSession)
		return
	}
	if !q.Mine {
		scope, err := h.Authz.Lookup(ctx, access.PurchaseRead)
		if err != nil {
			httpx.Fail(c, err)
			return
		}
		f.Scope = scope
	}
	items, err := h.Purchases.List(ctx, f, after, p.Limit+1)
	if err != nil {
		httpx.Fail(c, err)
		return
	}
	sendPage(h, c, items, p.Limit, func(p purchase.Purchase) string { return p.ID }, purchaseCaps)
}

func (h *Handler) createPurchase(c *gin.Context) {
	var in purchase.Input
	if !httpx.BindJSON(c, &in) {
		return
	}
	ctx := c.Request.Context()
	p, err := h.Purchases.Prepare(ctx, in)
	if err == nil {
		err = h.authz(ctx).Check(ctx, access.PurchaseRequest, p.ARN(), p.Parents()...)
	}
	if err == nil {
		p, err = h.Purchases.Create(ctx, p)
	}
	sendDoc(h, c, http.StatusCreated, p, err, purchaseCaps)
}

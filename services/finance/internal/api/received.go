package api

import (
	"context"
	"net/http"

	"github.com/gin-gonic/gin"

	"github.com/Atelier-Epita/intranet/pkg/httpx"
	"github.com/Atelier-Epita/intranet/pkg/ids"
	"github.com/Atelier-Epita/intranet/pkg/problem"
	"github.com/Atelier-Epita/intranet/services/finance/internal/access"
	"github.com/Atelier-Epita/intranet/services/finance/internal/einvoice"
)

func (h *Handler) received() docs[einvoice.Received] {
	return docs[einvoice.Received]{h: h, load: h.EInvoicing.Load, read: can[einvoice.Received](h, access.ReceivedRead),
		notFound: problem.NotFound("received_invoice_not_found", "received invoice not found"), caps: receivedCaps}
}

func (h *Handler) registerReceived(g *gin.RouterGroup) {
	d, process := h.received(), can[einvoice.Received](h, access.ReceivedProcess)
	g.GET("", h.listReceived)
	g.GET("/:id", d.get)
	g.POST("/:id/answer", change(d, http.StatusOK, required, process, h.EInvoicing.Decide))
	g.POST("/:id/purchase", change(d, http.StatusOK, required, process, h.attachReceived))
}

type attachInput struct {
	PurchaseID string `json:"purchase_id"`
}

// attachReceived also requires what attaching an invoice to the purchase by hand requires.
func (h *Handler) attachReceived(ctx context.Context, r einvoice.Received, in attachInput) (einvoice.Received, error) {
	if !ids.Valid(in.PurchaseID) {
		return r, problem.Validation(map[string]string{"purchase_id": "invalid"})
	}
	p, err := h.Purchases.Load(ctx, in.PurchaseID)
	if err == nil {
		err = hidden(h.canReadPurchase(ctx, p), h.purchases().notFound)
	}
	if err == nil {
		err = h.authz(ctx).Check(ctx, access.PurchaseApprove, p.ARN(), p.Parents()...)
	}
	if err != nil {
		return r, err
	}
	return h.EInvoicing.Attach(ctx, r, p)
}

func (h *Handler) listReceived(c *gin.Context) {
	limit, after, order, ok := httpx.SortParams(c, einvoice.Sorts)
	var q struct {
		Status string `form:"status" binding:"max=200"`
		Q      string `form:"q" binding:"max=100"`
	}
	if !ok || !httpx.BindQuery(c, &q) {
		return
	}
	ctx := c.Request.Context()
	scope, err := h.Authz.Lookup(ctx, access.ReceivedRead)
	if err == nil && !scope.All {
		err = problem.Forbidden("permission denied")
	}
	if err != nil {
		httpx.Fail(c, err)
		return
	}
	items, err := h.EInvoicing.List(ctx, einvoice.Filter{Order: order, Statuses: statuses(q.Status), Query: q.Q}, after, limit+1)
	h.received().sendPage(c, items, err, limit, order)
}

// platformStatus answers the readers of the settings.
func (h *Handler) platformStatus(c *gin.Context) {
	ctx := c.Request.Context()
	if err := h.canReadSettings(ctx); err != nil {
		httpx.Fail(c, err)
		return
	}
	st, err := h.EInvoicing.Status(ctx)
	httpx.Write(c, http.StatusOK, st, err)
}

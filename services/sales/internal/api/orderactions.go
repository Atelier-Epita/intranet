package api

import (
	"net/http"

	"github.com/gin-gonic/gin"

	"github.com/Atelier-Epita/intranet/pkg/httpx"
	"github.com/Atelier-Epita/intranet/services/sales/internal/order"
)

type statusInput struct {
	Status string `json:"status" binding:"required,max=32"`
}

func (h *Handler) registerOrderActions(g *gin.RouterGroup) {
	g.POST("/:id/status", func(c *gin.Context) {
		var in statusInput
		if !httpx.BindJSON(c, &in) {
			return
		}
		if o, ok := h.loadOrder(c, order.TransitionPermission(in.Status)); ok {
			o, err := h.Orders.ChangeStatus(c.Request.Context(), o, in.Status)
			if err == nil {
				h.syncStock(c, o)
			}
			h.sendOrder(c, http.StatusOK, o, err)
		}
	})
	g.POST("/:id/quote", func(c *gin.Context) {
		if o, ok := h.loadOrder(c, order.PermUpdate); ok {
			o, err := h.Orders.GenerateQuote(c.Request.Context(), o)
			h.sendOrder(c, http.StatusCreated, o, err)
		}
	})
	g.POST("/:id/invoices", func(c *gin.Context) {
		var in order.InvoiceRequest
		if !httpx.BindJSON(c, &in) {
			return
		}
		if o, ok := h.loadOrder(c, order.PermUpdate); ok {
			o, err := h.Orders.GenerateInvoice(c.Request.Context(), o, in)
			h.sendOrder(c, http.StatusCreated, o, err)
		}
	})
	g.POST("/:id/lines/:line/receipt", func(c *gin.Context) {
		var in order.ReceiptInput
		if !httpx.BindJSON(c, &in) {
			return
		}
		if o, ok := h.loadOrder(c, order.PermUpdate); ok {
			o, err := h.Orders.Receive(c.Request.Context(), o, c.Param("line"), in)
			h.sendOrder(c, http.StatusOK, o, err)
		}
	})
	g.GET("/:id/revisions", func(c *gin.Context) {
		if o, ok := h.loadOrder(c, order.PermRead); ok {
			rs, err := h.Orders.Revisions(c.Request.Context(), o)
			respond(c, http.StatusOK, gin.H{"items": rs}, err)
		}
	})
}

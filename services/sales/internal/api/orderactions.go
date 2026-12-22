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
	g.POST("/:id/status", bind(func(c *gin.Context, in statusInput) {
		if o, ok := h.loadOrder(c, order.TransitionPermission(in.Status)); ok {
			o, err := h.Orders.ChangeStatus(c.Request.Context(), o, in.Status)
			if err == nil {
				h.syncStock(c, o)
			}
			h.sendOrder(c, http.StatusOK, o, err)
		}
	}))
	g.POST("/:id/quote", func(c *gin.Context) {
		if o, ok := h.loadOrder(c, order.PermUpdate); ok {
			o, err := h.Orders.GenerateQuote(c.Request.Context(), o)
			h.sendOrder(c, http.StatusCreated, o, err)
		}
	})
	g.POST("/:id/invoices", bind(func(c *gin.Context, in order.InvoiceRequest) {
		if o, ok := h.loadOrder(c, order.PermUpdate); ok {
			o, err := h.Orders.GenerateInvoice(c.Request.Context(), o, in)
			h.sendOrder(c, http.StatusCreated, o, err)
		}
	}))
	g.POST("/:id/lines/:line/receipt", bind(func(c *gin.Context, in order.ReceiptInput) {
		if o, ok := h.loadOrder(c, order.PermUpdate); ok {
			o, err := h.Orders.Receive(c.Request.Context(), o, c.Param("line"), in)
			h.sendOrder(c, http.StatusOK, o, err)
		}
	}))
	g.GET("/:id/revisions", func(c *gin.Context) {
		if o, ok := h.loadOrder(c, order.PermRead); ok {
			rs, err := h.Orders.Revisions(c.Request.Context(), o)
			httpx.Write(c, http.StatusOK, listOf(rs), err)
		}
	})
}

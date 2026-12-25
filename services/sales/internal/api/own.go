package api

import (
	"time"

	"github.com/gin-gonic/gin"

	"github.com/Atelier-Epita/intranet/pkg/httpx"
	"github.com/Atelier-Epita/intranet/pkg/principal"
)

// ownOrder is what a user reads of an order they created without sales.order.read: nothing about the
// customer, which its subject, notes, lines and amounts are about.
type ownOrder struct {
	ID          string     `json:"id"`
	Number      string     `json:"number"`
	SiteID      string     `json:"site_id"`
	Status      string     `json:"status"`
	CreatedAt   time.Time  `json:"created_at"`
	ConfirmedAt *time.Time `json:"confirmed_at,omitempty"`
}

// myOrders lists the orders created by the caller.
func (h *Handler) myOrders(c *gin.Context) {
	limit, after, ok := httpx.PageParams(c)
	if !ok {
		return
	}
	ctx := c.Request.Context()
	orders, err := h.Orders.OfUser(ctx, principal.FromContext(ctx).SessionUserID(), after, limit+1)
	out := make([]ownOrder, len(orders))
	for i, o := range orders {
		out[i] = ownOrder{ID: o.ID, Number: o.Number, SiteID: o.SiteID, Status: o.Status, CreatedAt: o.CreatedAt, ConfirmedAt: o.ConfirmedAt}
	}
	httpx.WritePage(c, out, err, limit, func(o ownOrder) string { return o.ID })
}

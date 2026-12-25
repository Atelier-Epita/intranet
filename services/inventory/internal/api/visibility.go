package api

import (
	"context"
	"slices"
	"strings"

	"github.com/gin-gonic/gin"

	"github.com/Atelier-Epita/intranet/pkg/authzclient"
	"github.com/Atelier-Epita/intranet/pkg/httpx"
	"github.com/Atelier-Epita/intranet/services/inventory/internal/history"
	"github.com/Atelier-Epita/intranet/services/inventory/internal/item"
)

// visibility tells what the caller sees of the items they read: the purchase and unit cost with the
// right to read costs or to edit the item, who holds or took the stock with the right to adjust or reserve it.
type visibility struct{ costs, stock authzclient.Scope }

func (h *Handler) visibility(ctx context.Context) (visibility, error) {
	var v visibility
	for perm, scope := range map[string]*authzclient.Scope{PermUpdate: &v.costs, PermReadCost: &v.costs, PermStockAdjust: &v.stock, PermStockReserve: &v.stock} {
		s, err := h.Authz.Lookup(ctx, perm)
		if err != nil {
			return visibility{}, err
		}
		*scope = scope.Union(s)
	}
	return v, nil
}

func covers(s authzclient.Scope, site, project, id string) bool {
	return s.All || slices.Contains(s.Sites, site) || project != "" && slices.Contains(s.Projects, project) || slices.Contains(s.IDs, id)
}

func (v visibility) seesCosts(it item.Item) bool {
	return covers(v.costs, it.SiteID, it.ProjectID, it.ID)
}

func (v visibility) seesStock(it item.Item) bool {
	return covers(v.stock, it.SiteID, it.ProjectID, it.ID)
}

func (v visibility) item(it item.Item) item.Item {
	if !v.seesCosts(it) {
		it.Purchase, it.UnitCost = nil, nil
	}
	if !v.seesStock(it) {
		it.Reservations = nil
	}
	return it
}

func (v visibility) items(items []item.Item) []item.Item {
	for i := range items {
		items[i] = v.item(items[i])
	}
	return items
}

// movement hides parts of a movement of it.
func (v visibility) movement(it item.Item, m item.StockMovedData) item.StockMovedData {
	if !v.seesCosts(it) {
		m.UnitCost = nil
	}
	if !v.seesStock(it) {
		m.Reference, m.Reason = "", ""
	}
	return m
}

// entry removes from an event of the timeline of it what the item and its movements hide.
func (v visibility) entry(it item.Item, e history.Entry) {
	if !v.seesCosts(it) {
		delete(e.Data, "purchase")
		delete(e.Data, "unit_cost")
	}
	if strings.HasPrefix(e.Type, "inventory.stock.") && !v.seesStock(it) {
		for _, k := range []string{"key", "requested", "held", "released", "reference", "reason"} {
			delete(e.Data, k)
		}
	}
}

// replyWith returns a function writing the results of a write once hide applied. The write is done: when
// authz fails, everything is hidden instead of failing.
func replyWith[T any](h *Handler, c *gin.Context, status int, hide func(visibility, T) T) func(T, error) {
	return func(out T, err error) {
		if err == nil {
			v, _ := h.visibility(c.Request.Context())
			out = hide(v, out)
		}
		httpx.Write(c, status, out, err)
	}
}

func (h *Handler) replyItem(c *gin.Context, status int) func(item.Item, error) {
	return replyWith(h, c, status, visibility.item)
}

func (h *Handler) replyMoved(c *gin.Context, status int) func(item.Moved, error) {
	return replyWith(h, c, status, func(v visibility, m item.Moved) item.Moved {
		return item.Moved{Item: v.item(m.Item), Movement: v.movement(m.Item, m.Movement)}
	})
}

func (h *Handler) replyReserved(c *gin.Context, status int) func(item.Reserved, error) {
	return replyWith(h, c, status, func(v visibility, r item.Reserved) item.Reserved {
		r.Item = v.item(r.Item)
		return r
	})
}

// readItem loads :id, checks that the caller may read it, and returns what they see of it.
func (h *Handler) readItem(c *gin.Context) (item.Item, visibility, bool) {
	it, ok := h.loadItem(c, PermRead)
	if !ok {
		return it, visibility{}, false
	}
	v, ok := h.sees(c)
	return it, v, ok
}

// sees returns what the caller sees, or fails the request.
func (h *Handler) sees(c *gin.Context) (visibility, bool) {
	v, err := h.visibility(c.Request.Context())
	if err != nil {
		httpx.Fail(c, err)
	}
	return v, err == nil
}

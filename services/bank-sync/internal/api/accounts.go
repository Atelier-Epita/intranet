package api

import (
	"net/http"
	"time"

	"github.com/gin-gonic/gin"

	"github.com/Atelier-Epita/intranet/pkg/httpx"
	"github.com/Atelier-Epita/intranet/pkg/pagination"
	"github.com/Atelier-Epita/intranet/pkg/problem"
	"github.com/Atelier-Epita/intranet/services/bank-sync/internal/bank"
	"github.com/Atelier-Epita/intranet/services/bank-sync/internal/store"
)

var errAccountNotFound = problem.NotFound("account_not_found", "account not found")

func (h *Handler) listAccounts(c *gin.Context) {
	p, ok := params(c)
	if !ok {
		return
	}
	site := c.Query("site")
	scope, ok := h.scope(c, site)
	if !ok {
		return
	}
	ctx := c.Request.Context()
	f := bank.AccountFilter{Scope: scope, Site: site, Connection: c.Query("connection"), Status: c.Query("status")}
	items, err := h.Bank.Accounts(ctx, f, after(p), p.Limit+1)
	if err != nil {
		httpx.Fail(c, err)
		return
	}
	if !h.audited(c, listRecord(ctx, "bank.account.list", site, map[string]string{"connection": f.Connection})) {
		return
	}
	page(c, items, p.Limit, func(v bank.Account) pagination.Cursor { return pagination.Cursor{ID: v.ID} })
}

func (h *Handler) getAccount(c *gin.Context) {
	ctx := c.Request.Context()
	a, err := h.Bank.Account(ctx, c.Param("id"))
	if err == nil {
		err = readable(h.Authz.Check(ctx, PermRead, a.ARN(), bank.SiteARN(a.SiteID)), errAccountNotFound)
	}
	if err != nil {
		httpx.Fail(c, err)
		return
	}
	if h.audited(c, store.Record(ctx, "bank.account.read", a.ARN().String())) {
		c.JSON(http.StatusOK, a)
	}
}

func (h *Handler) listTransactions(c *gin.Context) {
	p, ok := params(c)
	if !ok {
		return
	}
	var cursor *bank.TxCursor
	if p.After != nil {
		if _, err := time.Parse(time.DateOnly, p.After.Key); err != nil {
			httpx.Fail(c, problem.BadRequest("invalid_cursor", "cursor is malformed"))
			return
		}
		cursor = &bank.TxCursor{BookingDate: p.After.Key, ID: p.After.ID}
	}
	site := c.Query("site")
	scope, ok := h.scope(c, site)
	if !ok {
		return
	}
	ctx := c.Request.Context()
	f := bank.TxFilter{Scope: scope, Site: site, Account: c.Query("account"), From: c.Query("from"), To: c.Query("to"),
		Direction: c.Query("direction")}
	items, err := h.Bank.Transactions(ctx, f, cursor, p.Limit+1)
	if err != nil {
		httpx.Fail(c, err)
		return
	}
	if !h.audited(c, listRecord(ctx, "bank.transaction.list", site, map[string]string{"account": f.Account})) {
		return
	}
	page(c, items, p.Limit, func(v bank.Transaction) pagination.Cursor {
		return pagination.Cursor{ID: v.ID, Key: v.BookingDate}
	})
}

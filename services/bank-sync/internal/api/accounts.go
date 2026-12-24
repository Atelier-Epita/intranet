package api

import (
	"net/http"
	"time"

	"github.com/gin-gonic/gin"

	"github.com/Atelier-Epita/intranet/pkg/arn"
	"github.com/Atelier-Epita/intranet/pkg/httpx"
	"github.com/Atelier-Epita/intranet/pkg/pagination"
	"github.com/Atelier-Epita/intranet/pkg/problem"
	"github.com/Atelier-Epita/intranet/services/bank-sync/internal/bank"
)

func (h *Handler) listAccounts(c *gin.Context) {
	limit, after, ok := httpx.PageParams(c)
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
	items, err := h.Bank.Accounts(ctx, f, after, limit+1)
	err = h.audited(ctx, err, h.listRecord(ctx, "bank.account.list", site, map[string]string{"connection": f.Connection}))
	httpx.WritePage(c, items, err, limit, func(v bank.Account) string { return v.ID })
}

func (h *Handler) getAccount(c *gin.Context) {
	ctx := c.Request.Context()
	a, err := h.Bank.Account(ctx, c.Param("id"))
	if err == nil {
		err = readable(h.Authz.Check(ctx, PermRead, a.ARN(), arn.Site(a.SiteID)), bank.ErrAccountNotFound)
	}
	err = h.audited(ctx, err, h.Bank.Store.Record(ctx, "bank.account.read", a.ARN().String()))
	httpx.Write(c, http.StatusOK, a, err)
}

func (h *Handler) listTransactions(c *gin.Context) {
	p, err := pagination.Parse(c.Query("limit"), c.Query("cursor"))
	if err != nil {
		httpx.Fail(c, err)
		return
	}
	order, err := bank.TxSorts.Parse(c.Query("sort"), p.After)
	if err != nil {
		httpx.Fail(c, err)
		return
	}
	if order == nil && p.After != nil {
		if _, err := time.Parse(time.DateOnly, p.After.Key); err != nil {
			httpx.Fail(c, problem.BadRequest("invalid_cursor", "cursor is malformed"))
			return
		}
	}
	site := c.Query("site")
	scope, ok := h.scope(c, site)
	if !ok {
		return
	}
	ctx := c.Request.Context()
	f := bank.TxFilter{Order: order, Scope: scope, Site: site, Account: c.Query("account"), From: c.Query("from"), To: c.Query("to"),
		Direction: c.Query("direction")}
	items, err := h.Bank.Transactions(ctx, f, p.After, p.Limit+1)
	err = h.audited(ctx, err, h.listRecord(ctx, "bank.transaction.list", site, map[string]string{"account": f.Account}))
	if err != nil {
		httpx.Fail(c, err)
		return
	}
	if order != nil {
		httpx.WriteSorted(c, items, nil, p.Limit, order, nil)
		return
	}
	c.JSON(http.StatusOK, pagination.NewPage(items, p.Limit, func(v bank.Transaction) pagination.Cursor {
		return pagination.Cursor{ID: v.ID, Key: v.BookingDate}
	}))
}

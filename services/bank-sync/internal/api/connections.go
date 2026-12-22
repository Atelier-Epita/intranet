package api

import (
	"net/http"
	"time"

	"github.com/gin-gonic/gin"

	"github.com/Atelier-Epita/intranet/pkg/arn"
	"github.com/Atelier-Epita/intranet/pkg/httpx"
	"github.com/Atelier-Epita/intranet/pkg/problem"
	"github.com/Atelier-Epita/intranet/services/bank-sync/internal/bank"
)

func (h *Handler) listConnections(c *gin.Context) {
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
	items, err := h.Bank.Connections(ctx, bank.ConnectionFilter{Scope: scope, Site: site, Status: c.Query("status")}, after, limit+1)
	err = h.audited(ctx, err, h.listRecord(ctx, "bank.connection.list", site, nil))
	httpx.WritePage(c, items, err, limit, func(v bank.Connection) string { return v.ID })
}

func (h *Handler) createConnection(c *gin.Context) {
	var in bank.Input
	if !httpx.BindJSON(c, &in) {
		return
	}
	if in.SiteID == "" {
		httpx.Fail(c, problem.Validation(map[string]string{"site_id": "required"}))
		return
	}
	ctx := c.Request.Context()
	if err := h.Authz.Check(ctx, PermManage, arn.Site(in.SiteID)); err != nil {
		httpx.Fail(c, err)
		return
	}
	conn, err := h.Bank.Create(ctx, in)
	httpx.Write(c, http.StatusCreated, conn, err)
}

// load returns the connection of the path when the caller holds perm on its site; plain denials of
// reads are reported as not found.
func (h *Handler) load(c *gin.Context, perm string) (bank.Connection, bool) {
	ctx := c.Request.Context()
	conn, err := h.Bank.Connection(ctx, c.Param("id"))
	if err == nil {
		err = h.Authz.Check(ctx, perm, arn.Site(conn.SiteID))
		if perm == PermRead {
			err = readable(err, bank.ErrConnNotFound)
		}
	}
	if err != nil {
		httpx.Fail(c, err)
		return conn, false
	}
	return conn, true
}

func (h *Handler) getConnection(c *gin.Context) {
	conn, ok := h.load(c, PermRead)
	if !ok {
		return
	}
	ctx := c.Request.Context()
	err := h.audited(ctx, nil, h.Bank.Store.Record(ctx, "bank.connection.read", conn.ARN().String()))
	httpx.Write(c, http.StatusOK, conn, err)
}

func (h *Handler) deleteConnection(c *gin.Context) {
	if conn, ok := h.load(c, PermManage); ok {
		httpx.NoContent(c, h.Bank.Delete(c.Request.Context(), conn))
	}
}

// callback completes the consent flow. The bank redirects the browser to the web callback page,
// which calls this endpoint with the code and state it received.
func (h *Handler) callback(c *gin.Context) {
	conn, ok := h.load(c, PermManage)
	if !ok {
		return
	}
	if c.Query("error") != "" {
		httpx.Fail(c, problem.BadRequest("authorisation_failed", "the bank did not grant access"))
		return
	}
	conn, err := h.Bank.Callback(c.Request.Context(), conn, c.Query("code"), c.Query("state"))
	httpx.Write(c, http.StatusOK, conn, err)
}

// reconnect starts a new consent for an expiring, expired or rejected connection.
func (h *Handler) reconnect(c *gin.Context) {
	if conn, ok := h.load(c, PermManage); ok {
		conn, err := h.Bank.Reconnect(c.Request.Context(), conn)
		httpx.Write(c, http.StatusOK, conn, err)
	}
}

// backfill imports the history of a connection since a date.
func (h *Handler) backfill(c *gin.Context) {
	conn, ok := h.load(c, PermManage)
	if !ok {
		return
	}
	var in struct {
		From string `json:"from" binding:"required"`
	}
	if !httpx.BindJSON(c, &in) {
		return
	}
	from, err := time.Parse(time.DateOnly, in.From)
	if err != nil {
		httpx.Fail(c, problem.Validation(map[string]string{"from": "date"}))
		return
	}
	res, err := h.Bank.Backfill(c.Request.Context(), conn, from)
	httpx.Write(c, http.StatusOK, res, err)
}

func (h *Handler) sync(c *gin.Context) {
	if conn, ok := h.load(c, PermManage); ok {
		res, err := h.Bank.Sync(c.Request.Context(), conn)
		httpx.Write(c, http.StatusOK, res, err)
	}
}

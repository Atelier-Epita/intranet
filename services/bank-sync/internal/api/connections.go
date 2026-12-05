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

var errConnNotFound = problem.NotFound("connection_not_found", "connection not found")

func (h *Handler) listConnections(c *gin.Context) {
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
	items, err := h.Bank.Connections(ctx, bank.ConnectionFilter{Scope: scope, Site: site, Status: c.Query("status")}, after(p), p.Limit+1)
	if err != nil {
		httpx.Fail(c, err)
		return
	}
	if !h.audited(c, listRecord(ctx, "bank.connection.list", site, nil)) {
		return
	}
	page(c, items, p.Limit, func(v bank.Connection) pagination.Cursor { return pagination.Cursor{ID: v.ID} })
}

func (h *Handler) createConnection(c *gin.Context) {
	var in bank.Input
	if !httpx.BindJSON(c, &in) {
		return
	}
	ctx := c.Request.Context()
	if in.SiteID == "" {
		httpx.Fail(c, problem.Validation(map[string]string{"site_id": "required"}))
		return
	}
	if err := h.Authz.Check(ctx, PermManage, bank.SiteARN(in.SiteID)); err != nil {
		httpx.Fail(c, err)
		return
	}
	conn, err := h.Bank.Create(ctx, in)
	if err != nil {
		httpx.Fail(c, err)
		return
	}
	c.JSON(http.StatusCreated, conn)
}

// load returns the connection of the path when the caller holds perm on its site; plain denials of
// reads are reported as not found.
func (h *Handler) load(c *gin.Context, perm string) (bank.Connection, bool) {
	ctx := c.Request.Context()
	conn, err := h.Bank.Connection(ctx, c.Param("id"))
	if err == nil {
		err = h.Authz.Check(ctx, perm, bank.SiteARN(conn.SiteID))
		if perm == PermRead {
			err = readable(err, errConnNotFound)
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
	if !ok || !h.audited(c, store.Record(c.Request.Context(), "bank.connection.read", conn.ARN().String())) {
		return
	}
	c.JSON(http.StatusOK, conn)
}

func (h *Handler) deleteConnection(c *gin.Context) {
	conn, ok := h.load(c, PermManage)
	if !ok {
		return
	}
	if err := h.Bank.Delete(c.Request.Context(), conn); err != nil {
		httpx.Fail(c, err)
		return
	}
	c.Status(http.StatusNoContent)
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
	if err != nil {
		httpx.Fail(c, err)
		return
	}
	c.JSON(http.StatusOK, conn)
}

// reconnect starts a new consent for an expiring, expired or rejected connection.
func (h *Handler) reconnect(c *gin.Context) {
	conn, ok := h.load(c, PermManage)
	if !ok {
		return
	}
	conn, err := h.Bank.Reconnect(c.Request.Context(), conn)
	if err != nil {
		httpx.Fail(c, err)
		return
	}
	c.JSON(http.StatusOK, conn)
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
	if err != nil {
		httpx.Fail(c, err)
		return
	}
	c.JSON(http.StatusOK, res)
}

func (h *Handler) sync(c *gin.Context) {
	conn, ok := h.load(c, PermManage)
	if !ok {
		return
	}
	res, err := h.Bank.Sync(c.Request.Context(), conn)
	if err != nil {
		httpx.Fail(c, err)
		return
	}
	c.JSON(http.StatusOK, res)
}

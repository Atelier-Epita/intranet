// Package api exposes the audit query API.
package api

import (
	"context"
	"net/http"
	"time"

	"github.com/gin-gonic/gin"

	"github.com/Atelier-Epita/intranet/pkg/arn"
	"github.com/Atelier-Epita/intranet/pkg/audit"
	"github.com/Atelier-Epita/intranet/pkg/authzclient"
	"github.com/Atelier-Epita/intranet/pkg/httpx"
	"github.com/Atelier-Epita/intranet/pkg/pagination"
	"github.com/Atelier-Epita/intranet/pkg/principal"
	"github.com/Atelier-Epita/intranet/pkg/problem"
	"github.com/Atelier-Epita/intranet/services/audit/internal/store"
)

// Permission required to read audit records.
const Permission = "audit.record.read"

// Reader queries records.
type Reader interface {
	Query(ctx context.Context, f store.Filter, limit int) ([]audit.Record, error)
	Get(ctx context.Context, id string) (audit.Record, bool, error)
	Own(ctx context.Context, userID, before string, limit int) ([]audit.Record, error)
}

// Handler serves the API.
type Handler struct {
	Store Reader
	Authz authzclient.Authorizer
}

// collection is the ARN covering every audit record.
var collection = arn.New("audit", arn.Wildcard, "record", arn.Wildcard)

// Register mounts routes under /v1/audit.
func (h *Handler) Register(r gin.IRouter) {
	r.GET("/v1/audit/me/records", principal.RequireUser(), h.own)
	g := r.Group("/v1/audit", h.authorize)
	g.GET("/records", h.list)
	g.GET("/records/:id", h.get)
}

func (h *Handler) authorize(c *gin.Context) {
	if err := h.Authz.Check(c.Request.Context(), Permission, collection); err != nil {
		httpx.Fail(c, err)
		return
	}
	c.Next()
}

type listQuery struct {
	ActorID  string    `form:"actor_id" binding:"omitempty,max=64"`
	Resource string    `form:"resource" binding:"omitempty,max=256"`
	Action   string    `form:"action" binding:"omitempty,max=96"`
	From     time.Time `form:"from" time_format:"2006-01-02T15:04:05Z07:00"`
	To       time.Time `form:"to" time_format:"2006-01-02T15:04:05Z07:00"`
	Limit    string    `form:"limit"`
	Cursor   string    `form:"cursor"`
}

func (h *Handler) list(c *gin.Context) {
	var q listQuery
	if !httpx.BindQuery(c, &q) {
		return
	}
	p, err := pagination.Parse(q.Limit, q.Cursor)
	if err != nil {
		httpx.Fail(c, err)
		return
	}
	f := store.Filter{ActorID: q.ActorID, Resource: q.Resource, Action: q.Action, From: q.From, To: q.To}
	if p.After != nil {
		f.Before = p.After.ID
	}
	recs, err := h.Store.Query(c.Request.Context(), f, p.Limit+1)
	if err != nil {
		httpx.Fail(c, problem.Unavailable("audit store unavailable").Wrap(err))
		return
	}
	c.JSON(http.StatusOK, pagination.NewPage(recs, p.Limit, func(r audit.Record) pagination.Cursor {
		return pagination.Cursor{ID: r.ID}
	}))
}

type verified struct {
	audit.Record
	Verified bool `json:"verified"`
}

func (h *Handler) get(c *gin.Context) {
	rec, found, err := h.Store.Get(c.Request.Context(), c.Param("id"))
	switch {
	case !found && err == nil:
		httpx.Fail(c, problem.NotFound("audit_record_not_found", "audit record not found"))
	case err != nil && found:
		httpx.Fail(c, problem.Conflict("audit_verification_failed", "record failed cryptographic verification").Wrap(err))
	case err != nil:
		httpx.Fail(c, problem.Unavailable("audit store unavailable").Wrap(err))
	default:
		c.JSON(http.StatusOK, verified{Record: rec, Verified: true})
	}
}

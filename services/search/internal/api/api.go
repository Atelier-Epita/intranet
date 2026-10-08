// Package api exposes the search REST API: the query endpoint of the main search bar and the
// admin reindex trigger.
package api

import (
	"context"
	"net/http"
	"strconv"
	"strings"
	"unicode/utf8"

	"github.com/gin-gonic/gin"

	"github.com/Atelier-Epita/intranet/pkg/arn"
	"github.com/Atelier-Epita/intranet/pkg/httpx"
	"github.com/Atelier-Epita/intranet/pkg/pagination"
	"github.com/Atelier-Epita/intranet/pkg/principal"
	"github.com/Atelier-Epita/intranet/pkg/problem"
	"github.com/Atelier-Epita/intranet/services/search/internal/access"
	"github.com/Atelier-Epita/intranet/services/search/internal/index"
	"github.com/Atelier-Epita/intranet/services/search/internal/model"
	"github.com/Atelier-Epita/intranet/services/search/internal/store"
)

// Query limits.
const (
	MinQuery     = 2
	MaxQuery     = 200
	DefaultLimit = 10
	MaxLimit     = 20
)

// Authorizer asks authz for decisions and scopes.
type Authorizer interface {
	access.Authz
	Check(ctx context.Context, permission string, target arn.ARN, parents ...arn.ARN) error
}

// Searcher runs queries.
type Searcher interface {
	Search(ctx context.Context, q index.Query) (index.Page, error)
}

// Jobs holds the reindex job.
type Jobs interface {
	Request(ctx context.Context) (store.Job, error)
	Get(ctx context.Context) (store.Job, error)
}

// Handler serves the API.
type Handler struct {
	Index Searcher
	Jobs  Jobs
	Authz Authorizer
}

// Register mounts the routes under /v1/search.
func (h *Handler) Register(r gin.IRouter) {
	g := r.Group("/v1/search", principal.RequireAuth())
	g.GET("", h.search)
	g.GET("/reindex", h.reindexStatus)
	g.POST("/reindex", h.reindex)
}

// page is the API answer of a search.
type page struct {
	Items      []model.Result `json:"items"`
	NextCursor string         `json:"next_cursor,omitempty"`
}

// parseTypes validates the comma-separated `types` parameter (every type when empty).
func parseTypes(raw string) ([]string, bool) {
	if strings.TrimSpace(raw) == "" {
		return model.Types, true
	}
	var out []string
	seen := map[string]bool{}
	for _, t := range strings.Split(raw, ",") {
		t = strings.TrimSpace(t)
		if !model.ValidType(t) {
			return nil, false
		}
		if !seen[t] {
			seen[t] = true
			out = append(out, t)
		}
	}
	return out, true
}

// parseLimit returns the limit (default 10, values above 20 capped).
func parseLimit(raw string) (int, bool) {
	if raw == "" {
		return DefaultLimit, true
	}
	n, err := strconv.Atoi(raw)
	if err != nil || n < 1 {
		return 0, false
	}
	return min(n, MaxLimit), true
}

func (h *Handler) search(c *gin.Context) {
	q := strings.Join(strings.Fields(c.Query("q")), " ")
	bad := map[string]string{}
	if n := utf8.RuneCountInString(q); n < MinQuery || n > MaxQuery {
		bad["q"] = "length"
	}
	types, ok := parseTypes(c.Query("types"))
	if !ok {
		bad["types"] = "oneof"
	}
	limit, ok := parseLimit(c.Query("limit"))
	if !ok {
		bad["limit"] = "min"
	}
	if len(bad) > 0 {
		httpx.Fail(c, problem.Validation(bad))
		return
	}
	after, err := pagination.Decode(c.Query("cursor"))
	if err != nil {
		httpx.Fail(c, err)
		return
	}
	ctx := c.Request.Context()
	filters, err := access.Filters(ctx, h.Authz, types)
	if err != nil {
		httpx.Fail(c, err)
		return
	}
	res, err := h.Index.Search(ctx, index.Query{Text: q, Filters: filters, Limit: limit, After: after})
	if err != nil {
		httpx.Fail(c, err)
		return
	}
	out := page{Items: res.Items}
	if out.Items == nil {
		out.Items = []model.Result{}
	}
	if res.Next != nil {
		out.NextCursor = res.Next.Encode()
	}
	c.JSON(http.StatusOK, out)
}

// allowed checks the reindex permission (organization settings).
func (h *Handler) allowed(c *gin.Context) bool {
	if err := h.Authz.Check(c.Request.Context(), access.PermReindex, store.OrganizationARN); err != nil {
		httpx.Fail(c, err)
		return false
	}
	return true
}

func (h *Handler) reindex(c *gin.Context) {
	if !h.allowed(c) {
		return
	}
	j, err := h.Jobs.Request(c.Request.Context())
	if err != nil {
		httpx.Fail(c, err)
		return
	}
	c.JSON(http.StatusAccepted, j)
}

func (h *Handler) reindexStatus(c *gin.Context) {
	if !h.allowed(c) {
		return
	}
	j, err := h.Jobs.Get(c.Request.Context())
	if err != nil {
		httpx.Fail(c, err)
		return
	}
	c.JSON(http.StatusOK, j)
}

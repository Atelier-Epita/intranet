package httpx

import (
	"net/http"

	"github.com/gin-gonic/gin"

	"github.com/Atelier-Epita/intranet/pkg/pagination"
)

// PageParams parses the limit and cursor query parameters of a list sorted by ID; after is the last
// ID seen ("" on the first page). It fails the request and returns false when they are invalid.
func PageParams(c *gin.Context) (limit int, after string, ok bool) {
	p, err := pagination.Parse(c.Query("limit"), c.Query("cursor"))
	if err != nil {
		Fail(c, err)
		return 0, "", false
	}
	if p.After != nil {
		after = p.After.ID
	}
	return p.Limit, after, true
}

// SortParams parses the limit, cursor and sort query parameters of a list; order is nil and after set
// for a list sorted by ID (no sort asked). It fails the request and returns false when one is invalid.
func SortParams(c *gin.Context, by pagination.Sortable) (limit int, after string, order *pagination.Order, ok bool) {
	p, err := pagination.Parse(c.Query("limit"), c.Query("cursor"))
	if err == nil {
		order, err = by.Parse(c.Query("sort"), p.After)
	}
	if err != nil {
		Fail(c, err)
		return 0, "", nil, false
	}
	if order == nil && p.After != nil {
		after = p.After.ID
	}
	return p.Limit, after, order, true
}

// WriteSorted is WritePage for a list read in the given order.
func WriteSorted[T any](c *gin.Context, items []T, err error, limit int, order *pagination.Order, id func(T) string) {
	if err != nil || order == nil {
		WritePage(c, items, err, limit, id)
		return
	}
	page := pagination.Page[T]{Items: items[:min(len(items), limit)]}
	if page.Items == nil {
		page.Items = []T{}
	}
	if order.Next != nil {
		page.NextCursor = order.Next.Encode()
	}
	c.JSON(http.StatusOK, page)
}

// WritePage answers a page of a list sorted by ID, given up to limit+1 items, or fails with err.
func WritePage[T any](c *gin.Context, items []T, err error, limit int, id func(T) string) {
	if err != nil {
		Fail(c, err)
		return
	}
	c.JSON(http.StatusOK, pagination.NewPage(items, limit, func(v T) pagination.Cursor { return pagination.Cursor{ID: id(v)} }))
}

// Write answers v as JSON with status, or fails with err.
func Write(c *gin.Context, status int, v any, err error) {
	if err != nil {
		Fail(c, err)
		return
	}
	c.JSON(status, v)
}

// NoContent answers 204, or fails with err.
func NoContent(c *gin.Context, err error) {
	if err != nil {
		Fail(c, err)
		return
	}
	c.Status(http.StatusNoContent)
}

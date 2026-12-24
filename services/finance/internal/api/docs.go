package api

import (
	"context"
	"net/http"

	"github.com/gin-gonic/gin"

	"github.com/Atelier-Epita/intranet/pkg/arn"
	"github.com/Atelier-Epita/intranet/pkg/httpx"
	"github.com/Atelier-Epita/intranet/pkg/pagination"
	"github.com/Atelier-Epita/intranet/pkg/problem"
	"github.com/Atelier-Epita/intranet/services/finance/internal/layout"
	"github.com/Atelier-Epita/intranet/services/finance/internal/valid"
)

// document is a site-scoped resource, optionally of a project.
type document interface {
	ARN() arn.ARN
	Parents() []arn.ARN
}

// guard decides whether the caller may act on a document.
type guard[T document] func(ctx context.Context, doc T) error

// can is the guard requiring perm on the document.
func can[T document](h *Handler, perm string) guard[T] {
	return func(ctx context.Context, doc T) error {
		return h.authz(ctx).Check(ctx, perm, doc.ARN(), doc.Parents()...)
	}
}

// docs builds the routes of one type of document. They answer the document with the caller's
// capabilities.
type docs[T document] struct {
	h    *Handler
	load func(ctx context.Context, id string) (T, error)
	// read guards every route; its denials are reported as notFound.
	read     guard[T]
	notFound error
	caps     planFunc[T]
}

// find loads the document of the path and applies the read guard, then allow (nil: read only).
func (d docs[T]) find(c *gin.Context, allow guard[T]) (T, bool) {
	ctx := c.Request.Context()
	doc, err := d.load(ctx, c.Param("id"))
	if err == nil {
		err = hidden(d.read(ctx, doc), d.notFound)
	}
	if err == nil && allow != nil {
		err = allow(ctx, doc)
	}
	if err != nil {
		httpx.Fail(c, err)
		return doc, false
	}
	return doc, true
}

// edited returns the document a form was opened from, the zero value for a new one. The caller must
// be able to read it: its files are printed.
func (d docs[T]) edited(ctx context.Context, id string) (T, error) {
	var zero T
	if id == "" {
		return zero, nil
	}
	doc, err := d.load(ctx, id)
	if err == nil {
		err = hidden(d.read(ctx, doc), d.notFound)
	}
	if err != nil {
		return zero, err
	}
	return doc, nil
}

// tryPrint applies the query parameters that try another layout, to drafts only: an issued document
// keeps the layout it was issued with.
func tryPrint(c *gin.Context, p *layout.Print, draft bool) bool {
	next, set, invalid := p.Override(c.Request.URL.Query())
	err := problem.Invalid(invalid)
	if err == nil && set && !draft {
		err = problem.Conflict("print_frozen", "only drafts can be printed in another layout")
	}
	if err != nil {
		httpx.Fail(c, err)
		return false
	}
	*p = next
	return true
}

// send writes doc, or fails with err.
func (d docs[T]) send(c *gin.Context, status int, doc T, err error) {
	if err != nil {
		httpx.Fail(c, err)
		return
	}
	one := []T{doc}
	withCaps(d.h, c.Request.Context(), one, d.caps)
	c.JSON(status, one[0])
}

// sendPage writes a page of documents fetched with limit+1, or fails with err.
func (d docs[T]) sendPage(c *gin.Context, items []T, err error, limit int, order *pagination.Order) {
	if err == nil {
		withCaps(d.h, c.Request.Context(), items[:min(len(items), limit)], d.caps)
	}
	httpx.WriteSorted(c, items, err, limit, order, func(doc T) string { return doc.ARN().Leaf().ID })
}

func (d docs[T]) get(c *gin.Context) {
	if doc, ok := d.find(c, nil); ok {
		d.send(c, http.StatusOK, doc, nil)
	}
}

// act is the route of an action without body.
func (d docs[T]) act(allow guard[T], do func(context.Context, T) (T, error)) gin.HandlerFunc {
	return func(c *gin.Context) {
		if doc, ok := d.find(c, allow); ok {
			doc, err := do(c.Request.Context(), doc)
			d.send(c, http.StatusOK, doc, err)
		}
	}
}

func (d docs[T]) remove(allow guard[T], do func(context.Context, T) error) gin.HandlerFunc {
	return func(c *gin.Context) {
		if doc, ok := d.find(c, allow); ok {
			httpx.NoContent(c, do(c.Request.Context(), doc))
		}
	}
}

// body tells whether an action needs one.
type body bool

const (
	required body = true
	optional body = false
)

// change is the route of an action with a JSON body, answering status.
func change[T document, In any](d docs[T], status int, b body, allow guard[T], do func(context.Context, T, In) (T, error)) gin.HandlerFunc {
	return func(c *gin.Context) {
		var in In
		if (b == required || c.Request.ContentLength > 0) && !httpx.BindJSON(c, &in) {
			return
		}
		if doc, ok := d.find(c, allow); ok {
			doc, err := do(c.Request.Context(), doc, in)
			d.send(c, status, doc, err)
		}
	}
}

// create is the creation route: the guard applies to the prepared document, not stored yet.
func create[T document, In any](d docs[T], allow guard[T], prepare func(context.Context, In) (T, error), store func(context.Context, T, In) (T, error)) gin.HandlerFunc {
	return func(c *gin.Context) {
		var in In
		if !httpx.BindJSON(c, &in) {
			return
		}
		ctx := c.Request.Context()
		doc, err := prepare(ctx, in)
		if err == nil {
			err = allow(ctx, doc)
		}
		if err == nil {
			doc, err = store(ctx, doc, in)
		}
		d.send(c, http.StatusCreated, doc, err)
	}
}

// move guards an update moving a document between projects (or out of one): the caller must also
// be allowed on moved, the document in its new project. Invalid projects are left to validation.
func move[T document](ctx context.Context, allow guard[T], moved T, from, to string) error {
	if from == to || !valid.OptionalID(to) {
		return nil
	}
	return allow(ctx, moved)
}

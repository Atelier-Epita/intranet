package api

import (
	"context"
	"net/http"

	"github.com/gin-gonic/gin"

	"github.com/Atelier-Epita/intranet/pkg/authzclient"
	"github.com/Atelier-Epita/intranet/pkg/httpx"
	"github.com/Atelier-Epita/intranet/pkg/problem"
	"github.com/Atelier-Epita/intranet/services/finance/internal/esign"
)

// signable are the signature commands of a type of document.
type signable[T document] struct {
	request  func(context.Context, T, esign.Input) (T, error)
	refresh  func(context.Context, T) (T, error)
	withdraw func(context.Context, T) (T, error)
	current  func(T) *esign.Request
}

// registerSignature mounts /:id/signature. Requests are made by a signed-in user: the Atelier
// signs in their name.
func registerSignature[T document](g *gin.RouterGroup, d docs[T], svc *esign.Service, allow guard[T], s signable[T]) {
	g.POST("/:id/signature", change(d, http.StatusOK, optional, allow, func(ctx context.Context, doc T, in esign.Input) (T, error) {
		if session(ctx) == "" {
			return doc, problem.Forbidden("signatures are requested by a signed-in user")
		}
		return s.request(ctx, doc, in)
	}))
	g.GET("/:id/signature", func(c *gin.Context) {
		if doc, ok := d.find(c, allow); ok {
			st, err := svc.Status(c.Request.Context(), s.current(doc))
			c.Header("Cache-Control", "no-store")
			httpx.Write(c, http.StatusOK, st, err)
		}
	})
	g.POST("/:id/signature/refresh", d.act(nil, s.refresh))
	g.DELETE("/:id/signature", d.act(allow, s.withdraw))
}

// either allows what one of the guards allows; the answer is the first denial.
func either[T document](a, b guard[T]) guard[T] {
	return func(ctx context.Context, doc T) error {
		err := a(ctx, doc)
		if err != nil && authzclient.Denied(err) && b(ctx, doc) == nil {
			return nil
		}
		return err
	}
}

// preview is the route rendering the PDF of a form not saved yet: allow applies to the prepared
// document, as for its creation.
func preview[T document, In any](allow guard[T], prepare func(context.Context, In) (T, error), render func(context.Context, T) ([]byte, error)) gin.HandlerFunc {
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
		var b []byte
		if err == nil {
			b, err = render(ctx, doc)
		}
		if err != nil {
			httpx.Fail(c, err)
			return
		}
		c.Header("Cache-Control", "no-store")
		c.Header("Content-Disposition", `inline; filename="preview.pdf"`)
		c.Data(http.StatusOK, "application/pdf", b)
	}
}

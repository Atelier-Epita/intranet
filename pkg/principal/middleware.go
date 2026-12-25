package principal

import (
	"errors"

	"github.com/gin-gonic/gin"

	"github.com/Atelier-Epita/intranet/pkg/httpx"
	"github.com/Atelier-Epita/intranet/pkg/problem"
)

var errDelegated = errors.New("principal: delegated tokens are for authz lookups only")

// Middleware verifies the principal header and stores the principal in the request context.
// Requests without header are anonymous; invalid tokens are rejected.
func Middleware(v *Verifier) gin.HandlerFunc {
	return func(c *gin.Context) {
		p := Anonymous(c.ClientIP(), c.GetHeader("X-Request-Id"))
		if tok := c.GetHeader(Header); tok != "" {
			var err error
			p, err = v.Verify(tok)
			if err == nil && p.Kind == KindDelegated {
				err = errDelegated
			}
			if err != nil {
				httpx.Fail(c, problem.Unauthorized("invalid principal token").Wrap(err))
				return
			}
		}
		ctx := WithToken(WithContext(c.Request.Context(), p), c.GetHeader(Header))
		c.Request = c.Request.WithContext(ctx)
		c.Next()
	}
}

// RequireAuth rejects anonymous requests.
func RequireAuth() gin.HandlerFunc {
	return func(c *gin.Context) {
		if !FromContext(c.Request.Context()).Authenticated() {
			httpx.Fail(c, problem.Unauthorized("authentication required"))
			return
		}
		c.Next()
	}
}

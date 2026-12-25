package principal

import (
	"github.com/gin-gonic/gin"

	"github.com/Atelier-Epita/intranet/pkg/httpx"
	"github.com/Atelier-Epita/intranet/pkg/problem"
)

// RequireUser only lets signed-in users through, not API keys nor services: it guards the routes giving
// callers their own data, which need no permission.
func RequireUser() gin.HandlerFunc {
	return func(c *gin.Context) {
		p := FromContext(c.Request.Context())
		switch {
		case !p.Authenticated():
			httpx.Fail(c, problem.Unauthorized("authentication required"))
		case p.SessionUserID() == "":
			httpx.Fail(c, problem.Forbidden("a user session is required"))
		default:
			c.Next()
		}
	}
}

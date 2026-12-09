// Package api wires the gateway HTTP surface: /v1/auth/* handlers, identity
// resolution, edge protections and the reverse proxy.
package api

import (
	"context"
	"log/slog"
	"net/http"
	"strings"
	"time"

	"github.com/gin-gonic/gin"

	"github.com/Atelier-Epita/intranet/pkg/gen/authz/v1/authzv1connect"
	"github.com/Atelier-Epita/intranet/pkg/httpx"
	"github.com/Atelier-Epita/intranet/pkg/principal"
	"github.com/Atelier-Epita/intranet/pkg/problem"
	"github.com/Atelier-Epita/intranet/services/gateway/internal/apikey"
	gwconfig "github.com/Atelier-Epita/intranet/services/gateway/internal/config"
	"github.com/Atelier-Epita/intranet/services/gateway/internal/edge"
	"github.com/Atelier-Epita/intranet/services/gateway/internal/events"
	"github.com/Atelier-Epita/intranet/services/gateway/internal/oidcauth"
	"github.com/Atelier-Epita/intranet/services/gateway/internal/proxy"
	"github.com/Atelier-Epita/intranet/services/gateway/internal/pubcache"
	"github.com/Atelier-Epita/intranet/services/gateway/internal/ratelimit"
	"github.com/Atelier-Epita/intranet/services/gateway/internal/session"
)

// CookieName is the session cookie.
const CookieName = "atl_session"

// DevUserID is the fixed Keycloak-like ID of the dev login user.
const DevUserID = "00000000-0000-4000-8000-000000000001"

// AdminModeHeader enables admin mode when set to "1".
const AdminModeHeader = "X-Atl-Admin-Mode"

// OIDC is the identity provider client (oidcauth.Provider).
type OIDC interface {
	AuthURL(ctx context.Context, state, nonce, verifier string) (string, error)
	Exchange(ctx context.Context, code, verifier, nonce string) (oidcauth.Identity, error)
	Refresh(ctx context.Context, t oidcauth.Tokens) (oidcauth.Tokens, error)
	Revoke(ctx context.Context, refresh string) error
	EndSessionURL(ctx context.Context, idToken string) string
	VerifyAccess(ctx context.Context, raw string, audiences []string) (oidcauth.Access, error)
}

// Gateway holds the dependencies of the HTTP handlers.
type Gateway struct {
	Cfg      gwconfig.Config
	Sessions *session.Store
	OIDC     OIDC // nil when OIDC is not configured
	Signer   *principal.Signer
	Authz    authzv1connect.AuthzServiceClient
	APIKeys  *apikey.Authenticator
	Limiter  *ratelimit.Limiter
	Cache    *pubcache.Cache
	Proxy    *proxy.Proxy
	Events   *events.Async
	Log      *slog.Logger
}

// Register installs the middlewares, the /v1/auth routes and the proxy fallback.
func (g *Gateway) Register(e *gin.Engine) {
	origins := edge.NewOrigins(g.Cfg.WebOrigins)
	e.Use(
		edge.SecurityHeaders(g.Cfg.IsProduction()),
		edge.CORS(origins),
		edge.CanonicalPath(),
		edge.BodyLimit(g.Cfg.MaxBodyBytes),
		edge.CSRF(origins),
		g.identity,
		g.Limiter.Middleware(),
		g.auditAPIKey,
	)
	a := e.Group("/v1/auth")
	a.GET("/config", g.config)
	a.GET("/login", g.login)
	a.GET("/callback", g.callback)
	a.GET("/step-up", g.devStepUp)
	a.POST("/step-up/challenge", g.stepUpChallenge)
	a.POST("/step-up/verify", g.stepUpVerify)
	a.GET("/me", g.me)
	a.POST("/logout", g.logout)
	a.POST("/dev-login", g.devLogin)
	e.NoRoute(g.requireRoute, g.Cache.Middleware(), g.Proxy.Handler)
}

// requireRoute answers 404 outside proxied areas and 401 for protected ones.
func (g *Gateway) requireRoute(c *gin.Context) {
	p := c.Request.URL.Path
	switch {
	case !strings.HasPrefix(p, "/v1/") || strings.HasPrefix(p, "/v1/auth/"):
		httpx.Fail(c, problem.NotFound("not_found", "no such endpoint"))
	case strings.HasPrefix(p, "/v1/public/"):
		c.Next()
	case !principal.FromContext(c.Request.Context()).Authenticated():
		httpx.Fail(c, problem.Unauthorized("authentication required"))
	default:
		c.Next()
	}
}

func (g *Gateway) setCookie(c *gin.Context, id string, maxAge time.Duration) {
	// Secure is only false in development; config enforces it elsewhere.
	http.SetCookie(c.Writer, &http.Cookie{ //nolint:gosec // see above
		Name: CookieName, Value: id, Path: "/", HttpOnly: true, Secure: g.Cfg.CookieSecure,
		SameSite: http.SameSiteLaxMode, MaxAge: int(maxAge.Seconds()),
	})
}

func (g *Gateway) clearCookie(c *gin.Context) {
	http.SetCookie(c.Writer, &http.Cookie{ //nolint:gosec // Secure is enforced outside development
		Name: CookieName, Value: "", Path: "/", HttpOnly: true, Secure: g.Cfg.CookieSecure,
		SameSite: http.SameSiteLaxMode, MaxAge: -1,
	})
}

// webURL returns an absolute URL of the web app for a relative path.
func (g *Gateway) webURL(path string) string { return g.Cfg.WebURL + path }

// SafeRedirect only accepts relative /app paths (open redirect protection).
func SafeRedirect(v string) string {
	if v == "/app" {
		return v
	}
	for _, p := range []string{"/app/", "/app?", "/app#"} {
		if strings.HasPrefix(v, p) && !strings.ContainsAny(v, "\\\r\n\t") && !strings.Contains(v, "//") {
			return v
		}
	}
	return "/app"
}

// unavailable builds a 503 problem with a specific code.
func unavailable(code, detail string, err error) *problem.Problem {
	p := problem.Unavailable(detail).Wrap(err)
	p.Code = code
	return p
}

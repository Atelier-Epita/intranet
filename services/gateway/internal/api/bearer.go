package api

import (
	"errors"
	"regexp"
	"strings"

	"github.com/gin-gonic/gin"

	"github.com/Atelier-Epita/intranet/pkg/httpx"
	"github.com/Atelier-Epita/intranet/pkg/principal"
	"github.com/Atelier-Epita/intranet/pkg/problem"
	"github.com/Atelier-Epita/intranet/services/gateway/internal/apikey"
	"github.com/Atelier-Epita/intranet/services/gateway/internal/oidcauth"
	"github.com/Atelier-Epita/intranet/services/gateway/internal/session"
)

var jwtFormat = regexp.MustCompile(`^[A-Za-z0-9_-]+\.[A-Za-z0-9_-]+\.[A-Za-z0-9_-]+$`)

// bearerPrincipal authenticates an Authorization header: an API key, an OAuth access token issued for
// an accepted audience (MCP connectors) or, with dev login, a dev session ID. Bearer principals never
// carry a step-up ACR: sensitive operations stay browser-only.
func (g *Gateway) bearerPrincipal(c *gin.Context, header, ip string) (principal.Principal, bool) {
	raw, ok := strings.CutPrefix(header, "Bearer ")
	if !ok {
		httpx.Fail(c, problem.Unauthorized("unsupported authorization scheme"))
		return principal.Principal{}, false
	}
	raw = strings.TrimSpace(raw)
	switch {
	case apikey.LooksLike(raw):
		return g.apiKeyPrincipal(c, raw, ip)
	case jwtFormat.MatchString(raw) && g.OIDC != nil && len(g.Cfg.OAuthAudiences) > 0:
		return g.accessTokenPrincipal(c, raw, ip)
	case g.Cfg.DevLoginEnabled():
		return g.devSessionPrincipal(c, raw, ip)
	}
	return g.apiKeyPrincipal(c, raw, ip)
}

func (g *Gateway) accessTokenPrincipal(c *gin.Context, raw, ip string) (principal.Principal, bool) {
	a, err := g.OIDC.VerifyAccess(c.Request.Context(), raw, g.Cfg.OAuthAudiences)
	switch {
	case errors.Is(err, oidcauth.ErrInvalidAccessToken):
		g.authFailure(c, ip, "gateway.oauth.authenticate", map[string]string{"reason": "invalid"}, "invalid access token")
		return principal.Principal{}, false
	case err != nil:
		httpx.Fail(c, unavailable("idp_unavailable", "identity provider unavailable", err))
		return principal.Principal{}, false
	}
	return principal.Principal{ID: a.Subject, Kind: principal.KindUser}, true
}

func (g *Gateway) devSessionPrincipal(c *gin.Context, raw, ip string) (principal.Principal, bool) {
	s, err := g.Sessions.Get(c.Request.Context(), raw)
	switch {
	case errors.Is(err, session.ErrNotFound):
		g.authFailure(c, ip, "gateway.session.bearer", map[string]string{"reason": "invalid"}, "invalid bearer token")
		return principal.Principal{}, false
	case err != nil:
		httpx.Fail(c, unavailable("session_unavailable", "session store unavailable", err))
		return principal.Principal{}, false
	}
	return principal.Principal{ID: s.UserID, Kind: principal.KindUser}, true
}

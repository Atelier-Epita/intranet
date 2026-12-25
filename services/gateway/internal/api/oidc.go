package api

import (
	"errors"
	"net/http"
	"net/url"

	"github.com/gin-gonic/gin"
	"golang.org/x/oauth2"

	"github.com/Atelier-Epita/intranet/pkg/httpx"
	"github.com/Atelier-Epita/intranet/pkg/problem"
	"github.com/Atelier-Epita/intranet/services/gateway/internal/events"
	"github.com/Atelier-Epita/intranet/services/gateway/internal/session"
)

// loginFailedPath is the web page shown after a failed login.
const loginFailedPath = "/login?error=login_failed"

func oidcDisabled() *problem.Problem {
	return problem.NotFound("oidc_disabled", "OIDC login is not configured")
}

// login starts the Authorization Code + PKCE flow, or opens the web login page when only the
// dev login exists.
func (g *Gateway) login(c *gin.Context) {
	if g.OIDC == nil && g.Cfg.DevLoginEnabled() {
		c.Redirect(http.StatusFound, g.webURL("/login?redirect="+url.QueryEscape(SafeRedirect(c.Query("redirect")))))
		return
	}
	if g.OIDC == nil {
		httpx.Fail(c, oidcDisabled())
		return
	}
	ctx := c.Request.Context()
	state, nonce, verifier := session.NewID(), session.NewID(), oauth2.GenerateVerifier()
	f := session.Flow{Verifier: verifier, Nonce: nonce, Redirect: SafeRedirect(c.Query("redirect")), Browser: loginBrowser(c)}
	if err := g.Sessions.SaveFlow(ctx, state, f, g.Cfg.FlowTTL); err != nil {
		httpx.Fail(c, unavailable("session_unavailable", "session store unavailable", err))
		return
	}
	u, err := g.OIDC.AuthURL(ctx, state, nonce, verifier)
	if err != nil {
		httpx.Fail(c, unavailable("idp_unavailable", "identity provider unavailable", err))
		return
	}
	g.setCookie(c, LoginCookie, f.Browser, "/v1/auth", g.Cfg.FlowTTL)
	c.Redirect(http.StatusFound, u)
}

// loginBrowser returns the login cookie of the browser, so that logins started in several tabs all
// complete, or a new one.
func loginBrowser(c *gin.Context) string {
	if v := cookie(c, LoginCookie); len(v) == len(session.NewID()) {
		return v
	}
	return session.NewID()
}

// callback completes the flow, rotates the session and redirects to the web app.
func (g *Gateway) callback(c *gin.Context) {
	if g.OIDC == nil {
		httpx.Fail(c, oidcDisabled())
		return
	}
	ctx := c.Request.Context()
	f, err := g.Sessions.TakeFlow(ctx, c.Query("state"))
	if err != nil {
		if !errors.Is(err, session.ErrNotFound) {
			httpx.Fail(c, unavailable("session_unavailable", "session store unavailable", err))
			return
		}
		g.loginFailed(c, "invalid_state")
		return
	}
	// The flow must come back to the browser that started it: otherwise an attacker could sign a
	// victim in to the attacker's account.
	if f.Browser == "" || !equal(cookie(c, LoginCookie), f.Browser) {
		g.loginFailed(c, "invalid_state")
		return
	}
	if c.Query("error") != "" || c.Query("code") == "" {
		g.loginFailed(c, "provider_error")
		return
	}
	id, err := g.OIDC.Exchange(ctx, c.Query("code"), f.Verifier, f.Nonce)
	if err != nil {
		g.Log.WarnContext(ctx, "oidc exchange failed", "err", err)
		g.loginFailed(c, "exchange_failed")
		return
	}
	// The ACR and the time of the provider are left out: only the step-up of the gateway sets them, whatever
	// the names the realm gives to its own levels.
	s := &session.Session{
		UserID: id.Subject, DisplayName: id.Name, Email: id.Email, AvatarURL: id.Picture, Locale: id.Locale,
		Method:      session.MethodOIDC,
		AccessToken: id.Tokens.Access, RefreshToken: id.Tokens.Refresh, IDToken: id.Tokens.ID, TokenExpiry: id.Tokens.Expiry,
	}
	if !g.startSession(c, s) {
		return
	}
	c.Redirect(http.StatusFound, g.webURL(f.Redirect))
}

// startSession replaces any current session by s (rotation) and sets the cookie.
func (g *Gateway) startSession(c *gin.Context, s *session.Session) bool {
	ctx := c.Request.Context()
	_ = g.Sessions.Delete(ctx, cookie(c, CookieName))
	if err := g.Sessions.Create(ctx, s); err != nil {
		httpx.Fail(c, unavailable("session_unavailable", "session store unavailable", err))
		return false
	}
	g.setSession(c, s)
	g.sessionEvent(c, events.SessionCreated, s.UserID, s.Method, "", false)
	return true
}

func (g *Gateway) loginFailed(c *gin.Context, why string) {
	g.sessionEvent(c, events.SessionFailed, "", session.MethodOIDC, why, false)
	c.Redirect(http.StatusFound, g.webURL(loginFailedPath))
}

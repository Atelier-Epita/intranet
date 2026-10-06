package api

import (
	"context"
	"crypto/sha256"
	"crypto/subtle"
	"net/http"
	"time"

	"connectrpc.com/connect"
	"github.com/gin-gonic/gin"

	authzv1 "github.com/Atelier-Epita/intranet/pkg/gen/authz/v1"
	"github.com/Atelier-Epita/intranet/pkg/httpx"
	"github.com/Atelier-Epita/intranet/pkg/principal"
	"github.com/Atelier-Epita/intranet/pkg/problem"
	"github.com/Atelier-Epita/intranet/services/gateway/internal/events"
	"github.com/Atelier-Epita/intranet/services/gateway/internal/ratelimit"
	"github.com/Atelier-Epita/intranet/services/gateway/internal/session"
)

// AuthConfig tells the web app which login methods are available.
type AuthConfig struct {
	DevLogin bool `json:"dev_login"`
	OIDC     bool `json:"oidc"`
}

func (g *Gateway) config(c *gin.Context) {
	c.JSON(http.StatusOK, AuthConfig{DevLogin: g.Cfg.DevLoginEnabled(), OIDC: g.OIDC != nil})
}

// Me is the current user profile and effective permissions.
type Me struct {
	ID           string   `json:"id"`
	DisplayName  string   `json:"display_name"`
	Email        string   `json:"email"`
	AvatarURL    string   `json:"avatar_url,omitempty"`
	Locale       string   `json:"locale"`
	Permissions  []string `json:"permissions"`
	CanAdminMode bool     `json:"can_admin_mode"`
}

func currentSession(c *gin.Context) *session.Session {
	s, _ := c.Get(ctxSession)
	sess, _ := s.(*session.Session)
	return sess
}

func (g *Gateway) me(c *gin.Context) {
	s := currentSession(c)
	if s == nil {
		httpx.Fail(c, problem.Unauthorized("no active session"))
		return
	}
	ctx := c.Request.Context()
	res, err := g.Authz.EffectivePermissions(ctx, connect.NewRequest(&authzv1.EffectivePermissionsRequest{
		PrincipalToken: principal.TokenFromContext(ctx),
	}))
	if err != nil {
		httpx.Fail(c, unavailable("authz_unavailable", "authorization service unavailable", err))
		return
	}
	locale := s.Locale
	if locale == "" {
		locale = "fr"
	}
	perms := res.Msg.GetPermissions()
	if perms == nil {
		perms = []string{}
	}
	c.JSON(http.StatusOK, Me{
		ID: s.UserID, DisplayName: s.DisplayName, Email: s.Email, AvatarURL: s.AvatarURL, Locale: locale,
		Permissions: perms, CanAdminMode: res.Msg.GetCanAdminMode(),
	})
}

// LogoutResult carries the identity provider logout URL the browser should visit.
type LogoutResult struct {
	EndSessionURL string `json:"end_session_url"`
}

func (g *Gateway) logout(c *gin.Context) {
	g.clearCookie(c)
	s := currentSession(c)
	if s == nil {
		c.Status(http.StatusNoContent)
		return
	}
	ctx := c.Request.Context()
	if err := g.Sessions.Delete(ctx, s.ID); err != nil {
		httpx.Fail(c, unavailable("session_unavailable", "session store unavailable", err))
		return
	}
	g.sessionEvent(c, events.SessionEnded, s.UserID, s.Method, "logout", false)
	if s.Method != session.MethodOIDC || g.OIDC == nil {
		c.Status(http.StatusNoContent)
		return
	}
	rctx, cancel := context.WithTimeout(ctx, 3*time.Second)
	defer cancel()
	if err := g.OIDC.Revoke(rctx, s.RefreshToken); err != nil {
		g.Log.WarnContext(ctx, "refresh token revocation failed", "err", err)
	}
	if u := g.OIDC.EndSessionURL(ctx, s.IDToken); u != "" {
		c.JSON(http.StatusOK, LogoutResult{EndSessionURL: u})
		return
	}
	c.Status(http.StatusNoContent)
}

// DevLoginInput is the dev login body.
type DevLoginInput struct {
	Username string `json:"username" binding:"required,max=128"`
	Password string `json:"password" binding:"required,max=128"`
}

func equal(a, b string) bool {
	ha, hb := sha256.Sum256([]byte(a)), sha256.Sum256([]byte(b))
	return subtle.ConstantTimeCompare(ha[:], hb[:]) == 1
}

func (g *Gateway) devLogin(c *gin.Context) {
	if !g.Cfg.DevLoginEnabled() {
		httpx.Fail(c, problem.NotFound("dev_login_disabled", "dev login is disabled"))
		return
	}
	var in DevLoginInput
	if !httpx.BindJSON(c, &in) {
		return
	}
	userOK, passOK := equal(in.Username, g.Cfg.DevUsername), equal(in.Password, g.Cfg.DevPassword)
	if !userOK || !passOK {
		g.sessionEvent(c, events.SessionFailed, "", session.MethodDev, "invalid_credentials", false)
		if res := g.Limiter.AuthFailure(c.Request.Context(), c.ClientIP()); !res.Allowed {
			ratelimit.Reject(c, res)
			return
		}
		p := problem.Unauthorized("invalid username or password")
		p.Code = "invalid_credentials"
		httpx.Fail(c, p)
		return
	}
	s := &session.Session{
		UserID: DevUserID, DisplayName: "Admin", Email: "admin@atelier.localhost", Locale: "fr",
		Method: session.MethodDev, ACR: g.Cfg.OIDC.StepUpACR, AuthTime: time.Now().UTC(),
	}
	if g.startSession(c, s, false) {
		c.Status(http.StatusNoContent)
	}
}

package api

import (
	"context"
	"errors"
	"net/http"
	"strings"
	"time"

	"github.com/gin-gonic/gin"

	"github.com/Atelier-Epita/intranet/pkg/audit"
	"github.com/Atelier-Epita/intranet/pkg/httpx"
	"github.com/Atelier-Epita/intranet/pkg/principal"
	"github.com/Atelier-Epita/intranet/pkg/problem"
	"github.com/Atelier-Epita/intranet/services/gateway/internal/apikey"
	"github.com/Atelier-Epita/intranet/services/gateway/internal/events"
	"github.com/Atelier-Epita/intranet/services/gateway/internal/oidcauth"
	"github.com/Atelier-Epita/intranet/services/gateway/internal/ratelimit"
	"github.com/Atelier-Epita/intranet/services/gateway/internal/session"
)

// DeviceAgentPrefix is the only path prefix device-owned API keys may call.
const DeviceAgentPrefix = "/v1/devices/agent/"

const (
	ctxSession = "atl.session"
	ctxAPIKey  = "atl.apikey"
	// refreshAhead renews access tokens shortly before they expire.
	refreshAhead = 30 * time.Second
)

// identity strips client identity headers, authenticates the caller (API key or
// session cookie) and forwards a freshly signed principal token.
func (g *Gateway) identity(c *gin.Context) {
	r := c.Request
	admin := r.Header.Get(AdminModeHeader) == "1"
	for k := range r.Header {
		if strings.HasPrefix(http.CanonicalHeaderKey(k), "X-Atl-") {
			r.Header.Del(k)
		}
	}
	ip, rid := c.ClientIP(), c.GetString(httpx.RequestIDKey)
	p := principal.Anonymous(ip, rid)
	if h := r.Header.Get("Authorization"); h != "" {
		var ok bool
		if p, ok = g.bearerPrincipal(c, h, ip); !ok {
			return
		}
	} else if ck, err := r.Cookie(CookieName); err == nil && ck.Value != "" {
		s, err := g.Sessions.Get(r.Context(), ck.Value)
		switch {
		case errors.Is(err, session.ErrNotFound):
			g.clearCookie(c)
		case err != nil:
			httpx.Fail(c, unavailable("session_unavailable", "session store unavailable", err))
			return
		default:
			if s = g.refresh(c, s); s != nil {
				p = principal.Principal{ID: s.UserID, Kind: principal.KindUser, ACR: s.ACR, AuthTime: s.AuthTime}
				c.Set(ctxSession, s)
			}
		}
	}
	p.IP, p.RequestID = ip, rid
	p.AdminMode = admin && p.Authenticated()
	tok, err := g.Signer.Sign(p)
	if err != nil {
		httpx.Fail(c, problem.Internal(err))
		return
	}
	r.Header.Set(principal.Header, tok)
	c.Request = r.WithContext(principal.WithToken(principal.WithContext(r.Context(), p), tok))
	c.Next()
}

// apiKeyPrincipal authenticates a bearer API key; it fails the request and returns false on error.
func (g *Gateway) apiKeyPrincipal(c *gin.Context, raw, ip string) (principal.Principal, bool) {
	p, key, err := g.APIKeys.Authenticate(c.Request.Context(), raw, ip)
	if err == nil && p.OwnerKind == principal.OwnerDevice && !strings.HasPrefix(c.Request.URL.Path, DeviceAgentPrefix) {
		httpx.Fail(c, problem.Forbidden("device API keys may only call the device agent API"))
		return p, false
	}
	if err == nil {
		c.Set(ctxAPIKey, key)
		return p, true
	}
	if errors.Is(err, apikey.ErrUnavailable) {
		httpx.Fail(c, unavailable("authz_unavailable", "authorization service unavailable", err))
		return p, false
	}
	refs := map[string]string{"reason": reason(err)}
	if key.ID != "" {
		refs["key_id"] = key.ID
	}
	detail := "invalid API key"
	if errors.Is(err, apikey.ErrIPNotAllowed) {
		detail = "API key not allowed from this address"
	}
	g.authFailure(c, ip, "gateway.apikey.authenticate", refs, detail)
	return p, false
}

// authFailure audits a denied bearer credential, counts it against the per-IP failure limit and
// fails the request with 401 (or 429 once the limit is reached).
func (g *Gateway) authFailure(c *gin.Context, ip, action string, refs map[string]string, detail string) {
	actor := principal.Anonymous(ip, c.GetString(httpx.RequestIDKey))
	rec := audit.New(principal.WithContext(c.Request.Context(), actor), events.Source, action, "", audit.Denied)
	for _, k := range []string{"key_id", "reason"} {
		if v, ok := refs[k]; ok {
			rec = rec.WithRef(k, v)
		}
	}
	g.Events.Audit(rec)
	if res := g.Limiter.AuthFailure(c.Request.Context(), ip); !res.Allowed {
		ratelimit.Reject(c, res)
		return
	}
	httpx.Fail(c, problem.Unauthorized(detail))
}

func reason(err error) string {
	switch {
	case errors.Is(err, apikey.ErrExpired):
		return "expired"
	case errors.Is(err, apikey.ErrIPNotAllowed):
		return "ip_not_allowed"
	}
	return "invalid"
}

// refresh renews OIDC tokens close to expiry; it returns nil when the session ended.
func (g *Gateway) refresh(c *gin.Context, s *session.Session) *session.Session {
	if s.Method != session.MethodOIDC || g.OIDC == nil || s.RefreshToken == "" ||
		time.Until(s.TokenExpiry) > refreshAhead {
		return s
	}
	ctx := c.Request.Context()
	if !g.Sessions.TryLock(ctx, "refresh", s.ID, 10*time.Second) {
		return s
	}
	t, err := g.OIDC.Refresh(ctx, oidcauth.Tokens{Access: s.AccessToken, Refresh: s.RefreshToken, ID: s.IDToken, Expiry: s.TokenExpiry})
	if err != nil {
		if !oidcauth.IsInvalidGrant(err) {
			g.Log.WarnContext(ctx, "token refresh failed, keeping session", "err", err)
			return s
		}
		_ = g.Sessions.Delete(ctx, s.ID)
		g.clearCookie(c)
		g.sessionEvent(c, events.SessionEnded, s.UserID, s.Method, "refresh_failed", false)
		return nil
	}
	s.AccessToken, s.RefreshToken, s.IDToken, s.TokenExpiry = t.Access, t.Refresh, t.ID, t.Expiry
	if err := g.Sessions.Save(ctx, s); err != nil {
		g.Log.WarnContext(ctx, "session save after refresh failed", "err", err)
	}
	return s
}

// auditAPIKey emits an audit record for every request authenticated with an API key.
func (g *Gateway) auditAPIKey(c *gin.Context) {
	c.Next()
	v, ok := c.Get(ctxAPIKey)
	if !ok {
		return
	}
	key := v.(apikey.Key)
	outcome := audit.Success
	switch st := c.Writer.Status(); {
	case st == http.StatusUnauthorized || st == http.StatusForbidden:
		outcome = audit.Denied
	case st >= http.StatusBadRequest:
		outcome = audit.Failure
	}
	ctx := context.WithoutCancel(c.Request.Context())
	rec := audit.New(ctx, events.Source, "gateway.apikey.request", "", outcome).
		WithRef("key_id", key.ID).WithRef("method", c.Request.Method).WithRef("path", c.Request.URL.Path)
	g.Events.Audit(rec)
}

// sessionEvent publishes a session event and the matching audit record.
func (g *Gateway) sessionEvent(c *gin.Context, typ, userID string, m session.Method, why string, stepUp bool) {
	p := principal.Anonymous(c.ClientIP(), c.GetString(httpx.RequestIDKey))
	if userID != "" {
		p.ID, p.Kind = userID, principal.KindUser
	}
	ctx := principal.WithContext(context.WithoutCancel(c.Request.Context()), p)
	g.Events.Session(ctx, typ, events.SessionData{
		UserID: userID, IP: p.IP, UserAgent: c.Request.UserAgent(), Method: string(m), Reason: why, StepUp: stepUp,
	})
	outcome, action := audit.Success, "gateway.session.create"
	switch typ {
	case events.SessionFailed:
		outcome, action = audit.Denied, "gateway.session.login"
	case events.SessionEnded:
		action = "gateway.session.end"
	}
	rec := audit.New(ctx, events.Source, action, "", outcome).WithRef("method", string(m))
	if why != "" {
		rec = rec.WithRef("reason", why)
	}
	g.Events.Audit(rec)
}

// Package api serves the MCP endpoint (stateless Streamable HTTP) and its OAuth protected resource
// metadata (RFC 9728).
package api

import (
	"net/http"
	"net/url"
	"strings"

	"github.com/gin-gonic/gin"
	sdkauth "github.com/modelcontextprotocol/go-sdk/auth"
	"github.com/modelcontextprotocol/go-sdk/mcp"
	"github.com/modelcontextprotocol/go-sdk/oauthex"

	"github.com/Atelier-Epita/intranet/pkg/httpx"
	"github.com/Atelier-Epita/intranet/pkg/problem"
	"github.com/Atelier-Epita/intranet/services/mcp/internal/config"
)

// Handler wires the MCP routes.
type Handler struct {
	Cfg    config.Config
	Server *mcp.Server
	Verify sdkauth.TokenVerifier
}

// Register installs /mcp and the metadata documents.
func (h *Handler) Register(e *gin.Engine) {
	meta := gin.WrapH(sdkauth.ProtectedResourceMetadataHandler(h.metadata()))
	e.GET("/.well-known/oauth-protected-resource", meta)
	if p := h.path(); p != "" {
		e.GET("/.well-known/oauth-protected-resource"+p, meta)
	}
	mcpHandler := mcp.NewStreamableHTTPHandler(func(*http.Request) *mcp.Server { return h.Server },
		&mcp.StreamableHTTPOptions{Stateless: true, JSONResponse: true})
	bearer := sdkauth.RequireBearerToken(h.Verify, &sdkauth.RequireBearerTokenOptions{
		ResourceMetadataURL: h.Cfg.MetadataURL(), Scopes: h.challengeScopes(),
	})
	e.Any(h.endpoint(), h.origin, forward, gin.WrapH(bearer(mcpHandler)))
}

func (h *Handler) metadata() *oauthex.ProtectedResourceMetadata {
	m := &oauthex.ProtectedResourceMetadata{
		Resource: h.Cfg.ResourceURL, ScopesSupported: h.Cfg.Scopes, BearerMethodsSupported: []string{"header"},
		ResourceName: "Atelier intranet", ResourceDocumentation: h.Cfg.DocsURL,
	}
	if h.Cfg.IssuerURL != "" {
		m.AuthorizationServers = []string{h.Cfg.IssuerURL}
	}
	return m
}

// challengeScopes are only advertised when OAuth is enabled (API keys have no scopes).
func (h *Handler) challengeScopes() []string {
	if h.Cfg.IssuerURL == "" {
		return nil
	}
	return h.Cfg.Scopes
}

func (h *Handler) path() string {
	u, _ := url.Parse(h.Cfg.ResourceURL)
	return strings.TrimSuffix(u.Path, "/")
}

// endpoint is the local route of the resource; a proxy may serve it under another public path.
func (h *Handler) endpoint() string {
	if p := h.path(); p != "" {
		return p
	}
	return "/mcp"
}

// origin rejects browser requests from unknown origins (DNS rebinding protection).
func (h *Handler) origin(c *gin.Context) {
	o := c.GetHeader("Origin")
	if o == "" {
		c.Next()
		return
	}
	for _, a := range h.Cfg.AllowedOrigins {
		if strings.EqualFold(o, a) {
			c.Next()
			return
		}
	}
	httpx.Fail(c, problem.Forbidden("origin not allowed").WithCode("origin_rejected"))
}

// forward replaces client-supplied forwarding headers with the values the server trusts, so the
// gateway sees the real client address (API key CIDR allow-lists, rate limits).
func forward(c *gin.Context) {
	c.Request.Header.Set("X-Forwarded-For", c.ClientIP())
	c.Request.Header.Set("X-Request-Id", c.GetString(httpx.RequestIDKey))
	c.Next()
}

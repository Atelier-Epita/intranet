// Package edge holds the gateway's browser-facing protections: security headers,
// CORS, CSRF origin checks, body size limits and path canonicalisation.
package edge

import (
	"net/http"
	"net/url"
	"path"
	"strings"

	"github.com/gin-gonic/gin"

	"github.com/Atelier-Epita/intranet/pkg/httpx"
	"github.com/Atelier-Epita/intranet/pkg/problem"
)

// Origins is the set of allowed browser origins.
type Origins map[string]struct{}

// NewOrigins builds the allow-list from origins such as "https://intranet.example.org".
func NewOrigins(list []string) Origins {
	o := Origins{}
	for _, s := range list {
		o[strings.TrimSuffix(strings.ToLower(s), "/")] = struct{}{}
	}
	return o
}

// Allowed reports whether origin is in the allow-list.
func (o Origins) Allowed(origin string) bool {
	_, ok := o[strings.ToLower(origin)]
	return origin != "" && ok
}

// SecurityHeaders sets defensive headers on every response; hsts enables Strict-Transport-Security.
func SecurityHeaders(hsts bool) gin.HandlerFunc {
	return func(c *gin.Context) {
		h := c.Writer.Header()
		h.Set("X-Content-Type-Options", "nosniff")
		h.Set("X-Frame-Options", "DENY")
		h.Set("Referrer-Policy", "no-referrer")
		h.Set("Content-Security-Policy", "default-src 'none'; frame-ancestors 'none'; base-uri 'none'; form-action 'none'")
		h.Set("Cross-Origin-Opener-Policy", "same-origin")
		if hsts {
			h.Set("Strict-Transport-Security", "max-age=63072000; includeSubDomains")
		}
		if strings.HasPrefix(c.Request.URL.Path, "/v1/auth/") {
			h.Set("Cache-Control", "no-store")
		}
		c.Next()
	}
}

const (
	allowMethods = "GET, HEAD, POST, PUT, PATCH, DELETE"
	allowHeaders = "Accept, Accept-Language, Content-Type, Authorization, X-Atl-Admin-Mode, X-Request-Id"
)

// CORS allows credentialed requests from the allowed origins and answers preflights.
func CORS(o Origins) gin.HandlerFunc {
	return func(c *gin.Context) {
		origin := c.GetHeader("Origin")
		h := c.Writer.Header()
		h.Add("Vary", "Origin")
		ok := o.Allowed(origin)
		if ok {
			h.Set("Access-Control-Allow-Origin", origin)
			h.Set("Access-Control-Allow-Credentials", "true")
			h.Set("Access-Control-Expose-Headers", "Content-Disposition, X-Request-Id, Retry-After, X-Cache")
		}
		if c.Request.Method == http.MethodOptions && c.GetHeader("Access-Control-Request-Method") != "" {
			if ok {
				h.Set("Access-Control-Allow-Methods", allowMethods)
				h.Set("Access-Control-Allow-Headers", allowHeaders)
				h.Set("Access-Control-Max-Age", "600")
			}
			c.AbortWithStatus(http.StatusNoContent)
			return
		}
		c.Next()
	}
}

func safeMethod(m string) bool {
	return m == http.MethodGet || m == http.MethodHead || m == http.MethodOptions
}

// CSRF rejects unsafe requests whose Origin (or Referer) is not allowed, unless they use
// bearer (API key) authentication, which browsers never send implicitly.
func CSRF(o Origins) gin.HandlerFunc {
	return func(c *gin.Context) {
		if safeMethod(c.Request.Method) || strings.HasPrefix(c.GetHeader("Authorization"), "Bearer ") {
			c.Next()
			return
		}
		origin := c.GetHeader("Origin")
		if origin == "" || origin == "null" {
			if u, err := url.Parse(c.GetHeader("Referer")); err == nil && u.Host != "" {
				origin = u.Scheme + "://" + u.Host
			}
		}
		if !o.Allowed(origin) {
			httpx.Fail(c, problem.Forbidden("request origin is not allowed").WithCode("csrf_rejected"))
			return
		}
		c.Next()
	}
}

// BodyLimit rejects bodies larger than n bytes.
func BodyLimit(n int64) gin.HandlerFunc {
	return func(c *gin.Context) {
		if c.Request.ContentLength > n {
			p := problem.BadRequest("body_too_large", "request body is too large")
			p.Status, p.Title = http.StatusRequestEntityTooLarge, http.StatusText(http.StatusRequestEntityTooLarge)
			httpx.Fail(c, p)
			return
		}
		if c.Request.Body != nil {
			c.Request.Body = http.MaxBytesReader(c.Writer, c.Request.Body, n)
		}
		c.Next()
	}
}

// CanonicalPath rejects non-canonical paths (dot segments, duplicate or encoded slashes)
// so that the prefix-based routing and authentication rules cannot be bypassed.
func CanonicalPath() gin.HandlerFunc {
	return func(c *gin.Context) {
		p := c.Request.URL.Path
		raw := strings.ToLower(c.Request.URL.RawPath)
		clean := path.Clean(p)
		if strings.HasSuffix(p, "/") && clean != "/" {
			clean += "/"
		}
		if clean != p || strings.Contains(raw, "%2f") || strings.Contains(raw, "%5c") || strings.Contains(p, "\\") {
			httpx.Fail(c, problem.BadRequest("invalid_path", "request path is not canonical"))
			return
		}
		c.Next()
	}
}

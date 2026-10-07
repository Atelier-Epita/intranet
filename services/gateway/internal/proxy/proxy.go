// Package proxy forwards requests to upstream services by longest path prefix.
package proxy

import (
	"context"
	"encoding/json"
	"errors"
	"log/slog"
	"net"
	"net/http"
	"net/http/httputil"
	"os"
	"strings"
	"time"

	"github.com/gin-gonic/gin"

	"github.com/Atelier-Epita/intranet/pkg/httpx"
	"github.com/Atelier-Epita/intranet/pkg/principal"
	"github.com/Atelier-Epita/intranet/pkg/problem"
	"github.com/Atelier-Epita/intranet/services/gateway/internal/config"
)

type route struct {
	prefix string
	rp     *httputil.ReverseProxy
}

// Proxy routes requests to upstreams.
type Proxy struct {
	routes []route
	log    *slog.Logger
}

// New builds reverse proxies; routes must be sorted by decreasing prefix length.
func New(routes []config.Route, timeout time.Duration, log *slog.Logger) *Proxy {
	tr := &http.Transport{
		DialContext:           (&net.Dialer{Timeout: 5 * time.Second, KeepAlive: 30 * time.Second}).DialContext,
		ResponseHeaderTimeout: timeout,
		MaxIdleConns:          256,
		MaxIdleConnsPerHost:   64,
		IdleConnTimeout:       90 * time.Second,
	}
	p := &Proxy{log: log}
	for _, r := range routes {
		target := r.Upstream
		p.routes = append(p.routes, route{prefix: r.Prefix, rp: &httputil.ReverseProxy{
			Rewrite: func(pr *httputil.ProxyRequest) {
				pr.SetURL(target)
				rewrite(pr)
			},
			Transport:     tr,
			FlushInterval: 100 * time.Millisecond,
			ErrorHandler:  p.fail,
		}})
	}
	return p
}

// rewrite strips browser credentials and sets forwarding headers from the verified client IP.
func rewrite(pr *httputil.ProxyRequest) {
	h := pr.Out.Header
	h.Del("Cookie")
	h.Del("Authorization")
	if ip := principal.FromContext(pr.In.Context()).IP; ip != "" {
		h.Set("X-Forwarded-For", ip)
	}
	h.Set("X-Forwarded-Host", pr.In.Host)
	proto := "http"
	if pr.In.TLS != nil {
		proto = "https"
	}
	h.Set("X-Forwarded-Proto", proto)
}

// Match reports whether path has a configured upstream.
func (p *Proxy) Match(path string) bool { return p.find(path) != nil }

func (p *Proxy) find(path string) *httputil.ReverseProxy {
	for _, r := range p.routes {
		if path == r.prefix || strings.HasPrefix(path, r.prefix+"/") {
			return r.rp
		}
	}
	return nil
}

// Handler proxies the request, answering 503 when no upstream is configured.
func (p *Proxy) Handler(c *gin.Context) {
	rp := p.find(c.Request.URL.Path)
	if rp == nil {
		pr := problem.Unavailable("no upstream is configured for this path")
		pr.Code = "upstream_unavailable"
		httpx.Fail(c, pr)
		return
	}
	rp.ServeHTTP(c.Writer, c.Request)
}

func (p *Proxy) fail(w http.ResponseWriter, r *http.Request, err error) {
	status, code := http.StatusBadGateway, "bad_gateway"
	var ne net.Error
	switch {
	case errors.Is(err, context.Canceled):
		return
	case errors.Is(err, context.DeadlineExceeded), errors.Is(err, os.ErrDeadlineExceeded),
		errors.As(err, &ne) && ne.Timeout():
		status, code = http.StatusGatewayTimeout, "upstream_timeout"
	}
	p.log.WarnContext(r.Context(), "upstream error", "path", r.URL.Path, "err", err)
	WriteProblem(w, r, &problem.Problem{Title: http.StatusText(status), Status: status, Code: code})
}

// WriteProblem writes p as problem+json outside of Gin's error flow.
func WriteProblem(w http.ResponseWriter, r *http.Request, p *problem.Problem) {
	out := *p
	out.Instance = r.Header.Get(httpx.RequestIDHeader)
	w.Header().Set("Content-Type", "application/problem+json")
	w.WriteHeader(p.Status)
	_ = json.NewEncoder(w).Encode(out)
}

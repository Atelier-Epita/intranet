package edge_test

import (
	"io"
	"net/http"
	"net/http/httptest"
	"strings"
	"testing"

	"github.com/gin-gonic/gin"

	"github.com/Atelier-Epita/intranet/pkg/httpx"
	"github.com/Atelier-Epita/intranet/pkg/testkit"
	"github.com/Atelier-Epita/intranet/services/gateway/internal/edge"
)

func engine(hsts bool) *gin.Engine {
	gin.SetMode(gin.TestMode)
	e := gin.New()
	o := edge.NewOrigins([]string{"http://localhost:3000/"})
	e.Use(httpx.Problems(testkit.Logger()), edge.SecurityHeaders(hsts), edge.CORS(o), edge.CanonicalPath(), edge.BodyLimit(10), edge.CSRF(o))
	e.NoRoute(func(c *gin.Context) {
		if _, err := io.ReadAll(c.Request.Body); err != nil {
			c.Status(http.StatusRequestEntityTooLarge)
			return
		}
		c.Status(http.StatusOK)
	})
	return e
}

func do(e *gin.Engine, method, target, body string, h map[string]string) *httptest.ResponseRecorder {
	w := httptest.NewRecorder()
	var r *http.Request
	if body != "" {
		r = httptest.NewRequest(method, target, strings.NewReader(body))
	} else {
		r = httptest.NewRequest(method, target, nil)
	}
	for k, v := range h {
		r.Header.Set(k, v)
	}
	e.ServeHTTP(w, r)
	return w
}

func TestSecurityHeaders(t *testing.T) {
	w := do(engine(true), http.MethodGet, "/v1/auth/me", "", nil)
	h := w.Header()
	if h.Get("X-Content-Type-Options") != "nosniff" || h.Get("X-Frame-Options") != "DENY" ||
		!strings.Contains(h.Get("Content-Security-Policy"), "frame-ancestors 'none'") ||
		h.Get("Strict-Transport-Security") == "" || h.Get("Cache-Control") != "no-store" || h.Get("Referrer-Policy") == "" {
		t.Fatalf("headers: %v", h)
	}
	if w := do(engine(false), http.MethodGet, "/v1/x", "", nil); w.Header().Get("Strict-Transport-Security") != "" {
		t.Fatal("hsts outside production")
	}
}

func TestCORS(t *testing.T) {
	e := engine(false)
	w := do(e, http.MethodOptions, "/v1/x", "", map[string]string{"Origin": "http://localhost:3000", "Access-Control-Request-Method": "POST"})
	if w.Code != 204 || w.Header().Get("Access-Control-Allow-Origin") != "http://localhost:3000" ||
		w.Header().Get("Access-Control-Allow-Credentials") != "true" ||
		!strings.Contains(w.Header().Get("Access-Control-Expose-Headers"), "Content-Disposition") || // names of the downloads
		!strings.Contains(w.Header().Get("Access-Control-Allow-Headers"), "X-Atl-Admin-Mode") {
		t.Fatalf("preflight: %d %v", w.Code, w.Header())
	}
	w = do(e, http.MethodOptions, "/v1/x", "", map[string]string{"Origin": "https://evil.example", "Access-Control-Request-Method": "POST"})
	if w.Code != 204 || w.Header().Get("Access-Control-Allow-Origin") != "" {
		t.Fatal("evil origin allowed")
	}
	w = do(e, http.MethodGet, "/v1/x", "", map[string]string{"Origin": "http://localhost:3000"})
	if w.Code != 200 || w.Header().Get("Access-Control-Allow-Origin") == "" {
		t.Fatal("simple request")
	}
}

func TestCSRF(t *testing.T) {
	e := engine(false)
	cases := []struct {
		h    map[string]string
		code int
	}{
		{nil, 403},
		{map[string]string{"Origin": "https://evil.example"}, 403},
		{map[string]string{"Origin": "http://localhost:3000"}, 200},
		{map[string]string{"Origin": "null", "Referer": "http://localhost:3000/app/x"}, 200},
		{map[string]string{"Referer": "https://evil.example/x"}, 403},
		{map[string]string{"Authorization": "Bearer atl_x_y"}, 200},
	}
	for i, c := range cases {
		if w := do(e, http.MethodPost, "/v1/x", "", c.h); w.Code != c.code {
			t.Fatalf("case %d: %d", i, w.Code)
		}
	}
	if w := do(e, http.MethodGet, "/v1/x", "", nil); w.Code != 200 {
		t.Fatal("GET must not need an origin")
	}
}

func TestBodyLimitAndPath(t *testing.T) {
	e := engine(false)
	h := map[string]string{"Origin": "http://localhost:3000"}
	if w := do(e, http.MethodPost, "/v1/x", strings.Repeat("a", 11), h); w.Code != 413 {
		t.Fatalf("content-length limit: %d", w.Code)
	}
	w := httptest.NewRecorder()
	r := httptest.NewRequest(http.MethodPost, "/v1/x", io.NopCloser(strings.NewReader(strings.Repeat("a", 20))))
	r.ContentLength = -1
	r.Header.Set("Origin", "http://localhost:3000")
	e.ServeHTTP(w, r)
	if w.Code != 413 {
		t.Fatalf("streamed limit: %d", w.Code)
	}
	if w := do(e, http.MethodPost, "/v1/x", "small", h); w.Code != 200 {
		t.Fatalf("small body: %d", w.Code)
	}
	for _, p := range []string{"/v1/public/settings/../../members", "/v1//members", "/v1/public/a%2F..%2Fb", "/v1/./x"} {
		if w := do(e, http.MethodGet, p, "", nil); w.Code != 400 {
			t.Fatalf("%s: %d", p, w.Code)
		}
	}
	if w := do(e, http.MethodGet, "/v1/x/", "", nil); w.Code != 200 {
		t.Fatalf("trailing slash: %d", w.Code)
	}
}

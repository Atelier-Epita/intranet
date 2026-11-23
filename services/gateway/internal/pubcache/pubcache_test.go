package pubcache_test

import (
	"net/http"
	"net/http/httptest"
	"strings"
	"sync/atomic"
	"testing"
	"time"

	"github.com/gin-gonic/gin"

	"github.com/Atelier-Epita/intranet/services/gateway/internal/kv"
	"github.com/Atelier-Epita/intranet/services/gateway/internal/pubcache"
	"github.com/Atelier-Epita/intranet/services/gateway/internal/testutil"
)

func engine(c *pubcache.Cache, calls *atomic.Int32) *gin.Engine {
	gin.SetMode(gin.TestMode)
	e := gin.New()
	e.Use(c.Middleware())
	e.GET("/v1/public/:name", func(ctx *gin.Context) {
		calls.Add(1)
		if ctx.GetHeader("Accept-Encoding") != "" {
			ctx.Status(http.StatusTeapot)
			return
		}
		switch ctx.Param("name") {
		case "cookie":
			ctx.SetCookie("a", "b", 1, "/", "", true, true)
		case "missing":
			ctx.JSON(http.StatusNotFound, gin.H{})
			return
		case "private":
			ctx.Header("Cache-Control", "private")
		case "text":
			ctx.Status(http.StatusOK)
			_, _ = ctx.Writer.WriteString("hello")
			return
		case "big":
			ctx.String(http.StatusOK, strings.Repeat("x", 100))
			return
		}
		ctx.Header("Content-Language", ctx.GetHeader("Accept-Language"))
		ctx.JSON(http.StatusOK, gin.H{"name": ctx.Param("name"), "lang": ctx.GetHeader("Accept-Language")})
	})
	e.HEAD("/v1/public/:name", func(ctx *gin.Context) { calls.Add(1); ctx.Status(http.StatusOK) })
	e.GET("/v1/other", func(ctx *gin.Context) { calls.Add(1); ctx.Status(http.StatusOK) })
	return e
}

func get(e *gin.Engine, method, path, lang string) *httptest.ResponseRecorder {
	w := httptest.NewRecorder()
	r := httptest.NewRequest(method, path, nil)
	r.Header.Set("Accept-Encoding", "gzip")
	if lang != "" {
		r.Header.Set("Accept-Language", lang)
	}
	e.ServeHTTP(w, r)
	return w
}

func TestCaching(t *testing.T) {
	c, _ := testutil.Valkey(t)
	var calls atomic.Int32
	e := engine(pubcache.New(c, 30*time.Second, 50, testutil.Log()), &calls)
	w1 := get(e, http.MethodGet, "/v1/public/settings?a=1", "fr")
	w2 := get(e, http.MethodGet, "/v1/public/settings?a=1", "fr")
	if w1.Code != 200 || w2.Code != 200 || calls.Load() != 1 || w1.Body.String() != w2.Body.String() {
		t.Fatalf("not cached: %d %d calls=%d", w1.Code, w2.Code, calls.Load())
	}
	if w1.Header().Get("X-Cache") != "MISS" || w2.Header().Get("X-Cache") != "HIT" ||
		w2.Header().Get("Content-Language") != "fr" || !strings.HasPrefix(w2.Header().Get("Cache-Control"), "public") {
		t.Fatalf("headers: %v", w2.Header())
	}
	if get(e, http.MethodGet, "/v1/public/settings?a=1", "en"); calls.Load() != 2 {
		t.Fatal("Accept-Language must be part of the key")
	}
	if get(e, http.MethodGet, "/v1/public/settings?a=2", "fr"); calls.Load() != 3 {
		t.Fatal("query must be part of the key")
	}
	if w := get(e, http.MethodHead, "/v1/public/settings?a=1", "fr"); w.Code != 200 || w.Body.Len() != 0 || calls.Load() != 3 {
		t.Fatalf("HEAD must be served from cache: %d calls=%d", w.Code, calls.Load())
	}
	get(e, http.MethodGet, "/v1/public/text", "")
	if w := get(e, http.MethodGet, "/v1/public/text", ""); w.Header().Get("X-Cache") != "HIT" || w.Body.String() != "hello" {
		t.Fatalf("WriteString body not cached: %v %q", w.Header(), w.Body)
	}
	for _, p := range []string{"/v1/public/cookie", "/v1/public/missing", "/v1/public/private", "/v1/public/big", "/v1/other"} {
		before := calls.Load()
		get(e, http.MethodGet, p, "")
		w := get(e, http.MethodGet, p, "")
		if calls.Load() != before+2 || w.Header().Get("X-Cache") == "HIT" {
			t.Fatalf("%s must not be cached", p)
		}
	}
	if pubcache.Key(httptest.NewRequest(http.MethodGet, "/v1/public/a", nil)) == "" {
		t.Fatal("empty key")
	}
}

func TestDisabledAndDegraded(t *testing.T) {
	var calls atomic.Int32
	e := engine(pubcache.New(&kv.Client{}, 30*time.Second, 1<<20, testutil.Log()), &calls)
	get(e, http.MethodGet, "/v1/public/settings", "")
	get(e, http.MethodGet, "/v1/public/settings", "")
	if calls.Load() != 2 {
		t.Fatal("valkey down must bypass the cache")
	}
	c, m := testutil.Valkey(t)
	e = engine(pubcache.New(c, 0, 1<<20, testutil.Log()), &calls)
	get(e, http.MethodGet, "/v1/public/settings", "")
	if len(m.Keys()) != 0 {
		t.Fatal("ttl 0 must disable the cache")
	}
	e = engine(pubcache.New(c, time.Minute, 1<<20, testutil.Log()), &calls)
	get(e, http.MethodGet, "/v1/public/settings", "")
	for _, k := range m.Keys() {
		_ = m.Set(k, "{bad")
	}
	if w := get(e, http.MethodGet, "/v1/public/settings", ""); w.Code != 200 || w.Header().Get("X-Cache") != "MISS" {
		t.Fatal("corrupt entry must be ignored")
	}
	m.Close()
	if w := get(e, http.MethodGet, "/v1/public/settings", ""); w.Code != 200 {
		t.Fatal("must fail open")
	}
}

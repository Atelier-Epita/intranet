package pubcache_test

import (
	"net/http"
	"sync/atomic"
	"testing"
	"time"

	"github.com/gin-gonic/gin"

	"github.com/Atelier-Epita/intranet/services/gateway/internal/pubcache"
	"github.com/Atelier-Epita/intranet/services/gateway/internal/testutil"
)

// Public event details are cached per ID; not found answers (private events included) are not.
func TestCachingPublicEvent(t *testing.T) {
	c, _ := testutil.Valkey(t)
	var calls atomic.Int32
	gin.SetMode(gin.TestMode)
	e := gin.New()
	e.Use(pubcache.New(c, 30*time.Second, 1024, testutil.Log()).Middleware())
	e.GET("/v1/public/events/:id", func(ctx *gin.Context) {
		calls.Add(1)
		if ctx.Param("id") == "hidden" {
			ctx.JSON(http.StatusNotFound, gin.H{"code": "event_not_found"})
			return
		}
		ctx.Header("Cache-Control", "public, max-age=60")
		ctx.JSON(http.StatusOK, gin.H{"id": ctx.Param("id")})
	})
	get(e, http.MethodGet, "/v1/public/events/a", "")
	if w := get(e, http.MethodGet, "/v1/public/events/a", ""); w.Header().Get("X-Cache") != "HIT" ||
		w.Body.String() != `{"id":"a"}` || calls.Load() != 1 {
		t.Fatalf("a: %s %s %d", w.Header().Get("X-Cache"), w.Body, calls.Load())
	}
	if w := get(e, http.MethodGet, "/v1/public/events/b", ""); w.Header().Get("X-Cache") != "MISS" || w.Body.String() != `{"id":"b"}` {
		t.Fatalf("b: %s", w.Body)
	}
	get(e, http.MethodGet, "/v1/public/events/hidden", "")
	if w := get(e, http.MethodGet, "/v1/public/events/hidden", ""); w.Code != http.StatusNotFound ||
		w.Header().Get("X-Cache") != "MISS" || calls.Load() != 4 {
		t.Fatalf("hidden: %d %s %d", w.Code, w.Header().Get("X-Cache"), calls.Load())
	}
}

// Package pubcache caches public GET responses in Valkey.
//
// Keys only depend on the path, query and Accept-Language, so responses must
// not vary per user. Responses with Set-Cookie, non-200 statuses, private or
// no-store directives, or bodies over the size limit are never stored.
package pubcache

import (
	"bytes"
	"crypto/sha256"
	"encoding/hex"
	"encoding/json"
	"log/slog"
	"net/http"
	"strconv"
	"strings"
	"time"

	"github.com/gin-gonic/gin"

	"github.com/Atelier-Epita/intranet/services/gateway/internal/kv"
)

// kept lists the response headers stored with a cached response.
var kept = []string{"Content-Type", "Content-Language", "Cache-Control", "ETag", "Last-Modified", "Vary"}

type entry struct {
	Status int                 `json:"s"`
	Header map[string][]string `json:"h"`
	Body   []byte              `json:"b"`
}

// Cache stores public responses for a short TTL.
type Cache struct {
	kv       *kv.Client
	ttl      time.Duration
	maxBytes int
	log      *slog.Logger
}

// New returns a cache; ttl <= 0 disables it.
func New(k *kv.Client, ttl time.Duration, maxBytes int, log *slog.Logger) *Cache {
	return &Cache{kv: k, ttl: ttl, maxBytes: maxBytes, log: log}
}

// cacheKey returns the cache key of a request.
func cacheKey(r *http.Request) string {
	h := sha256.Sum256([]byte(r.URL.Path + "?" + r.URL.RawQuery + "|" + r.Header.Get("Accept-Language")))
	return kv.Prefix + "pc:" + hex.EncodeToString(h[:])
}

// Middleware serves cached responses and stores fresh ones for GET/HEAD on /v1/public/*.
func (pc *Cache) Middleware() gin.HandlerFunc {
	return func(c *gin.Context) {
		r := c.Request
		if pc.ttl <= 0 || (r.Method != http.MethodGet && r.Method != http.MethodHead) ||
			!strings.HasPrefix(r.URL.Path, "/v1/public/") {
			c.Next()
			return
		}
		key := cacheKey(r)
		if pc.serve(c, key) {
			c.Abort()
			return
		}
		// Ask upstream for an identity body so the cached copy suits every client.
		r.Header.Del("Accept-Encoding")
		c.Header("X-Cache", "MISS")
		w := &recorder{ResponseWriter: c.Writer, max: pc.maxBytes}
		c.Writer = w
		c.Next()
		if r.Method == http.MethodGet && cacheable(w) {
			pc.store(c, key, w)
		}
	}
}

func (pc *Cache) serve(c *gin.Context, key string) bool {
	cl, err := pc.kv.Get()
	if err != nil {
		return false
	}
	raw, err := cl.Do(c, cl.B().Get().Key(key).Build()).AsBytes()
	if err != nil {
		return false
	}
	var e entry
	if json.Unmarshal(raw, &e) != nil {
		return false
	}
	for k, vs := range e.Header {
		for _, v := range vs {
			c.Writer.Header().Add(k, v)
		}
	}
	c.Header("X-Cache", "HIT")
	c.Header("Content-Length", strconv.Itoa(len(e.Body)))
	c.Status(e.Status)
	c.Writer.WriteHeaderNow()
	if c.Request.Method == http.MethodGet {
		_, _ = c.Writer.Write(e.Body)
	}
	return true
}

func cacheable(w *recorder) bool {
	h := w.Header()
	cc := strings.ToLower(h.Get("Cache-Control"))
	return w.Status() == http.StatusOK && !w.overflow && h.Get("Set-Cookie") == "" &&
		h.Get("Content-Encoding") == "" && !strings.Contains(cc, "no-store") && !strings.Contains(cc, "private")
}

func (pc *Cache) store(c *gin.Context, key string, w *recorder) {
	e := entry{Status: w.Status(), Header: map[string][]string{}, Body: w.buf.Bytes()}
	for _, k := range kept {
		if v := w.Header().Values(k); len(v) > 0 {
			e.Header[k] = v
		}
	}
	if len(e.Header["Cache-Control"]) == 0 {
		e.Header["Cache-Control"] = []string{"public, max-age=" + strconv.Itoa(int(pc.ttl.Seconds()))}
	}
	b, _ := json.Marshal(e)
	cl, err := pc.kv.Get()
	if err != nil {
		return
	}
	if err := cl.Do(c, cl.B().Set().Key(key).Value(string(b)).Px(pc.ttl).Build()).Error(); err != nil {
		pc.log.WarnContext(c, "public cache write failed", "err", err)
	}
}

// recorder tees the response body up to max bytes.
type recorder struct {
	gin.ResponseWriter
	buf      bytes.Buffer
	max      int
	overflow bool
}

func (w *recorder) Write(b []byte) (int, error) {
	w.capture(b)
	return w.ResponseWriter.Write(b)
}

func (w *recorder) WriteString(s string) (int, error) {
	w.capture([]byte(s))
	return w.ResponseWriter.WriteString(s)
}

func (w *recorder) capture(b []byte) {
	if w.overflow || w.buf.Len()+len(b) > w.max {
		w.overflow = true
		w.buf.Reset()
		return
	}
	w.buf.Write(b)
}

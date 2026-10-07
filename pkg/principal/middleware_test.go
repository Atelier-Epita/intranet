package principal

import (
	"net/http"
	"net/http/httptest"
	"testing"

	"github.com/gin-gonic/gin"
)

func TestMiddleware(t *testing.T) {
	s, v := newPair(t)
	e := gin.New()
	e.Use(Middleware(v))
	e.GET("/open", func(c *gin.Context) { c.String(http.StatusOK, string(FromContext(c.Request.Context()).Kind)) })
	e.GET("/closed", RequireAuth(), func(c *gin.Context) { c.String(http.StatusOK, FromContext(c.Request.Context()).ID) })

	call := func(path, tok string) *httptest.ResponseRecorder {
		w := httptest.NewRecorder()
		r := httptest.NewRequest(http.MethodGet, path, nil)
		if tok != "" {
			r.Header.Set(Header, tok)
		}
		e.ServeHTTP(w, r)
		return w
	}
	if w := call("/open", ""); w.Body.String() != "anonymous" {
		t.Fatalf("anonymous: %s", w.Body)
	}
	if w := call("/closed", ""); w.Code == http.StatusOK {
		t.Fatal("anonymous passed RequireAuth")
	}
	if w := call("/open", "garbage"); w.Code == http.StatusOK {
		t.Fatal("garbage token accepted")
	}
	tok, _ := s.Sign(Principal{ID: "u1", Kind: KindUser})
	if w := call("/closed", tok); w.Code != http.StatusOK || w.Body.String() != "u1" {
		t.Fatalf("authenticated: %d %s", w.Code, w.Body)
	}
}

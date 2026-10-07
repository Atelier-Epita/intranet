package api

import (
	"bytes"
	"encoding/json"
	"io"
	"net/http"
	"net/http/httptest"
	"testing"

	"github.com/gin-gonic/gin"

	"github.com/Atelier-Epita/intranet/pkg/authzclient"
	"github.com/Atelier-Epita/intranet/pkg/config"
	"github.com/Atelier-Epita/intranet/pkg/httpx"
	"github.com/Atelier-Epita/intranet/pkg/principal"
	"github.com/Atelier-Epita/intranet/services/bank-sync/internal/testenv"
)

var all = authzclient.Scope{All: true}

type harness struct {
	t     *testing.T
	env   *testenv.Env
	authz *testenv.Authz
	srv   http.Handler
}

func newHarness(t *testing.T) *harness {
	t.Helper()
	env := testenv.New(t)
	x := &harness{t: t, env: env, authz: testenv.NewAuthz()}
	s := httpx.New(config.Common{Service: "bank-sync", Env: config.EnvTest}, testenv.Logger())
	s.Engine.Use(func(c *gin.Context) {
		p := principal.Anonymous("", "")
		if u := c.GetHeader("X-Test-User"); u != "" {
			p = principal.Principal{ID: u, Kind: principal.KindUser}
		}
		c.Request = c.Request.WithContext(principal.WithToken(principal.WithContext(c.Request.Context(), p), "token"))
	})
	(&Handler{Bank: env.Bank, Authz: x.authz}).Register(s.Engine)
	x.srv = s.Engine
	return x
}

// call performs a request as user ("" for anonymous).
func (x *harness) call(method, path, user string, body any) *httptest.ResponseRecorder {
	x.t.Helper()
	var r io.Reader
	if body != nil {
		b, _ := json.Marshal(body)
		r = bytes.NewReader(b)
	}
	req := httptest.NewRequest(method, path, r)
	req.Header.Set("Content-Type", "application/json")
	if user != "" {
		req.Header.Set("X-Test-User", user)
	}
	w := httptest.NewRecorder()
	x.srv.ServeHTTP(w, req)
	return w
}

// expect fails unless the response has the given status, and decodes the body into out.
func (x *harness) expect(w *httptest.ResponseRecorder, status int, out any) {
	x.t.Helper()
	if w.Code != status {
		x.t.Fatalf("status %d, want %d: %s", w.Code, status, w.Body)
	}
	if out != nil {
		if err := json.Unmarshal(w.Body.Bytes(), out); err != nil {
			x.t.Fatal(err)
		}
	}
}

type listPage[T any] struct {
	Items      []T    `json:"items"`
	NextCursor string `json:"next_cursor"`
}

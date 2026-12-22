package api

import (
	"bytes"
	"encoding/json"
	"io"
	"net/http"
	"net/http/httptest"
	"strings"
	"testing"

	"github.com/gin-gonic/gin"

	"github.com/Atelier-Epita/intranet/pkg/config"
	"github.com/Atelier-Epita/intranet/pkg/httpx"
	"github.com/Atelier-Epita/intranet/pkg/principal"
	"github.com/Atelier-Epita/intranet/services/projects/internal/project"
	"github.com/Atelier-Epita/intranet/services/projects/internal/testenv"
)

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
	s := httpx.New(config.Common{Service: "projects", Env: config.EnvTest}, testenv.Logger())
	s.Engine.Use(func(c *gin.Context) {
		p := principal.Anonymous("", "")
		switch u := c.GetHeader("X-Test-User"); {
		case strings.HasPrefix(u, "ukey:"):
			p = principal.Principal{ID: u, Kind: principal.KindAPIKey, OwnerKind: principal.OwnerUser, OwnerID: strings.TrimPrefix(u, "ukey:")}
		case strings.HasPrefix(u, "key:"):
			p = principal.Principal{ID: u, Kind: principal.KindAPIKey, OwnerKind: principal.OwnerProject, OwnerID: "P"}
		case u != "":
			p = principal.Principal{ID: u, Kind: principal.KindUser, AdminMode: c.GetHeader("X-Test-Admin") != ""}
		}
		ctx := principal.WithToken(principal.WithContext(c.Request.Context(), p), "token")
		c.Request = c.Request.WithContext(ctx)
	})
	(&Handler{Projects: env.Projects, Work: env.Work, Authz: x.authz}).Register(s.Engine)
	x.srv = s.Engine
	return x
}

// call performs a request as user ("" for anonymous, "name!" for admin mode).
func (x *harness) call(method, path, user string, body any) *httptest.ResponseRecorder {
	x.t.Helper()
	var r io.Reader
	if body != nil {
		b, _ := json.Marshal(body)
		r = bytes.NewReader(b)
	}
	req := httptest.NewRequest(method, path, r)
	req.Header.Set("Content-Type", "application/json")
	if name, admin := strings.CutSuffix(user, "!"); name != "" {
		req.Header.Set("X-Test-User", name)
		if admin {
			req.Header.Set("X-Test-Admin", "1")
		}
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

// create creates a project through the API as user (granted projects.project.create).
func (x *harness) create(user, name string) project.Project {
	x.t.Helper()
	var p project.Project
	x.expect(x.call(http.MethodPost, "/v1/projects", user, map[string]any{"name": name, "site_id": "paris"}), http.StatusCreated, &p)
	return p
}

type listPage[T any] struct {
	Items      []T    `json:"items"`
	NextCursor string `json:"next_cursor"`
}

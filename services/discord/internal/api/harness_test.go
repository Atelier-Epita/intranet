package api

import (
	"bytes"
	"context"
	"encoding/json"
	"net/http"
	"net/http/httptest"
	"strings"
	"testing"

	"github.com/gin-gonic/gin"

	"github.com/Atelier-Epita/intranet/pkg/authzclient"
	"github.com/Atelier-Epita/intranet/pkg/config"
	"github.com/Atelier-Epita/intranet/pkg/httpx"
	"github.com/Atelier-Epita/intranet/pkg/principal"
	"github.com/Atelier-Epita/intranet/services/discord/internal/guilds"
	"github.com/Atelier-Epita/intranet/services/discord/internal/testenv"
)

// Test users: admin holds everything (stepped up), reader reads guild G, member holds nothing.
const (
	admin  = "admin"
	reader = "reader"
	member = "member"
)

type harness struct {
	t   *testing.T
	env *testenv.Env
	h   *Handler
	srv http.Handler
}

func newHarness(t *testing.T) *harness {
	t.Helper()
	env := testenv.New(t)
	x := &harness{t: t, env: env}
	all := authzclient.Scope{All: true}
	for _, p := range []string{PermAuthorize, PermRead, PermUpdate} {
		env.Authz.Grant(admin, p, all)
	}
	env.Authz.StepUp[admin] = true
	env.Authz.Grant(reader, PermRead, authzclient.Scope{IDs: []string{testenv.G}})
	x.h = &Handler{Enabled: true, ApplicationID: "42", API: env.Discord, Guilds: env.Guilds,
		Info: &guilds.InfoCache{API: env.Discord, Roles: env.Roles}, Roles: env.Roles, Events: env.Events, Links: env.Links,
		Authz: env.Authz, Log: testenv.Logger(),
		Background: func(ctx context.Context, fn func(context.Context) error) {
			if err := fn(ctx); err != nil {
				t.Errorf("background: %v", err)
			}
		}}
	s := httpx.New(config.Common{Service: "discord", Env: config.EnvTest}, testenv.Logger())
	s.Engine.Use(func(c *gin.Context) {
		p := principal.Anonymous("", "")
		switch u := c.GetHeader("X-Test-User"); {
		case strings.HasPrefix(u, "key:"):
			p = principal.Principal{ID: u, Kind: principal.KindAPIKey, OwnerKind: principal.OwnerUser, OwnerID: member}
		case u != "":
			p = principal.Principal{ID: u, Kind: principal.KindUser}
		}
		c.Request = c.Request.WithContext(principal.WithContext(c.Request.Context(), p))
	})
	x.h.Register(s.Engine)
	x.srv = s.Engine
	return x
}

// call performs a request as user ("" for anonymous).
func (x *harness) call(method, path, user string, body any) *httptest.ResponseRecorder {
	x.t.Helper()
	var r *http.Request
	if body != nil {
		b, _ := json.Marshal(body)
		r = httptest.NewRequest(method, path, bytes.NewReader(b))
		r.Header.Set("Content-Type", "application/json")
	} else {
		r = httptest.NewRequest(method, path, nil)
	}
	if user != "" {
		r.Header.Set("X-Test-User", user)
	}
	w := httptest.NewRecorder()
	x.srv.ServeHTTP(w, r)
	return w
}

// expect checks the status and decodes the body into out (when not nil).
func (x *harness) expect(w *httptest.ResponseRecorder, status int, out any) {
	x.t.Helper()
	if w.Code != status {
		x.t.Fatalf("status %d, want %d: %s", w.Code, status, w.Body.String())
	}
	if out != nil {
		if err := json.Unmarshal(w.Body.Bytes(), out); err != nil {
			x.t.Fatal(err)
		}
	}
}

type problemBody struct {
	Code string `json:"code"`
}

func (x *harness) code(w *httptest.ResponseRecorder) string {
	var p problemBody
	_ = json.Unmarshal(w.Body.Bytes(), &p)
	return p.Code
}

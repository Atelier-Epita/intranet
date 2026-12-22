package api

import (
	"bytes"
	"context"
	"crypto/ed25519"
	"encoding/base64"
	"encoding/json"
	"errors"
	"io"
	"net/http"
	"net/http/httptest"
	"net/url"
	"strings"
	"testing"
	"time"

	"github.com/gin-gonic/gin"

	"github.com/Atelier-Epita/intranet/pkg/config"
	"github.com/Atelier-Epita/intranet/pkg/httpx"
	"github.com/Atelier-Epita/intranet/pkg/principal"
	"github.com/Atelier-Epita/intranet/services/events/internal/event"
	"github.com/Atelier-Epita/intranet/services/events/internal/testenv"
)

var paris, _ = time.LoadLocation("Europe/Paris")

func at(d, h int) time.Time { return time.Date(2026, 10, d, h, 0, 0, 0, paris) }

// fakeSync is a Resyncer returning n and err.
type fakeSync struct {
	n   int
	err error
}

func (f *fakeSync) SyncAll(context.Context) (int, error) { return f.n, f.err }

// failSigner never signs.
type failSigner struct{}

func (failSigner) Sign(principal.Principal) (string, error) { return "", errors.New("no key") }

type harness struct {
	t     *testing.T
	env   *testenv.Env
	authz *testenv.Authz
	sync  *fakeSync
	h     *Handler
	srv   http.Handler
}

func newHarness(t *testing.T) *harness {
	t.Helper()
	env := testenv.New(t)
	signer, err := principal.NewSigner(base64.StdEncoding.EncodeToString(make([]byte, ed25519.SeedSize)))
	if err != nil {
		t.Fatal(err)
	}
	x := &harness{t: t, env: env, authz: testenv.NewAuthz(), sync: &fakeSync{n: 3}}
	x.h = &Handler{Events: env.Events, Tokens: env.Tokens, Sync: x.sync, Authz: x.authz, Signer: signer,
		Feed: Feed{Name: "Atelier", Host: "api.test", TZ: paris}, Now: env.Clock.Now}
	s := httpx.New(config.Common{Service: "events", Env: config.EnvTest}, testenv.Logger())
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
		c.Request = c.Request.WithContext(principal.WithContext(c.Request.Context(), p))
	})
	x.h.Register(s.Engine)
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

// code returns the problem code of a response.
func code(w *httptest.ResponseRecorder) string {
	var p struct {
		Code string `json:"code"`
	}
	_ = json.Unmarshal(w.Body.Bytes(), &p)
	return p.Code
}

// create creates an event through the API as user.
func (x *harness) create(user string, d event.Details) event.Event {
	x.t.Helper()
	var e event.Event
	x.expect(x.call(http.MethodPost, "/v1/events", user, d), http.StatusCreated, &e)
	return e
}

func q(from, to time.Time) string {
	return "from=" + url.QueryEscape(from.Format(time.RFC3339)) + "&to=" + url.QueryEscape(to.Format(time.RFC3339))
}

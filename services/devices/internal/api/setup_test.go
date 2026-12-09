package api

import (
	"bytes"
	"context"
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
	"github.com/Atelier-Epita/intranet/services/devices/internal/model"
	"github.com/Atelier-Epita/intranet/services/devices/internal/testenv"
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
	s := httpx.New(config.Common{Service: "devices", Env: config.EnvTest}, testenv.Logger())
	s.Engine.Use(func(c *gin.Context) {
		p := principal.Anonymous("", "")
		if u := c.GetHeader("X-Test-User"); u != "" {
			p = principal.Principal{ID: u, Kind: principal.KindUser}
		}
		if k := c.GetHeader("X-Test-Key"); k != "" {
			p = principal.Principal{ID: k, Kind: principal.KindAPIKey, OwnerKind: principal.OwnerDevice, OwnerID: c.GetHeader("X-Test-Device")}
		}
		c.Request = c.Request.WithContext(principal.WithToken(principal.WithContext(c.Request.Context(), p), "token-"+p.ID))
	})
	(&Handler{Devices: env.Devices, Jobs: env.Jobs, Prints: env.Prints, Labels: env.Inventory, SalesLabels: salesLabels{}, Authz: x.authz}).Register(s.Engine)
	x.srv = s.Engine
	return x
}

// call performs a request as user ("" for anonymous).
func (x *harness) call(method, path, user string, body any) *httptest.ResponseRecorder {
	x.t.Helper()
	return x.do(method, path, map[string]string{"X-Test-User": user}, body)
}

// agent performs a request with the API key of device d.
func (x *harness) agent(method, path string, d model.Device, body any) *httptest.ResponseRecorder {
	x.t.Helper()
	d = x.env.Reload(x.t, d.ID)
	return x.do(method, path, map[string]string{"X-Test-Key": d.KeyID, "X-Test-Device": d.ID}, body)
}

func (x *harness) do(method, path string, headers map[string]string, body any) *httptest.ResponseRecorder {
	x.t.Helper()
	var r io.Reader
	if body != nil {
		b, _ := json.Marshal(body)
		r = bytes.NewReader(b)
	}
	req := httptest.NewRequest(method, path, r)
	req.Header.Set("Content-Type", "application/json")
	for k, v := range headers {
		if v != "" {
			req.Header.Set(k, v)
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

type listPage[T any] struct {
	Items      []T    `json:"items"`
	NextCursor string `json:"next_cursor"`
}

// salesLabels renders the labels of production items.
type salesLabels struct{}

func (salesLabels) LabelSVG(_ context.Context, id, template string) ([]byte, error) {
	return []byte(`<svg data-source="sales" data-template="` + template + `">` + id + `</svg>`), nil
}

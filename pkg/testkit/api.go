package testkit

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
	"github.com/Atelier-Epita/intranet/pkg/problem"
)

const userHeader = "X-Test-User"

// API calls the routes of a service in process, with the project middlewares.
type API struct {
	// User builds the principal of a call from its user argument; the default is User.
	User   func(user string) principal.Principal
	t      testing.TB
	engine *gin.Engine
}

// NewAPI mounts the routes added by register.
func NewAPI(t testing.TB, register func(r gin.IRouter)) *API {
	a := &API{User: User, t: t}
	a.engine = httpx.New(config.Common{Service: "test", Env: config.EnvTest}, Logger()).Engine
	a.engine.Use(func(c *gin.Context) {
		c.Request = c.Request.WithContext(with(c.Request.Context(), a.User(c.GetHeader(userHeader))))
	})
	register(a.engine)
	return a
}

// User reads the user argument of API.Call: "" is anonymous, "<id>" a user, "<id>!" a user in admin
// mode, "ukey:<id>" an API key of that user and "key:<id>" an API key of that project. The principal
// ID of a key is the whole argument.
func User(user string) principal.Principal {
	if owner, ok := strings.CutPrefix(user, "ukey:"); ok {
		return principal.Principal{ID: user, Kind: principal.KindAPIKey, OwnerKind: principal.OwnerUser, OwnerID: owner}
	}
	if owner, ok := strings.CutPrefix(user, "key:"); ok {
		return principal.Principal{ID: user, Kind: principal.KindAPIKey, OwnerKind: principal.OwnerProject, OwnerID: owner}
	}
	id, admin := strings.CutSuffix(user, "!")
	if id == "" {
		return principal.Anonymous("", "")
	}
	return principal.Principal{ID: id, Kind: principal.KindUser, AdminMode: admin}
}

// Call sends body (JSON encoded unless it is an io.Reader) as user, with extra header name and
// value pairs.
func (a *API) Call(method, path, user string, body any, headers ...string) *httptest.ResponseRecorder {
	a.t.Helper()
	r, ok := body.(io.Reader)
	if !ok && body != nil {
		b, err := json.Marshal(body)
		if err != nil {
			a.t.Fatal(err)
		}
		r = bytes.NewReader(b)
	}
	req := httptest.NewRequestWithContext(a.t.Context(), method, path, r)
	req.Header.Set("Content-Type", "application/json")
	req.Header.Set(userHeader, user)
	for i := 0; i+1 < len(headers); i += 2 {
		req.Header.Set(headers[i], headers[i+1])
	}
	w := httptest.NewRecorder()
	a.engine.ServeHTTP(w, req)
	return w
}

// Expect fails the test unless w has the given status, and decodes its body into out (unless nil).
func (a *API) Expect(w *httptest.ResponseRecorder, status int, out any) {
	a.t.Helper()
	if w.Code != status {
		a.t.Fatalf("status %d (%s), want %d: %s", w.Code, http.StatusText(w.Code), status, w.Body)
	}
	if out != nil {
		if err := json.Unmarshal(w.Body.Bytes(), out); err != nil {
			a.t.Fatal(err)
		}
	}
}

// Code returns the problem code of an error response.
func Code(w *httptest.ResponseRecorder) string {
	var p problem.Problem
	_ = json.Unmarshal(w.Body.Bytes(), &p)
	return p.Code
}

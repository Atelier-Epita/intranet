package api

import (
	"bytes"
	"encoding/json"
	"errors"
	"io"
	"mime/multipart"
	"net/http"
	"net/http/httptest"
	"strings"
	"testing"
	"time"

	"github.com/gin-gonic/gin"

	"github.com/Atelier-Epita/intranet/pkg/authzclient"
	"github.com/Atelier-Epita/intranet/pkg/config"
	"github.com/Atelier-Epita/intranet/pkg/httpx"
	"github.com/Atelier-Epita/intranet/pkg/principal"
	"github.com/Atelier-Epita/intranet/services/borrowing/internal/testenv"
)

var allPerms = []string{PermRead, PermCreate, PermUpdate, PermApprove, PermReadAll, PermIdentityRead, PermPersonManage}

type harness struct {
	t     *testing.T
	env   *testenv.Env
	authz *testenv.Authz
	srv   http.Handler
}

// newHarness grants every permission to testenv.Admin.
func newHarness(t *testing.T) *harness {
	t.Helper()
	env := testenv.New(t)
	x := &harness{t: t, env: env, authz: testenv.NewAuthz()}
	for _, p := range allPerms {
		x.authz.Grant(testenv.Admin, p, authzclient.Scope{All: true})
	}
	h := &Handler{Sheets: env.Sheets, Persons: env.Persons, Vision: env.Vision, Authz: x.authz,
		MaxPhotoBytes: testenv.MaxPhotoBytes, Now: env.Clock.Now}
	s := httpx.New(config.Common{Service: "borrowing", Env: config.EnvTest}, testenv.Logger())
	s.Engine.Use(func(c *gin.Context) {
		p := principal.Anonymous("", "")
		switch u := c.GetHeader("X-Test-User"); {
		case strings.HasPrefix(u, "ukey:"):
			p = principal.Principal{ID: u, Kind: principal.KindAPIKey, OwnerKind: principal.OwnerUser, OwnerID: strings.TrimPrefix(u, "ukey:")}
		case strings.HasPrefix(u, "key:"):
			p = principal.Principal{ID: u, Kind: principal.KindAPIKey, OwnerKind: principal.OwnerProject, OwnerID: "P"}
		case u != "":
			p = principal.Principal{ID: u, Kind: principal.KindUser, AdminMode: c.GetHeader("X-Test-Admin") != ""}
			if c.GetHeader("X-Test-StepUp") != "" {
				p.ACR, p.AuthTime = StepUpACR, env.Clock.Now().Add(-time.Minute)
			}
		}
		c.Request = c.Request.WithContext(principal.WithToken(principal.WithContext(c.Request.Context(), p), "tok"))
	})
	h.Register(s.Engine)
	x.srv = s.Engine
	return x
}

// do performs a request; user suffixes: "!" admin mode, "+" step-up.
func (x *harness) do(method, path, user, contentType string, body io.Reader) *httptest.ResponseRecorder {
	x.t.Helper()
	req := httptest.NewRequest(method, path, body)
	if contentType != "" {
		req.Header.Set("Content-Type", contentType)
	}
	name := strings.TrimRight(user, "!+")
	if name != "" {
		req.Header.Set("X-Test-User", name)
	}
	if strings.Contains(user, "!") {
		req.Header.Set("X-Test-Admin", "1")
	}
	if strings.Contains(user, "+") {
		req.Header.Set("X-Test-StepUp", "1")
	}
	w := httptest.NewRecorder()
	x.srv.ServeHTTP(w, req)
	return w
}

func (x *harness) call(method, path, user string, body any) *httptest.ResponseRecorder {
	x.t.Helper()
	var r io.Reader
	if body != nil {
		b, _ := json.Marshal(body)
		r = bytes.NewReader(b)
	}
	return x.do(method, path, user, "application/json", r)
}

// multipart builds a form with fields and one optional file.
func form(fields map[string]string, fileField string, data []byte) (string, io.Reader) {
	var b bytes.Buffer
	mw := multipart.NewWriter(&b)
	for k, v := range fields {
		_ = mw.WriteField(k, v)
	}
	if fileField != "" {
		w, _ := mw.CreateFormFile(fileField, "photo.jpg")
		_, _ = w.Write(data)
	}
	_ = mw.Close()
	return mw.FormDataContentType(), &b
}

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

func code(w *httptest.ResponseRecorder) string {
	var p struct {
		Code string `json:"code"`
	}
	_ = json.Unmarshal(w.Body.Bytes(), &p)
	return p.Code
}

var errTest = errors.New("test failure")

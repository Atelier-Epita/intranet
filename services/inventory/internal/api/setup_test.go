package api

import (
	"bytes"
	"encoding/json"
	"mime/multipart"
	"net/http"
	"net/http/httptest"
	"testing"

	"github.com/gin-gonic/gin"

	"github.com/Atelier-Epita/intranet/pkg/httpx"
	"github.com/Atelier-Epita/intranet/pkg/principal"
	"github.com/Atelier-Epita/intranet/pkg/problem"
	"github.com/Atelier-Epita/intranet/services/inventory/internal/testenv"
)

var errUnavailable = problem.Unavailable("authorization service unavailable")

// allPerms grants every inventory permission.
var allPerms = []string{PermRead, PermCreate, PermUpdate, PermDelete, PermReadAll, PermLocationRead, PermLocationCreate,
	PermLocationUpdate, PermLocationDelete, PermStockAdjust, PermStockReserve, PermMaintenance, PermIssueReport, PermIssueHandle, PermLabelPrint}

type apiEnv struct {
	*testenv.Env
	t      *testing.T
	authz  *testenv.Authz
	router *gin.Engine
	user   principal.Principal
}

func newAPI(t *testing.T) *apiEnv {
	t.Helper()
	gin.SetMode(gin.TestMode)
	e := &apiEnv{Env: testenv.New(t), t: t, authz: testenv.NewAuthz(allPerms...),
		user: principal.Principal{ID: testenv.User, Kind: principal.KindUser}}
	r := gin.New()
	r.Use(httpx.Problems(testenv.Logger()), func(c *gin.Context) {
		c.Request = c.Request.WithContext(principal.WithContext(c.Request.Context(), e.user))
	})
	(&Handler{Items: e.Items, Locations: e.Locations, Sites: e.Sites, Maintenance: e.Maintenance, Issues: e.Issues,
		History: e.History, Authz: e.authz}).Register(r)
	e.router = r
	return e
}

type response struct {
	*httptest.ResponseRecorder
	t *testing.T
}

// json decodes the body into v.
func (r response) json(v any) {
	r.t.Helper()
	if err := json.Unmarshal(r.Body.Bytes(), v); err != nil {
		r.t.Fatalf("decode %s: %v", r.Body.String(), err)
	}
}

// m decodes the body as an object.
func (r response) m() map[string]any {
	var v map[string]any
	r.json(&v)
	return v
}

func (e *apiEnv) send(req *http.Request) response {
	w := httptest.NewRecorder()
	e.router.ServeHTTP(w, req)
	return response{ResponseRecorder: w, t: e.t}
}

func (e *apiEnv) do(method, path string, body any) response {
	var rd *bytes.Reader
	switch b := body.(type) {
	case nil:
		rd = bytes.NewReader(nil)
	case string:
		rd = bytes.NewReader([]byte(b))
	default:
		raw, _ := json.Marshal(b)
		rd = bytes.NewReader(raw)
	}
	req := httptest.NewRequest(method, path, rd)
	if body != nil {
		req.Header.Set("Content-Type", "application/json")
	}
	return e.send(req)
}

// expect performs a request and fails unless the status matches.
func (e *apiEnv) expect(status int, method, path string, body any) response {
	e.t.Helper()
	r := e.do(method, path, body)
	if r.Code != status {
		e.t.Fatalf("%s %s: status %d, want %d: %s", method, path, r.Code, status, r.Body.String())
	}
	return r
}

// upload posts a CSV file as multipart field "file".
func (e *apiEnv) upload(path, csv string) response {
	var buf bytes.Buffer
	w := multipart.NewWriter(&buf)
	f, _ := w.CreateFormFile("file", "data.csv")
	_, _ = f.Write([]byte(csv))
	_ = w.Close()
	req := httptest.NewRequest(http.MethodPost, path, &buf)
	req.Header.Set("Content-Type", w.FormDataContentType())
	return e.send(req)
}

// id creates a resource and returns its ID.
func (e *apiEnv) id(path string, body any) string {
	e.t.Helper()
	return e.expect(http.StatusCreated, http.MethodPost, path, body).m()["id"].(string)
}

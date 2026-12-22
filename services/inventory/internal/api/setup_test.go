package api

import (
	"bytes"
	"encoding/json"
	"io"
	"mime/multipart"
	"net/http"
	"net/http/httptest"
	"strings"
	"testing"

	"github.com/Atelier-Epita/intranet/pkg/authzclient"
	"github.com/Atelier-Epita/intranet/pkg/testkit"
	"github.com/Atelier-Epita/intranet/services/inventory/internal/testenv"
)

// allPerms lists every inventory permission.
var allPerms = []string{PermRead, PermCreate, PermUpdate, PermDelete, PermReadAll, PermLocationRead, PermLocationCreate,
	PermLocationUpdate, PermLocationDelete, PermStockAdjust, PermStockReserve, PermMaintenance, PermIssueReport, PermIssueHandle, PermLabelPrint}

const (
	other    = "00000000-0000-4000-8000-000000000009"
	itemsURL = "/v1/inventory/items"
)

type apiEnv struct {
	*testenv.Env
	*testkit.API
	t     *testing.T
	h     *Handler
	authz *testkit.Authz
	user  string // user argument of testkit.API.Call
}

// newAPI serves the API to testenv.User, with every permission.
func newAPI(t *testing.T) *apiEnv {
	t.Helper()
	e := &apiEnv{Env: testenv.New(t), t: t, user: testenv.User}
	e.h = &Handler{Items: e.Items, Locations: e.Locations, Sites: e.Sites, Maintenance: e.Maintenance, Issues: e.Issues, History: e.History}
	e.grant(allPerms...)
	e.API = testkit.NewAPI(t, e.h.Register)
	return e
}

// grant replaces every permission by perms, granted everywhere.
func (e *apiEnv) grant(perms ...string) {
	e.authz = testkit.NewAuthz(PermReadAll)
	e.h.Authz = e.authz
	for _, p := range perms {
		e.authz.Grant("*", p, authzclient.Scope{All: true})
	}
}

func onSite(site string) authzclient.Scope { return authzclient.Scope{Sites: []string{site}} }

func onProject(id string) authzclient.Scope { return authzclient.Scope{Projects: []string{id}} }

// lastCheck returns the "permission target" of the last authorization check.
func (e *apiEnv) lastCheck() string {
	cs := e.authz.Checks()
	return cs[len(cs)-1]
}

type response struct {
	*httptest.ResponseRecorder
	t *testing.T
}

// json decodes the body into v.
func (r response) json(v any) {
	r.t.Helper()
	if err := json.Unmarshal(r.Body.Bytes(), v); err != nil {
		r.t.Fatalf("decode %s: %v", r.Body, err)
	}
}

// m decodes the body as an object.
func (r response) m() map[string]any {
	r.t.Helper()
	var v map[string]any
	r.json(&v)
	return v
}

// expect sends body (raw when it is a string) and fails unless the status matches.
func (e *apiEnv) expect(status int, method, path string, body any, headers ...string) response {
	e.t.Helper()
	if s, ok := body.(string); ok {
		body = strings.NewReader(s)
	}
	w := e.Call(method, path, e.user, body, headers...)
	if w.Code != status {
		e.t.Fatalf("%s %s: status %d, want %d: %s", method, path, w.Code, status, w.Body)
	}
	return response{ResponseRecorder: w, t: e.t}
}

// upload posts a CSV file as multipart field "file".
func (e *apiEnv) upload(status int, path, csv string) response {
	e.t.Helper()
	var buf bytes.Buffer
	w := multipart.NewWriter(&buf)
	f, _ := w.CreateFormFile("file", "data.csv")
	_, _ = io.WriteString(f, csv)
	_ = w.Close()
	return e.expect(status, http.MethodPost, path, &buf, "Content-Type", w.FormDataContentType())
}

// id creates a resource and returns its ID.
func (e *apiEnv) id(path string, body any) string {
	e.t.Helper()
	return e.expect(http.StatusCreated, http.MethodPost, path, body).m()["id"].(string)
}

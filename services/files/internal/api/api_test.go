package api

import (
	"bytes"
	"context"
	"encoding/json"
	"io"
	"log/slog"
	"mime/multipart"
	"net/http"
	"net/http/httptest"
	"strings"
	"testing"
	"time"

	"github.com/gin-gonic/gin"

	"github.com/Atelier-Epita/intranet/pkg/config"
	"github.com/Atelier-Epita/intranet/pkg/httpx"
	"github.com/Atelier-Epita/intranet/pkg/pagination"
	"github.com/Atelier-Epita/intranet/pkg/principal"
	"github.com/Atelier-Epita/intranet/pkg/problem"
	"github.com/Atelier-Epita/intranet/services/files/internal/file"
)

const owner = "atl:inventory:paris:item/01JAAAAAAAAAAAAAAAAAAAAAAA"

// fakeFiles records calls and returns err when set.
type fakeFiles struct {
	upload  file.Upload
	parents []string
	limit   int
	variant string
	err     error
}

func (f *fakeFiles) Upload(_ context.Context, in file.Upload) (file.File, error) {
	f.upload = in
	return file.File{ID: "01J", Name: in.Name}, f.err
}

func (f *fakeFiles) Get(_ context.Context, id string) (file.File, error) {
	return file.File{ID: id}, f.err
}

func (f *fakeFiles) List(_ context.Context, _ string, parents []string, p pagination.Params) (pagination.Page[file.File], error) {
	f.parents, f.limit = parents, p.Limit
	return pagination.Page[file.File]{Items: []file.File{{ID: "01J"}}}, f.err
}

func (f *fakeFiles) URL(_ context.Context, _, variant string) (file.Link, error) {
	f.variant = variant
	return file.Link{URL: "https://s3/x", Variant: variant, ExpiresAt: time.Unix(0, 0)}, f.err
}

func (f *fakeFiles) Delete(context.Context, string) error { return f.err }

func newServer(f *fakeFiles) http.Handler {
	s := httpx.New(config.Common{Service: "files", Env: config.EnvTest}, slog.New(slog.NewTextHandler(io.Discard, nil)))
	s.Engine.Use(func(c *gin.Context) {
		if c.GetHeader("X-Test-User") != "" {
			p := principal.Principal{ID: c.GetHeader("X-Test-User"), Kind: principal.KindUser}
			c.Request = c.Request.WithContext(principal.WithContext(c.Request.Context(), p))
		}
	})
	(&Handler{Files: f, MaxBytes: 1024}).Register(s.Engine)
	return s.Engine
}

type part struct{ name, filename, value string }

func form(parts ...part) (*bytes.Buffer, string) {
	var buf bytes.Buffer
	w := multipart.NewWriter(&buf)
	for _, p := range parts {
		if p.filename != "" {
			fw, _ := w.CreateFormFile(p.name, p.filename)
			_, _ = fw.Write([]byte(p.value))
			continue
		}
		_ = w.WriteField(p.name, p.value)
	}
	_ = w.Close()
	return &buf, w.FormDataContentType()
}

func do(h http.Handler, method, path string, body io.Reader, contentType string) *httptest.ResponseRecorder {
	r := httptest.NewRequest(method, path, body)
	r.Header.Set("X-Test-User", "u1")
	if contentType != "" {
		r.Header.Set("Content-Type", contentType)
	}
	w := httptest.NewRecorder()
	h.ServeHTTP(w, r)
	return w
}

func TestUpload(t *testing.T) {
	f := &fakeFiles{}
	h := newServer(f)
	body, ct := form(part{name: "owner", value: owner}, part{name: "parents", value: "a, b"},
		part{name: "parents", value: "c"}, part{name: "purpose", value: "photo"},
		part{name: "file", filename: "photo.jpg", value: "data"})
	w := do(h, http.MethodPost, "/v1/files", body, ct)
	if w.Code != http.StatusCreated {
		t.Fatalf("status %d: %s", w.Code, w.Body)
	}
	in := f.upload
	if in.Owner != owner || strings.Join(in.Parents, "|") != "a|b|c" || in.Purpose != "photo" || in.Name != "photo.jpg" || string(in.Data) != "data" {
		t.Fatalf("input: %+v", in)
	}
}

func TestUploadRejects(t *testing.T) {
	h := newServer(&fakeFiles{})
	big := strings.Repeat("x", 1025)
	many := make([]part, 0, 17)
	for range 17 {
		many = append(many, part{name: "purpose", value: "x"})
	}
	cases := map[string]struct {
		parts  []part
		status int
	}{
		"no file":       {[]part{{name: "owner", value: owner}}, http.StatusUnprocessableEntity},
		"two files":     {[]part{{name: "file", filename: "a", value: "1"}, {name: "file", filename: "b", value: "2"}}, http.StatusUnprocessableEntity},
		"too big":       {[]part{{name: "file", filename: "a", value: big}}, http.StatusRequestEntityTooLarge},
		"big field":     {[]part{{name: "owner", value: big}}, http.StatusUnprocessableEntity},
		"unknown field": {[]part{{name: "secret", value: "x"}}, http.StatusUnprocessableEntity},
		"many parents":  {[]part{{name: "parents", value: "a,b,c,d,e"}}, http.StatusUnprocessableEntity},
		"many parts":    {many, http.StatusBadRequest},
	}
	for name, c := range cases {
		body, ct := form(c.parts...)
		if w := do(h, http.MethodPost, "/v1/files", body, ct); w.Code != c.status {
			t.Errorf("%s: status %d, want %d: %s", name, w.Code, c.status, w.Body)
		}
	}
	if w := do(h, http.MethodPost, "/v1/files", strings.NewReader("{}"), "application/json"); w.Code != http.StatusBadRequest {
		t.Fatalf("json body: %d", w.Code)
	}
	body, ct := form(part{name: "file", filename: "a", value: strings.Repeat("x", 200<<10)})
	if w := do(h, http.MethodPost, "/v1/files", body, ct); w.Code != http.StatusRequestEntityTooLarge {
		t.Fatalf("content length: %d", w.Code)
	}
	// Streamed body without length: the MaxBytesReader stops it.
	body, ct = form(part{name: "owner", value: "x"}, part{name: "file", filename: "a", value: strings.Repeat("x", 200<<10)})
	r := httptest.NewRequest(http.MethodPost, "/v1/files", io.MultiReader(body))
	r.ContentLength = -1
	r.Header.Set("Content-Type", ct)
	r.Header.Set("X-Test-User", "u1")
	w := httptest.NewRecorder()
	h.ServeHTTP(w, r)
	if w.Code != http.StatusRequestEntityTooLarge {
		t.Fatalf("streamed: %d", w.Code)
	}
	body, ct = form(part{name: "file", filename: "a", value: "x"})
	truncated := bytes.NewReader(body.Bytes()[:body.Len()-10])
	if w := do(h, http.MethodPost, "/v1/files", truncated, ct); w.Code != http.StatusBadRequest {
		t.Fatalf("truncated: %d", w.Code)
	}
}

func TestReadEndpoints(t *testing.T) {
	f := &fakeFiles{}
	h := newServer(f)
	w := do(h, http.MethodGet, "/v1/files?owner="+owner+"&parents=p1&parents=p2&limit=5", nil, "")
	if w.Code != http.StatusOK || len(f.parents) != 2 || f.limit != 5 {
		t.Fatalf("list: %d %v %d", w.Code, f.parents, f.limit)
	}
	for path, status := range map[string]int{
		"/v1/files":                         http.StatusUnprocessableEntity,
		"/v1/files?owner=x&limit=0":         http.StatusBadRequest,
		"/v1/files/01J":                     http.StatusOK,
		"/v1/files/01J/url?variant=thumb":   http.StatusOK,
		"/v1/files/01J/url?variant=preview": http.StatusUnprocessableEntity,
	} {
		if w := do(h, http.MethodGet, path, nil, ""); w.Code != status {
			t.Errorf("%s: %d, want %d", path, w.Code, status)
		}
	}
	w = do(h, http.MethodGet, "/v1/files/01J/url", nil, "")
	var l file.Link
	if err := json.Unmarshal(w.Body.Bytes(), &l); err != nil || l.URL == "" || w.Header().Get("Cache-Control") != "no-store" {
		t.Fatalf("url: %v %s", err, w.Body)
	}
	if w := do(h, http.MethodDelete, "/v1/files/01J", nil, ""); w.Code != http.StatusNoContent {
		t.Fatalf("delete: %d", w.Code)
	}
	r := httptest.NewRequest(http.MethodGet, "/v1/files/01J", nil)
	w = httptest.NewRecorder()
	h.ServeHTTP(w, r)
	if w.Code != http.StatusUnauthorized {
		t.Fatalf("anonymous: %d", w.Code)
	}
}

func TestServiceErrors(t *testing.T) {
	f := &fakeFiles{err: problem.Forbidden("no")}
	h := newServer(f)
	body, ct := form(part{name: "file", filename: "a", value: "x"})
	for _, c := range []struct {
		method, path string
		body         io.Reader
		ct           string
	}{
		{http.MethodPost, "/v1/files", body, ct},
		{http.MethodGet, "/v1/files?owner=x", nil, ""},
		{http.MethodGet, "/v1/files/01J", nil, ""},
		{http.MethodGet, "/v1/files/01J/url", nil, ""},
		{http.MethodDelete, "/v1/files/01J", nil, ""},
	} {
		if w := do(h, c.method, c.path, c.body, c.ct); w.Code != http.StatusForbidden {
			t.Errorf("%s %s: %d", c.method, c.path, w.Code)
		}
	}
}

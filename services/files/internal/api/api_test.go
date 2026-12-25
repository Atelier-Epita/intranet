package api

import (
	"bytes"
	"context"
	"io"
	"mime/multipart"
	"net/http"
	"strings"
	"testing"
	"time"

	"github.com/Atelier-Epita/intranet/pkg/problem"
	"github.com/Atelier-Epita/intranet/pkg/testkit"
	"github.com/Atelier-Epita/intranet/services/files/internal/file"
)

const owner = "atl:inventory:paris:item/01JAAAAAAAAAAAAAAAAAAAAAAA"

// fakeFiles records calls and returns err when set.
type fakeFiles struct {
	upload  file.Upload
	parents []string
	limit   int
	variant string
	uploads []file.File
	user    string // given to Uploads
	err     error
}

func (f *fakeFiles) Upload(_ context.Context, in file.Upload) (file.File, error) {
	f.upload = in
	return file.File{ID: "01J", Name: in.Name}, f.err
}

func (f *fakeFiles) Get(_ context.Context, id string) (file.File, error) {
	return file.File{ID: id}, f.err
}

func (f *fakeFiles) List(_ context.Context, _ string, parents []string, _ string, limit int) ([]file.File, error) {
	f.parents, f.limit = parents, limit
	return []file.File{{ID: "01J"}}, f.err
}

func (f *fakeFiles) Uploads(_ context.Context, userID, _ string, _ int) ([]file.File, error) {
	f.user = userID
	return f.uploads, f.err
}

func (f *fakeFiles) URL(_ context.Context, _, variant string) (file.Link, error) {
	f.variant = variant
	return file.Link{URL: "https://s3/x", Variant: variant, ExpiresAt: time.Unix(0, 0)}, f.err
}

func (f *fakeFiles) Content(context.Context, string) (file.Variant, io.ReadCloser, error) {
	return file.Variant{ContentType: "application/pdf", Size: 5}, io.NopCloser(strings.NewReader("%PDF-")), f.err
}

func (f *fakeFiles) Delete(context.Context, string) error { return f.err }

func newAPI(t *testing.T, f *fakeFiles) *testkit.API {
	return testkit.NewAPI(t, (&Handler{Files: f, MaxBytes: 1024}).Register)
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

func TestUpload(t *testing.T) {
	f := &fakeFiles{}
	x := newAPI(t, f)
	body, ct := form(part{name: "owner", value: owner}, part{name: "parents", value: "a, b"},
		part{name: "parents", value: "c"}, part{name: "purpose", value: "photo"},
		part{name: "file", filename: "photo.jpg", value: "data"})
	x.Expect(x.Call(http.MethodPost, "/v1/files", "u1", body, "Content-Type", ct), http.StatusCreated, nil)
	in := f.upload
	if in.Owner != owner || strings.Join(in.Parents, "|") != "a|b|c" || in.Purpose != "photo" || in.Name != "photo.jpg" || string(in.Data) != "data" {
		t.Fatalf("input: %+v", in)
	}
}

func TestUploadRejects(t *testing.T) {
	x := newAPI(t, &fakeFiles{})
	big, huge := strings.Repeat("x", 1025), strings.Repeat("x", 200<<10)
	many := make([]part, 17)
	for i := range many {
		many[i] = part{name: "purpose", value: "x"}
	}
	for name, c := range map[string]struct {
		parts  []part
		status int
	}{
		"no file":        {[]part{{name: "owner", value: owner}}, http.StatusUnprocessableEntity},
		"two files":      {[]part{{name: "file", filename: "a", value: "1"}, {name: "file", filename: "b", value: "2"}}, http.StatusUnprocessableEntity},
		"too big":        {[]part{{name: "file", filename: "a", value: big}}, http.StatusRequestEntityTooLarge},
		"content length": {[]part{{name: "file", filename: "a", value: huge}}, http.StatusRequestEntityTooLarge},
		"big field":      {[]part{{name: "owner", value: big}}, http.StatusUnprocessableEntity},
		"unknown field":  {[]part{{name: "secret", value: "x"}}, http.StatusUnprocessableEntity},
		"many parents":   {[]part{{name: "parents", value: "a,b,c,d,e"}}, http.StatusUnprocessableEntity},
		"many parts":     {many, http.StatusBadRequest},
	} {
		t.Run(name, func(t *testing.T) {
			body, ct := form(c.parts...)
			if w := x.Call(http.MethodPost, "/v1/files", "u1", body, "Content-Type", ct); w.Code != c.status {
				t.Fatalf("status %d, want %d: %s", w.Code, c.status, w.Body)
			}
		})
	}
	x.Expect(x.Call(http.MethodPost, "/v1/files", "u1", map[string]any{}), http.StatusBadRequest, nil)
	// Streamed body without length: the MaxBytesReader stops it.
	body, ct := form(part{name: "owner", value: "x"}, part{name: "file", filename: "a", value: huge})
	x.Expect(x.Call(http.MethodPost, "/v1/files", "u1", io.MultiReader(body), "Content-Type", ct), http.StatusRequestEntityTooLarge, nil)
	body, ct = form(part{name: "file", filename: "a", value: "x"})
	truncated := bytes.NewReader(body.Bytes()[:body.Len()-10])
	x.Expect(x.Call(http.MethodPost, "/v1/files", "u1", truncated, "Content-Type", ct), http.StatusBadRequest, nil)
}

func TestReadEndpoints(t *testing.T) {
	f := &fakeFiles{}
	x := newAPI(t, f)
	x.Expect(x.Call(http.MethodGet, "/v1/files?owner="+owner+"&parents=p1&parents=p2&limit=5", "u1", nil), http.StatusOK, nil)
	if len(f.parents) != 2 || f.limit != 6 {
		t.Fatalf("list: %v %d", f.parents, f.limit)
	}
	for path, status := range map[string]int{
		"/v1/files":                         http.StatusUnprocessableEntity,
		"/v1/files?owner=x&limit=0":         http.StatusBadRequest,
		"/v1/files/01J":                     http.StatusOK,
		"/v1/files/01J/url?variant=thumb":   http.StatusOK,
		"/v1/files/01J/url?variant=preview": http.StatusUnprocessableEntity,
	} {
		if w := x.Call(http.MethodGet, path, "u1", nil); w.Code != status {
			t.Errorf("%s: %d, want %d", path, w.Code, status)
		}
	}
	w := x.Call(http.MethodGet, "/v1/files/01J/url", "u1", nil)
	var l file.Link
	x.Expect(w, http.StatusOK, &l)
	if l.URL == "" || w.Header().Get("Cache-Control") != "no-store" {
		t.Fatalf("url: %s", w.Body)
	}
	x.Expect(x.Call(http.MethodDelete, "/v1/files/01J", "u1", nil), http.StatusNoContent, nil)
	x.Expect(x.Call(http.MethodGet, "/v1/files/01J", "", nil), http.StatusUnauthorized, nil)
}

func TestServiceErrors(t *testing.T) {
	x := newAPI(t, &fakeFiles{err: problem.Forbidden("no")})
	body, ct := form(part{name: "file", filename: "a", value: "x"})
	x.Expect(x.Call(http.MethodPost, "/v1/files", "u1", body, "Content-Type", ct), http.StatusForbidden, nil)
	for path, method := range map[string]string{
		"/v1/files?owner=x": http.MethodGet, "/v1/files/01J": http.MethodGet,
		"/v1/files/01J/url": http.MethodGet, "/v1/files/01K": http.MethodDelete,
	} {
		if w := x.Call(method, path, "u1", nil); w.Code != http.StatusForbidden {
			t.Errorf("%s %s: %d", method, path, w.Code)
		}
	}
}

func TestContent(t *testing.T) {
	f := &fakeFiles{}
	x := newAPI(t, f)
	const path = "/internal/v1/files/01J/content"
	w := x.Call(http.MethodGet, path, "u1", nil)
	if w.Code != http.StatusOK || w.Body.String() != "%PDF-" || w.Header().Get("Content-Type") != "application/pdf" {
		t.Fatalf("content: %d %q %v", w.Code, w.Body, w.Header())
	}
	if w = x.Call(http.MethodGet, path, "", nil); w.Code != http.StatusUnauthorized {
		t.Fatalf("anonymous: %d", w.Code)
	}
	f.err = problem.Forbidden("permission denied")
	if w = x.Call(http.MethodGet, path, "u1", nil); w.Code != http.StatusForbidden {
		t.Fatalf("forbidden: %d", w.Code)
	}
}

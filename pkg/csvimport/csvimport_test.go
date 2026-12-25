package csvimport_test

import (
	"bytes"
	"errors"
	"io"
	"mime/multipart"
	"net/http"
	"net/http/httptest"
	"strings"
	"testing"

	"github.com/gin-gonic/gin"

	"github.com/Atelier-Epita/intranet/pkg/csvimport"
	"github.com/Atelier-Epita/intranet/pkg/csvx"
	"github.com/Atelier-Epita/intranet/pkg/problem"
	"github.com/Atelier-Epita/intranet/pkg/testkit"
)

type row struct{ name string }

var cols = []csvx.Column[row]{{Name: "name", Required: true, Get: func(r row) string { return r.name },
	Set: func(r *row, s string) error {
		if s == "bad" {
			return errors.New("invalid")
		}
		r.name = s
		return nil
	}}}

func upload(field, content string) (io.Reader, string) {
	var b bytes.Buffer
	w := multipart.NewWriter(&b)
	f, _ := w.CreateFormFile(field, "x.csv")
	_, _ = io.WriteString(f, content)
	_ = w.Close()
	return &b, w.FormDataContentType()
}

func TestImport(t *testing.T) {
	var written int
	api := testkit.NewAPI(t, func(r gin.IRouter) {
		r.POST("/import", func(c *gin.Context) {
			rows, errs, ok := csvimport.Read(c, cols)
			if !ok {
				return
			}
			for _, r := range rows {
				if r.Value.name == "taken" {
					errs = append(errs, csvimport.LineErrors(r.Line, problem.Validation(map[string]string{"site": "x", "name": "taken"}))...)
				}
			}
			csvimport.Finish(c, len(rows), errs, func() []csvimport.Line {
				written += len(rows)
				return []csvimport.Line{{Line: 2, ID: "I1"}}
			})
		})
	})
	send := func(path, field, content string) *httptest.ResponseRecorder {
		body, typ := upload(field, content)
		return api.Call(http.MethodPost, path, "u", body, "Content-Type", typ)
	}
	for _, tc := range []struct {
		name, path, field, content string
		status                     int
		body                       string
		written                    int
	}{
		{"dry run", "/import?dry_run=true", "file", "name\na\n", 200, `{"dry_run":true,"valid":1,"errors":[]}`, 0},
		{"import", "/import", "file", "name\na\n", 200, `{"dry_run":false,"valid":1,"errors":[],"lines":[{"line":2,"id":"I1"}]}`, 1},
		{"invalid lines", "/import", "file", "name\ntaken\nbad\n", 422, `{"dry_run":false,"valid":0,"errors":[` +
			`{"line":2,"column":"name","message":"taken"},{"line":2,"column":"site","message":"x"},{"line":3,"column":"name","message":"invalid"}]}`, 0},
		{"missing file", "/import", "other", "name\na\n", 400, "", 0},
		{"too many rows", "/import", "file", "name\n" + strings.Repeat("a\n", 5001), 400, "", 0},
		{"too large", "/import", "file", strings.Repeat("a", 6<<20), 400, "", 0},
	} {
		written = 0
		w := send(tc.path, tc.field, tc.content)
		if w.Code != tc.status || tc.body != "" && w.Body.String() != tc.body || written != tc.written {
			t.Errorf("%s: %d %s, %d written", tc.name, w.Code, w.Body, written)
		}
	}
	if e := csvimport.LineErrors(4, problem.Conflict("duplicate", "x")); len(e) != 1 || e[0].Message != "duplicate" {
		t.Errorf("error without fields: %+v", e)
	}
}

func TestExport(t *testing.T) {
	api := testkit.NewAPI(t, func(r gin.IRouter) {
		r.GET("/export", func(c *gin.Context) {
			s, err := csvimport.Export(c, "rows.csv", cols)
			if err == nil {
				err = errors.Join(s.Write(row{"=1+1"}), s.Close())
			}
			if err != nil {
				t.Error(err)
			}
		})
	})
	w := api.Call(http.MethodGet, "/export", "u", nil)
	if w.Body.String() != "\ufeffname\n'=1+1\n" || w.Header().Get("Content-Disposition") != `attachment; filename="rows.csv"` ||
		w.Header().Get("Content-Type") != "text/csv; charset=utf-8" {
		t.Fatalf("%q %v", w.Body, w.Header())
	}
}

func TestReportIsLimited(t *testing.T) {
	api := testkit.NewAPI(t, func(r gin.IRouter) {
		r.POST("/import", func(c *gin.Context) {
			rows, errs, ok := csvimport.Read(c, cols)
			if !ok {
				return
			}
			for _, r := range rows {
				errs = append(errs, csvimport.LineErrors(r.Line, problem.Conflict("taken", "taken"))...)
			}
			csvimport.Finish(c, len(rows), errs, nil)
		})
	})
	body, contentType := upload("file", "name\n"+strings.Repeat("a\n", 4000))
	var rep struct{ Errors []csvx.LineError }
	api.Expect(api.Call(http.MethodPost, "/import", "u1", body, "Content-Type", contentType), http.StatusUnprocessableEntity, &rep)
	if n := len(rep.Errors); n != 1001 || !strings.Contains(rep.Errors[n-1].Message, "too many errors") {
		t.Fatalf("%d errors", n)
	}
}

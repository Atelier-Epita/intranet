package api

import (
	"bytes"
	"mime/multipart"
	"net/http"
	"net/http/httptest"
	"strings"
	"testing"

	"github.com/Atelier-Epita/intranet/services/finance/internal/template"
)

const templatesPath = "/v1/finance/quote-templates"

// upload posts a template archive.
func (x *harness) upload(path, user string, archive []byte, note string) *httptest.ResponseRecorder {
	x.t.Helper()
	var body bytes.Buffer
	w := multipart.NewWriter(&body)
	part, err := w.CreateFormFile("file", "modele.zip")
	if err == nil {
		_, err = part.Write(archive)
	}
	if err == nil {
		err = w.WriteField("change_note", note)
	}
	if err != nil || w.Close() != nil {
		x.t.Fatal(err)
	}
	return x.Call(http.MethodPost, path, user, &body, "Content-Type", w.FormDataContentType())
}

func TestQuoteTemplates(t *testing.T) {
	x := newHarness(t)
	good, err := template.Builtin().Zip()
	if err != nil {
		t.Fatal(err)
	}
	bad, err := template.Bundle{"main.typ": []byte("#nope")}.Zip()
	if err != nil {
		t.Fatal(err)
	}
	x.Expect(x.upload(templatesPath, member, good, ""), http.StatusForbidden, nil)
	x.Expect(x.upload(templatesPath, treasurer, make([]byte, template.MaxZipBytes+1<<17), ""), http.StatusBadRequest, nil)
	x.Expect(x.upload(templatesPath, treasurer, []byte("x"), ""), http.StatusUnprocessableEntity, nil)
	x.Expect(x.Call(http.MethodPost, templatesPath, treasurer, nil), http.StatusBadRequest, nil)
	w := x.upload(templatesPath+"/preview", treasurer, bad, "")
	x.Expect(w, http.StatusUnprocessableEntity, nil)
	if !strings.Contains(w.Body.String(), "unknown variable: nope") {
		t.Errorf("no Typst error: %s", w.Body)
	}
	w = x.upload(templatesPath+"/preview", treasurer, good, "")
	x.Expect(w, http.StatusOK, nil)
	if w.Header().Get("Content-Type") != mimePDF {
		t.Errorf("preview type %s", w.Header().Get("Content-Type"))
	}

	var v template.Version
	x.Expect(x.upload(templatesPath, treasurer, good, "Nouveau logo"), http.StatusCreated, &v)
	if v.Number != 2 || v.ChangeNote != "Nouveau logo" || !v.Current {
		t.Errorf("published %+v", v)
	}
	var page listPage[template.Version]
	x.Expect(x.Call(http.MethodGet, templatesPath+"?limit=1", treasurer, nil), http.StatusOK, &page)
	if len(page.Items) != 1 || page.Items[0].ID != v.ID || page.NextCursor == "" {
		t.Fatalf("list %+v", page)
	}
	x.Expect(x.Call(http.MethodGet, templatesPath+"?cursor="+page.NextCursor, treasurer, nil), http.StatusOK, &page)
	old := page.Items[0].ID
	x.Expect(x.Call(http.MethodPost, templatesPath+"/"+old+"/restore", treasurer, nil), http.StatusOK, &v)
	if v.ID != old || !v.Current {
		t.Errorf("restored %+v", v)
	}
	w = x.Call(http.MethodGet, templatesPath+"/"+old+"/archive", treasurer, nil)
	x.Expect(w, http.StatusOK, nil)
	if !strings.Contains(w.Header().Get("Content-Disposition"), "modele-devis-v1.zip") {
		t.Errorf("archive name %s", w.Header().Get("Content-Disposition"))
	}
	x.Expect(x.Call(http.MethodGet, templatesPath+"/"+old+"/preview", treasurer, nil), http.StatusOK, nil)
	x.Expect(x.Call(http.MethodGet, templatesPath+"/x/preview", treasurer, nil), http.StatusNotFound, nil)
}

package api

import (
	"bytes"
	"net/http"
	"strings"
	"testing"

	"github.com/Atelier-Epita/intranet/pkg/authzclient"
	"github.com/Atelier-Epita/intranet/services/borrowing/internal/clients"
	"github.com/Atelier-Epita/intranet/services/borrowing/internal/person"
	"github.com/Atelier-Epita/intranet/services/borrowing/internal/testenv"
)

const admin = testenv.Admin

func personFields() map[string]string {
	in := testenv.PersonInput()
	return map[string]string{"first_name": in.FirstName, "last_name": in.LastName, "birth_date": in.BirthDate,
		"email": in.Email, "document_type": in.DocumentType, "site_id": in.SiteID}
}

func (x *harness) createPerson() person.View {
	x.t.Helper()
	ct, body := form(personFields(), "photo", testenv.JPEG)
	var v person.View
	x.expect(x.do(http.MethodPost, "/v1/borrowing/persons", admin, ct, body), http.StatusCreated, &v)
	return v
}

func TestPersons(t *testing.T) {
	x := newHarness(t)
	v := x.createPerson()
	if v.DisplayName != "Élodie Martin" || !v.HasPhoto {
		t.Fatalf("created %+v", v)
	}
	x.expect(x.call(http.MethodPost, "/v1/borrowing/persons", admin, testenv.PersonInput()), http.StatusCreated, nil)
	x.expect(x.call(http.MethodPost, "/v1/borrowing/persons", testenv.Member, testenv.PersonInput()), http.StatusForbidden, nil)
	x.expect(x.call(http.MethodPost, "/v1/borrowing/persons", admin, person.Input{SiteID: "Bad Site"}), http.StatusUnprocessableEntity, nil)
	x.expect(x.call(http.MethodPost, "/v1/borrowing/persons", "", nil), http.StatusUnauthorized, nil)
	ct, body := form(personFields(), "photo", []byte("%PDF-1.7"))
	x.expect(x.do(http.MethodPost, "/v1/borrowing/persons", admin, ct, body), http.StatusUnsupportedMediaType, nil)
	ct, body = form(personFields(), "photo", make([]byte, testenv.MaxPhotoBytes+1))
	x.expect(x.do(http.MethodPost, "/v1/borrowing/persons", admin, ct, body), http.StatusRequestEntityTooLarge, nil)
	x.expect(x.do(http.MethodPost, "/v1/borrowing/persons", admin, "multipart/form-data; boundary=x", strings.NewReader("junk")),
		http.StatusBadRequest, nil)

	path := "/v1/borrowing/persons/" + v.ID
	x.expect(x.call(http.MethodGet, path, admin, nil), http.StatusOK, nil)
	x.expect(x.call(http.MethodGet, path, testenv.Member, nil), http.StatusForbidden, nil)
	x.expect(x.call(http.MethodGet, "/v1/borrowing/persons/nope", admin, nil), http.StatusNotFound, nil)
	var u person.View
	x.expect(x.call(http.MethodPatch, path, admin, map[string]string{"last_name": "Durand"}), http.StatusOK, &u)
	if u.DisplayName != "Élodie Durand" {
		t.Fatalf("patched %+v", u)
	}
	x.expect(x.call(http.MethodPatch, path, admin, map[string]string{"birth_date": "x"}), http.StatusUnprocessableEntity, nil)
	x.expect(x.call(http.MethodPatch, path, testenv.Member, map[string]string{}), http.StatusForbidden, nil)

	ct, body = form(nil, "photo", testenv.JPEG)
	x.expect(x.do(http.MethodPut, path+"/photo", admin, ct, body), http.StatusOK, nil)
	ct, body = form(nil, "", nil)
	x.expect(x.do(http.MethodPut, path+"/photo", admin, ct, body), http.StatusUnprocessableEntity, nil)
	ct, body = form(nil, "photo", []byte("x"))
	x.expect(x.do(http.MethodPut, path+"/photo", admin, ct, body), http.StatusUnsupportedMediaType, nil)
	x.expect(x.do(http.MethodPut, path+"/photo", testenv.Member, ct, body), http.StatusForbidden, nil)

	var page struct {
		Items      []person.View `json:"items"`
		NextCursor string        `json:"next_cursor"`
	}
	x.expect(x.call(http.MethodGet, "/v1/borrowing/persons?limit=1&q=elodie", admin, nil), http.StatusOK, &page)
	if len(page.Items) != 1 || page.NextCursor == "" {
		t.Fatalf("page %+v", page)
	}
	x.expect(x.call(http.MethodGet, "/v1/borrowing/persons?cursor="+page.NextCursor, admin, nil), http.StatusOK, &page)
	x.expect(x.call(http.MethodGet, "/v1/borrowing/persons", testenv.Member, nil), http.StatusOK, &page)
	if len(page.Items) != 0 {
		t.Fatal("persons listed without scope")
	}
	x.expect(x.call(http.MethodGet, "/v1/borrowing/persons?status=x", admin, nil), http.StatusUnprocessableEntity, nil)
	x.expect(x.call(http.MethodGet, "/v1/borrowing/persons?limit=0", admin, nil), http.StatusBadRequest, nil)
	x.authz.Fail = true
	x.expect(x.call(http.MethodGet, "/v1/borrowing/persons", admin, nil), http.StatusServiceUnavailable, nil)
}

func TestIdentityAccess(t *testing.T) {
	x := newHarness(t)
	v := x.createPerson()
	x.authz.Grant(testenv.Member, PermPersonManage, authzclient.Scope{All: true})
	for _, sub := range []string{"/identity", "/photo"} {
		path := "/v1/borrowing/persons/" + v.ID + sub
		w := x.call(http.MethodGet, path, testenv.Member+"+", nil)
		x.expect(w, http.StatusForbidden, nil)
		w = x.call(http.MethodGet, path, admin, nil)
		if w.Code != http.StatusForbidden || code(w) != "step_up_required" {
			t.Fatalf("%s without step-up: %d %s", sub, w.Code, w.Body)
		}
		w = x.call(http.MethodGet, path, admin+"+", nil)
		x.expect(w, http.StatusOK, nil)
		if w.Header().Get("Cache-Control") != "no-store" {
			t.Fatal("identity data cacheable")
		}
		if sub == "/photo" && (!bytes.Equal(w.Body.Bytes(), testenv.JPEG) || w.Header().Get("Content-Type") != "image/jpeg") {
			t.Fatalf("photo %q", w.Header().Get("Content-Type"))
		}
		if sub == "/identity" && !strings.Contains(w.Body.String(), `"birth_date":"1999-04-01"`) {
			t.Fatalf("identity %s", w.Body)
		}
	}
	if recs := x.env.Audits(t, PermIdentityRead); len(recs) != 2 || recs[0].ActorID != admin {
		t.Fatalf("identity reads audited %d", len(recs))
	}
	x.env.Blobs.Fail = errTest
	x.expect(x.call(http.MethodGet, "/v1/borrowing/persons/"+v.ID+"/photo", admin+"+", nil), http.StatusServiceUnavailable, nil)
}

func TestExtract(t *testing.T) {
	x := newHarness(t)
	birth := "1999-04-01"
	x.env.Upstream.Identity = clients.Identity{DocumentType: "fr_id_card", FirstName: "Élodie", LastName: "Martin", BirthDate: &birth}
	path := "/v1/borrowing/identity/extract"
	ct, body := form(map[string]string{"kind": "fr_id_card"}, "image", testenv.JPEG)
	var id clients.Identity
	w := x.do(http.MethodPost, path, admin, ct, body)
	x.expect(w, http.StatusOK, &id)
	if id.LastName != "Martin" || w.Header().Get("Cache-Control") != "no-store" || x.env.Blobs.Len() != 0 {
		t.Fatalf("extract %+v", id)
	}
	if len(x.env.Audits(t, "borrowing.identity.extract")) != 1 {
		t.Fatal("extraction not audited")
	}
	ct, body = form(map[string]string{"kind": "passport"}, "image", testenv.JPEG)
	x.expect(x.do(http.MethodPost, path, admin, ct, body), http.StatusUnprocessableEntity, nil)
	ct, body = form(nil, "", nil)
	x.expect(x.do(http.MethodPost, path, admin, ct, body), http.StatusUnprocessableEntity, nil)
	ct, body = form(nil, "image", []byte("%PDF"))
	x.expect(x.do(http.MethodPost, path, admin, ct, body), http.StatusUnsupportedMediaType, nil)
	ct, body = form(nil, "image", testenv.JPEG)
	x.expect(x.do(http.MethodPost, path, testenv.Member, ct, body), http.StatusForbidden, nil)
	x.env.Upstream.Force("/v1/extract", http.StatusUnprocessableEntity)
	ct, body = form(nil, "image", testenv.JPEG)
	x.expect(x.do(http.MethodPost, path, admin, ct, body), http.StatusUnprocessableEntity, nil)
}

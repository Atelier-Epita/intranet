package file

import (
	"bytes"
	"context"
	"net/http"
	"testing"

	"github.com/Atelier-Epita/intranet/services/files/internal/testimg"
)

func TestUploadImage(t *testing.T) {
	e := newEnv(t)
	f, err := e.svc.Upload(asUser(), Upload{Owner: item, Parents: []string{proj}, Purpose: "photo",
		Name: "../IMG_0001.JPG", Data: testimg.JPEG(200, 100, 6)})
	if err != nil {
		t.Fatal(err)
	}
	if f.Name != "IMG_0001.webp" || f.ContentType != "image/webp" || f.SiteID != "paris" || f.UploadedBy != user ||
		len(f.SHA256) != 64 || len(f.Variants) != 2 || f.Purpose != "photo" || !f.CreatedAt.Equal(e.clock.Now()) {
		t.Fatalf("file: %+v", f)
	}
	c := e.authz.last()
	if c.perm != "inventory.item.update" || c.target != item || len(c.parents) != 1 ||
		c.parents[0] != "atl:settings:paris:site/paris" || len(f.Parents) != 2 || f.Parents[1] != proj {
		t.Fatalf("check: %+v", c)
	}
	key := "inventory/paris/item/01JAAAAAAAAAAAAAAAAAAAAAAA/" + f.ID + "/original"
	b, ok := e.blobs.objects[key]
	if !ok || b.obj.Disposition != "inline; filename=IMG_0001.webp" || bytes.Contains(b.data, []byte(testimg.Marker)) {
		t.Fatalf("stored: %v %+v", ok, b.obj)
	}
	if e.blobs.count() != 2 || len(e.Published(t, "files.file.v1", EventUploaded)) != 1 || len(e.Audits(t, ActionUpload)) != 1 {
		t.Fatal("blobs, event or audit record missing")
	}
}

func TestUploadGlobalOwnerAndDocuments(t *testing.T) {
	e := newEnv(t)
	owner := "atl:members:*:member/" + user
	f, err := e.svc.Upload(asUser(), Upload{Owner: owner, Name: "notes.txt", Data: []byte("bonjour")})
	if err != nil {
		t.Fatal(err)
	}
	if f.SiteID != "*" || len(f.Parents) != 0 || f.Name != "notes.txt" || f.ContentType != "text/plain; charset=utf-8" {
		t.Fatalf("file: %+v", f)
	}
	if _, ok := e.blobs.objects["members/global/member/"+user+"/"+f.ID+"/original"]; !ok {
		t.Fatal("global key")
	}
	if _, err := e.svc.Upload(asUser(), Upload{Owner: proj, Name: "logo.svg", Data: []byte(testimg.HostileSVG)}); err != nil {
		t.Fatal(err)
	}
	if e.authz.last().perm != "projects.file.write" {
		t.Fatal("project permission")
	}
}

func TestUploadRejects(t *testing.T) {
	e := newEnv(t)
	jpg := testimg.JPEG(8, 8, 1)
	cases := []struct {
		name   string
		in     Upload
		status int
	}{
		{"bad owner", Upload{Owner: "nope", Data: jpg}, http.StatusUnprocessableEntity},
		{"pattern owner", Upload{Owner: "atl:inventory:paris:item/*", Data: jpg}, http.StatusUnprocessableEntity},
		{"no path", Upload{Owner: "atl:inventory:paris:", Data: jpg}, http.StatusUnprocessableEntity},
		{"files owner", Upload{Owner: "atl:files:paris:file/x", Data: jpg}, http.StatusUnprocessableEntity},
		{"odd id", Upload{Owner: "atl:inventory:paris:item/a%b", Data: jpg}, http.StatusUnprocessableEntity},
		{"other site parent", Upload{Owner: item, Parents: []string{"atl:projects:lyon:project/x"}, Data: jpg}, http.StatusUnprocessableEntity},
		{"wrong site parent", Upload{Owner: item, Parents: []string{"atl:settings:paris:site/lyon"}, Data: jpg}, http.StatusUnprocessableEntity},
		{"other parent", Upload{Owner: item, Parents: []string{"atl:inventory:paris:item/x"}, Data: jpg}, http.StatusUnprocessableEntity},
		{"bad parent", Upload{Owner: item, Parents: []string{"x"}, Data: jpg}, http.StatusUnprocessableEntity},
		{"global parent", Upload{Owner: "atl:members:*:member/x", Parents: []string{proj}, Data: jpg}, http.StatusUnprocessableEntity},
		{"many parents", Upload{Owner: item, Parents: []string{proj, proj, proj, proj, proj}, Data: jpg}, http.StatusUnprocessableEntity},
		{"purpose", Upload{Owner: item, Purpose: "Photo!", Data: jpg}, http.StatusUnprocessableEntity},
		{"unknown permission", Upload{Owner: "atl:foo:paris:bar/x", Data: jpg}, http.StatusForbidden},
		{"denied", Upload{Owner: "atl:events:paris:event/x", Data: jpg}, http.StatusForbidden},
		{"empty", Upload{Owner: item}, http.StatusUnprocessableEntity},
		{"too big", Upload{Owner: item, Data: make([]byte, 2<<20)}, http.StatusRequestEntityTooLarge},
		{"unsupported", Upload{Owner: item, Name: "a.exe", Data: []byte("MZ")}, http.StatusUnsupportedMediaType},
		{"unreadable", Upload{Owner: item, Data: []byte("\x89PNG\r\n\x1a\nxx")}, http.StatusUnprocessableEntity},
		{"pixels", Upload{Owner: item, Data: testimg.PNG(2000, 1000)}, http.StatusRequestEntityTooLarge},
	}
	for _, c := range cases {
		_, err := e.svc.Upload(asUser(), c.in)
		if err == nil {
			t.Fatalf("%s: accepted", c.name)
		}
		wantStatus(t, err, c.status)
	}
	if e.blobs.count() != 0 {
		t.Fatal("rejected uploads must not store objects")
	}
}

func TestUploadStorageFailureCleansUp(t *testing.T) {
	e := newEnv(t)
	e.blobs.failPut, e.blobs.failPutAfter = errBoom, 1
	_, err := e.svc.Upload(asUser(), Upload{Owner: item, Data: testimg.JPEG(8, 8, 1)})
	wantStatus(t, err, http.StatusServiceUnavailable)
	if e.blobs.count() != 0 {
		t.Fatal("partial upload left objects")
	}
	e.blobs.failPut, e.blobs.failDelete = errBoom, errBoom
	_, err = e.svc.Upload(asUser(), Upload{Owner: item, Data: testimg.JPEG(8, 8, 1)})
	wantStatus(t, err, http.StatusServiceUnavailable)
}

func TestUploadDatabaseFailureCleansUp(t *testing.T) {
	e := newEnv(t)
	if err := e.svc.Store.Client.Disconnect(context.Background()); err != nil {
		t.Fatal(err)
	}
	_, err := e.svc.Upload(asUser(), Upload{Owner: item, Data: []byte("hello"), Name: "a.txt"})
	wantStatus(t, err, http.StatusServiceUnavailable)
	if e.blobs.count() != 0 {
		t.Fatal("objects of an unrecorded file must be removed")
	}
	_, err = e.svc.Get(asUser(), "01JAAAAAAAAAAAAAAAAAAAAAAA")
	wantStatus(t, err, http.StatusServiceUnavailable)
	_, err = e.svc.List(asUser(), item, nil, "", 1)
	wantStatus(t, err, http.StatusServiceUnavailable)
	_, err = e.svc.DeleteByOwner(asUser(), item)
	wantStatus(t, err, http.StatusServiceUnavailable)
	_, err = e.svc.PurgeDue(asUser())
	wantStatus(t, err, http.StatusServiceUnavailable)
}

func TestUploadCancelledWhileWaiting(t *testing.T) {
	e := newEnv(t)
	e.svc.Workers <- struct{}{}
	ctx, cancel := context.WithCancel(asUser())
	cancel()
	_, err := e.svc.Upload(ctx, Upload{Owner: item, Name: "a.txt", Data: []byte("x")})
	wantStatus(t, err, http.StatusServiceUnavailable)
	if e.blobs.count() != 0 {
		t.Fatal("cancelled upload stored")
	}
}

package file

import (
	"net/http"
	"net/http/httptest"
	"testing"
	"time"

	"github.com/Atelier-Epita/intranet/services/files/internal/delegate"
	"github.com/Atelier-Epita/intranet/services/files/internal/testimg"
)

// The projects delegate tells adding a file apart from deleting one.
func TestDelegatedProjectUpload(t *testing.T) {
	const owner = "atl:projects:paris:project/01JFFFFFFFFFFFFFFFFFFFFFFF"
	e := newEnv(t)
	d := &fakeDelegate{status: map[string]int{owner + " create": http.StatusNoContent}}
	srv := httptest.NewServer(d)
	t.Cleanup(srv.Close)
	e.svc.Delegate = delegate.New(map[string]string{"projects": srv.URL}, time.Second)
	e.authz.allow["projects.file.write"] = false

	f, err := e.svc.Upload(asToken(), Upload{Owner: owner, Name: "a.jpg", Data: testimg.JPEG(8, 8, 1)})
	if err != nil {
		t.Fatal(err)
	}
	wantStatus(t, e.svc.Delete(asToken(), f.ID), http.StatusForbidden)
}

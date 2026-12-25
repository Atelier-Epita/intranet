package file

import (
	"testing"

	"github.com/Atelier-Epita/intranet/pkg/testkit"
	"github.com/Atelier-Epita/intranet/services/files/internal/testimg"
)

// TestUploads: a user finds the live files they sent, not those of the others.
func TestUploads(t *testing.T) {
	e := newEnv(t)
	first := e.upload(t, item, "a.png", testimg.PNG(4, 4))
	second := e.upload(t, item, "b.png", testimg.PNG(4, 4))
	deleted := e.upload(t, item, "c.png", testimg.PNG(4, 4))
	if err := e.svc.Delete(asUser(), deleted.ID); err != nil {
		t.Fatal(err)
	}
	if _, err := e.svc.Upload(testkit.As("someone"), Upload{Owner: item, Name: "d.png", Data: testimg.PNG(4, 4)}); err != nil {
		t.Fatal(err)
	}
	fs, err := e.svc.Uploads(t.Context(), user, "", 10)
	if err != nil || len(fs) != 2 || fs[0].ID != first.ID || fs[1].ID != second.ID {
		t.Fatalf("uploads %v %+v", err, fs)
	}
	if fs, err = e.svc.Uploads(t.Context(), user, first.ID, 10); err != nil || len(fs) != 1 || fs[0].ID != second.ID {
		t.Fatalf("page 2 %v %+v", err, fs)
	}
}

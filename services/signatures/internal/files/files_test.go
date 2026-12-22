package files

import (
	"context"
	"crypto/ed25519"
	"encoding/base64"
	"io"
	"net/http"
	"net/http/httptest"
	"testing"

	"github.com/Atelier-Epita/intranet/pkg/principal"
	"github.com/Atelier-Epita/intranet/pkg/problem"
)

func TestUpload(t *testing.T) {
	s, err := principal.NewSigner(base64.StdEncoding.EncodeToString(make([]byte, ed25519.SeedSize)))
	if err != nil {
		t.Fatal(err)
	}
	v, err := principal.NewVerifier(s.PublicKey())
	if err != nil {
		t.Fatal(err)
	}
	status := http.StatusCreated
	srv := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		p, err := v.Verify(r.Header.Get(principal.Header))
		if err != nil || p.ID != "signatures" || p.Kind != principal.KindService {
			t.Errorf("principal %+v %v", p, err)
		}
		if err := r.ParseMultipartForm(1 << 20); err != nil {
			t.Fatal(err)
		}
		f, _, _ := r.FormFile("file")
		data, _ := io.ReadAll(f)
		if r.FormValue("owner") != "o" || r.FormValue("purpose") != "p" || r.FormValue("parents") != "a,b" || string(data) != "%PDF" {
			t.Errorf("form %v", r.MultipartForm.Value)
		}
		w.WriteHeader(status)
		_, _ = w.Write([]byte(`{"id":"f1"}`))
	}))
	defer srv.Close()
	c, ctx := New(srv.URL, s), context.Background()
	if id, err := c.Upload(ctx, "o", []string{"a", "b"}, "x.pdf", "p", []byte("%PDF")); err != nil || id != "f1" {
		t.Fatalf("upload %q %v", id, err)
	}
	for answer, want := range map[int]int{
		http.StatusForbidden:           http.StatusBadGateway,
		http.StatusUnprocessableEntity: http.StatusBadGateway,
		http.StatusServiceUnavailable:  http.StatusServiceUnavailable,
	} {
		status = answer
		if _, err := c.Upload(ctx, "o", []string{"a", "b"}, "x.pdf", "p", []byte("%PDF")); problem.From(err).Status != want {
			t.Errorf("%d: %v", answer, err)
		}
	}
}

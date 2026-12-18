package files

import (
	"context"
	"crypto/ed25519"
	"crypto/rand"
	"encoding/base64"
	"io"
	"net/http"
	"net/http/httptest"
	"testing"

	"github.com/Atelier-Epita/intranet/pkg/principal"
	"github.com/Atelier-Epita/intranet/pkg/problem"
)

func signer(t *testing.T) (*principal.Signer, *principal.Verifier) {
	t.Helper()
	_, priv, err := ed25519.GenerateKey(rand.Reader)
	if err != nil {
		t.Fatal(err)
	}
	s, err := principal.NewSigner(base64.StdEncoding.EncodeToString(priv))
	if err != nil {
		t.Fatal(err)
	}
	v, err := principal.NewVerifier(s.PublicKey())
	if err != nil {
		t.Fatal(err)
	}
	return s, v
}

func TestUpload(t *testing.T) {
	s, v := signer(t)
	status := http.StatusCreated
	srv := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		p, err := v.Verify(r.Header.Get(principal.Header))
		if err != nil || p.ID != ServiceID || p.Kind != principal.KindService {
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
	c := &Client{BaseURL: srv.URL, HTTP: srv.Client(), Signer: s}
	ctx := context.Background()
	if id, err := c.Upload(ctx, "o", []string{"a", "b"}, "x.pdf", "p", []byte("%PDF")); err != nil || id != "f1" {
		t.Fatalf("upload %q %v", id, err)
	}
	status = http.StatusForbidden
	if _, err := c.Upload(ctx, "o", []string{"a", "b"}, "x.pdf", "p", []byte("%PDF")); problem.From(err).Status != http.StatusBadGateway {
		t.Fatalf("403: %v", err)
	}
	status = http.StatusServiceUnavailable
	if _, err := c.Upload(ctx, "o", []string{"a", "b"}, "x.pdf", "p", []byte("%PDF")); problem.From(err).Status != http.StatusServiceUnavailable {
		t.Fatalf("503: %v", err)
	}
	c.BaseURL = "http://127.0.0.1:1"
	if _, err := c.Upload(ctx, "o", nil, "x.pdf", "p", []byte("%PDF")); problem.From(err).Status != http.StatusServiceUnavailable {
		t.Fatalf("down: %v", err)
	}
}

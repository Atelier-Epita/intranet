package clients

import (
	"context"
	"errors"
	"io"
	"net/http"
	"net/http/httptest"
	"strings"
	"testing"

	"github.com/Atelier-Epita/intranet/pkg/principal"
	"github.com/Atelier-Epita/intranet/pkg/problem"
	"github.com/Atelier-Epita/intranet/pkg/svcclient"
)

const seed = "ZGV2LW9ubHktZWQyNTUxOS1zZWVkLTMyLWJ5dGVzISE="

func TestOrganization(t *testing.T) {
	signer, err := principal.NewSigner(seed)
	if err != nil {
		t.Fatal(err)
	}
	verifier, _ := principal.NewVerifier(signer.PublicKey())
	srv := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		if r.URL.Path != "/v1/authz/settings/organization" {
			w.WriteHeader(http.StatusNotFound)
			return
		}
		p, err := verifier.Verify(r.Header.Get(principal.Header))
		if err != nil || p.Kind != principal.KindService || p.ID != "finance" {
			w.WriteHeader(http.StatusUnauthorized)
			return
		}
		_, _ = io.WriteString(w, `{"legal_name":"Atelier","siret":"12345678900012","contact_email":"contact@example.org"}`)
	}))
	defer srv.Close()
	org, err := NewAuthz(srv.URL, signer).Organization(context.Background())
	if err != nil || org.LegalName != "Atelier" || org.SIRET != "12345678900012" || org.ContactEmail != "contact@example.org" {
		t.Fatalf("%+v %v", org, err)
	}
	if _, err := NewAuthz(srv.URL+"/x", signer).Organization(context.Background()); problem.From(err).Status != http.StatusBadGateway {
		t.Fatalf("404: %v", err)
	}
	if _, err := NewAuthz("http://127.0.0.1:1", signer).Organization(context.Background()); problem.From(err).Status != http.StatusServiceUnavailable {
		t.Fatalf("down: %v", err)
	}
}

func TestUpload(t *testing.T) {
	signer, err := principal.NewSigner(seed)
	if err != nil {
		t.Fatal(err)
	}
	verifier, _ := principal.NewVerifier(signer.PublicKey())
	status := http.StatusCreated
	srv := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		p, err := verifier.Verify(r.Header.Get(principal.Header))
		if err != nil || p.Kind != principal.KindService || p.ID != "finance" {
			w.WriteHeader(http.StatusUnauthorized)
			return
		}
		if err := r.ParseMultipartForm(1 << 20); err != nil || r.FormValue("owner") != "atl:finance:paris:invoice/x" ||
			len(r.MultipartForm.Value["parents"]) != 2 || r.FormValue("purpose") != "invoice" {
			w.WriteHeader(http.StatusBadRequest)
			return
		}
		f, h, _ := r.FormFile("file")
		b, _ := io.ReadAll(f)
		if h.Filename != "F-1.pdf" || string(b) != "%PDF" {
			w.WriteHeader(http.StatusBadRequest)
			return
		}
		w.WriteHeader(status)
		if status == http.StatusCreated {
			_, _ = io.WriteString(w, `{"id":"01J9ZQ3V5W6X7Y8Z9A0B1C2D3E"}`)
		} else {
			_, _ = io.WriteString(w, `{}`)
		}
	}))
	defer srv.Close()
	f := NewFiles(srv.URL, signer)
	id, err := f.Upload(context.Background(), "atl:finance:paris:invoice/x", []string{"a", "b"}, "F-1.pdf", "invoice", []byte("%PDF"))
	if err != nil || id != "01J9ZQ3V5W6X7Y8Z9A0B1C2D3E" {
		t.Fatalf("%s %v", id, err)
	}
	status = http.StatusOK
	if _, err := f.Upload(context.Background(), "atl:finance:paris:invoice/x", []string{"a", "b"}, "F-1.pdf", "invoice", []byte("%PDF")); err == nil {
		t.Fatal("missing id accepted")
	}
	status = http.StatusInternalServerError
	_, err = f.Upload(context.Background(), "atl:finance:paris:invoice/x", []string{"a", "b"}, "F-1.pdf", "invoice", []byte("%PDF"))
	if problem.From(err).Status != http.StatusServiceUnavailable || !strings.Contains(err.Error(), "files") {
		t.Fatalf("500: %v", err)
	}
}

// TestReadFiles: the metadata is read as the user, the content as the service.
func TestReadFiles(t *testing.T) {
	signer, err := principal.NewSigner(seed)
	if err != nil {
		t.Fatal(err)
	}
	verifier, _ := principal.NewVerifier(signer.PublicKey())
	srv := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		service := false
		if p, err := verifier.Verify(r.Header.Get(principal.Header)); err == nil {
			service = p.Kind == principal.KindService && p.ID == "finance"
		}
		switch {
		case r.URL.Path == "/v1/files/a" && r.Header.Get(principal.Header) == "user-token":
			_, _ = io.WriteString(w, `{"id":"a","name":"a.png","content_type":"image/webp","sha256":"x","owner":"o"}`)
		case r.URL.Path == "/internal/v1/files/a/content" && service:
			_, _ = io.WriteString(w, "data")
		default:
			w.WriteHeader(http.StatusForbidden)
		}
	}))
	defer srv.Close()
	f, ctx := NewFiles(srv.URL, signer), principal.WithToken(context.Background(), "user-token")
	if got, err := f.Stat(ctx, "a"); err != nil || got.Name != "a.png" || got.ContentType != "image/webp" || got.SHA256 != "x" {
		t.Errorf("stat %+v %v", got, err)
	}
	if _, err := f.Stat(context.Background(), "a"); !errors.Is(err, svcclient.ErrForbidden) {
		t.Errorf("stat without the user: %v", err)
	}
	if data, err := f.Content(ctx, "a"); err != nil || string(data) != "data" {
		t.Errorf("content %q %v", data, err)
	}
}

package documenso

import (
	"context"
	"encoding/json"
	"errors"
	"io"
	"net/http"
	"net/http/httptest"
	"strings"
	"testing"

	"github.com/Atelier-Epita/intranet/pkg/problem"
)

func newClient(t *testing.T, h http.HandlerFunc) *Client {
	t.Helper()
	srv := httptest.NewServer(h)
	t.Cleanup(srv.Close)
	return New(srv.URL+"/", "api_test")
}

func TestCreate(t *testing.T) {
	c := newClient(t, func(w http.ResponseWriter, r *http.Request) {
		if r.URL.Path != "/api/v2/envelope/create" || r.Header.Get("Authorization") != "Bearer api_test" {
			t.Errorf("request %s %s", r.URL.Path, r.Header.Get("Authorization"))
		}
		if err := r.ParseMultipartForm(1 << 20); err != nil {
			t.Fatal(err)
		}
		var p map[string]any
		if err := json.Unmarshal([]byte(r.FormValue("payload")), &p); err != nil {
			t.Fatal(err)
		}
		meta := p["meta"].(map[string]any)
		if p["externalId"] != "ext" || meta["distributionMethod"] != "NONE" || meta["language"] != "fr" {
			t.Errorf("payload %v", p)
		}
		if _, ok := meta["redirectUrl"]; ok {
			t.Error("empty redirect sent")
		}
		f, fh, err := r.FormFile("files")
		if err != nil {
			t.Fatal(err)
		}
		if ct := fh.Header.Get("Content-Type"); ct != "application/pdf" {
			t.Errorf("file content type %q", ct)
		}
		data, _ := io.ReadAll(f)
		if string(data) != "%PDF-1.7" {
			t.Errorf("file %q", data)
		}
		_, _ = w.Write([]byte(`{"id":"envelope_1"}`))
	})
	id, err := c.Create(context.Background(), NewEnvelope{Title: "t", ExternalID: "ext", Language: "fr", FileName: "a.pdf",
		PDF: []byte("%PDF-1.7"), Recipients: []NewRecipient{{Name: "A", Role: "SIGNER", Order: 1, Fields: []Field{{Type: "SIGNATURE", Page: 1}}}}})
	if err != nil || id != "envelope_1" {
		t.Fatalf("create: %q %v", id, err)
	}
}

func TestCreateWithoutID(t *testing.T) {
	c := newClient(t, func(w http.ResponseWriter, _ *http.Request) { _, _ = w.Write([]byte(`{}`)) })
	if _, err := c.Create(context.Background(), NewEnvelope{RedirectURL: "https://x", PDF: []byte("%PDF")}); problem.From(err).Status != http.StatusBadGateway {
		t.Fatalf("err %v", err)
	}
}

func TestDistributeGetCancelDelete(t *testing.T) {
	calls := map[string]string{}
	c := newClient(t, func(w http.ResponseWriter, r *http.Request) {
		body, _ := io.ReadAll(r.Body)
		calls[r.URL.Path] = string(body)
		switch r.URL.Path {
		case "/api/v2/envelope/distribute":
			_, _ = w.Write([]byte(`{"success":true,"id":"e","recipients":[{"id":3,"token":"tok","signingOrder":1,"signingUrl":"https://d/sign/tok"}]}`))
		case "/api/v2/envelope/e":
			_, _ = w.Write([]byte(`{"id":"e","externalId":"x","status":"COMPLETED","recipients":[{"id":3,"signingStatus":"SIGNED","signingOrder":1}],"envelopeItems":[{"id":"item"}]}`))
		case "/api/v2/envelope/delete":
			w.WriteHeader(http.StatusNotFound)
		default:
			_, _ = w.Write([]byte(`{"success":true}`))
		}
	})
	ctx := context.Background()
	rs, err := c.Distribute(ctx, "e")
	if err != nil || len(rs) != 1 || rs[0].Token != "tok" || *rs[0].SigningOrder != 1 {
		t.Fatalf("distribute: %+v %v", rs, err)
	}
	if !strings.Contains(calls["/api/v2/envelope/distribute"], `"NONE"`) {
		t.Error("distribution method not NONE")
	}
	e, err := c.Get(ctx, "e")
	if err != nil || e.Status != StatusCompleted || e.Items[0].ID != "item" || e.Recipients[0].SigningStatus != SigningSigned {
		t.Fatalf("get: %+v %v", e, err)
	}
	if err := c.Cancel(ctx, "e"); err != nil {
		t.Fatal(err)
	}
	if err := c.Delete(ctx, "e"); err != nil {
		t.Fatalf("delete of a missing envelope: %v", err)
	}
}

func TestDownload(t *testing.T) {
	c := newClient(t, func(w http.ResponseWriter, r *http.Request) {
		switch {
		case r.URL.Path == "/api/v2/envelope/item/i/download" && r.URL.Query().Get("version") == "signed":
			_, _ = w.Write([]byte("%PDF-signed"))
		case r.URL.Path == "/api/v2/envelope/e/certificate/download":
			_, _ = w.Write([]byte("<html>"))
		default:
			w.WriteHeader(http.StatusInternalServerError)
		}
	})
	ctx := context.Background()
	if b, err := c.DownloadSigned(ctx, "i"); err != nil || string(b) != "%PDF-signed" {
		t.Fatalf("signed: %q %v", b, err)
	}
	if _, err := c.DownloadCertificate(ctx, "e"); problem.From(err).Status != http.StatusBadGateway {
		t.Fatalf("non-PDF: %v", err)
	}
	if _, err := c.DownloadSigned(ctx, "x"); problem.From(err).Status != http.StatusServiceUnavailable {
		t.Fatalf("5xx: %v", err)
	}
}

func TestErrors(t *testing.T) {
	status := http.StatusNotFound
	c := newClient(t, func(w http.ResponseWriter, _ *http.Request) {
		w.WriteHeader(status)
		_, _ = w.Write([]byte("{"))
	})
	ctx := context.Background()
	if _, err := c.Get(ctx, "e"); !errors.Is(err, ErrNotFound) {
		t.Fatalf("404: %v", err)
	}
	status = http.StatusBadRequest
	if _, err := c.Get(ctx, "e"); problem.From(err).Status != http.StatusBadGateway {
		t.Fatalf("400: %v", err)
	}
	status = http.StatusOK
	if _, err := c.Get(ctx, "e"); problem.From(err).Status != http.StatusBadGateway {
		t.Fatalf("invalid JSON: %v", err)
	}
	c = New("http://127.0.0.1:1", "")
	if _, err := c.Get(ctx, "e"); problem.From(err).Status != http.StatusServiceUnavailable {
		t.Fatalf("down: %v", err)
	}
}

func TestMetaOf(t *testing.T) {
	if MetaOf("SIGNATURE", "", 8) != nil || MetaOf("DATE", "", 0) != nil {
		t.Error("options sent for a field without any")
	}
	if m := MetaOf("TEXT", "Ville", 8); *m != (Meta{Type: "text", Label: "Ville", Required: true, FontSize: 8}) {
		t.Errorf("text %+v", m)
	}
	if m := MetaOf("DATE", "", 8); *m != (Meta{Type: "date", FontSize: 8}) {
		t.Errorf("date %+v", m)
	}
}

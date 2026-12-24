package afnor_test

import (
	"encoding/json"
	"errors"
	"io"
	"net/http"
	"net/http/httptest"
	"strings"
	"testing"
	"time"

	"github.com/Atelier-Epita/intranet/services/finance/internal/afnor"
)

// platform answers like an approved platform, with short tokens when ttl is small.
type platform struct {
	tokens, status int
	ttl            int
	info           map[string]string
	file           string
	search         map[string]any
}

func (p *platform) ServeHTTP(w http.ResponseWriter, r *http.Request) {
	if r.URL.Path == "/token" {
		if _ = r.ParseForm(); r.Form.Get("client_id") != "id" || r.Form.Get("client_secret") != "secret" || r.Form.Get("grant_type") != "client_credentials" {
			w.WriteHeader(http.StatusUnauthorized)
			return
		}
		p.tokens++
		_ = json.NewEncoder(w).Encode(map[string]any{"access_token": "tok", "expires_in": p.ttl})
		return
	}
	if r.Header.Get("Authorization") != "Bearer tok" {
		w.WriteHeader(http.StatusTeapot)
		return
	}
	if p.status != 0 {
		w.WriteHeader(p.status)
		_, _ = io.WriteString(w, `{"errorCode":"BAD","errorMessage":"why"}`)
		return
	}
	switch r.Method + " " + r.URL.RequestURI() {
	case "POST /flow/v1/flows":
		_ = r.ParseMultipartForm(1 << 20)
		_ = json.Unmarshal([]byte(r.FormValue("flowInfo")), &p.info)
		f, h, err := r.FormFile("file")
		if err != nil {
			w.WriteHeader(http.StatusTeapot)
			return
		}
		b, _ := io.ReadAll(f)
		p.file = h.Filename + ":" + string(b)
		w.WriteHeader(http.StatusAccepted)
		_, _ = io.WriteString(w, `{"flowId":"f1"}`)
	case "POST /flow/v1/flows/search":
		_ = json.NewDecoder(r.Body).Decode(&p.search)
		_, _ = io.WriteString(w, `{"results":[{"flowId":"f1","trackingId":"t","updatedAt":"2026-10-07T10:00:00.5Z","acknowledgement":{"status":"Ok"}}],"nextCursor":"n"}`)
	case "GET /flow/v1/flows/f%2F1?docType=Original":
		_, _ = io.WriteString(w, "data")
	case "GET /dir/v1/directory-line/code:123456789_A":
		_, _ = io.WriteString(w, `{}`)
	default:
		w.WriteHeader(http.StatusNotFound)
	}
}

func start(t *testing.T, p *platform) *afnor.Client {
	t.Helper()
	srv := httptest.NewServer(p)
	t.Cleanup(srv.Close)
	return afnor.New(afnor.Config{FlowURL: srv.URL + "/flow/", DirectoryURL: srv.URL + "/dir", TokenURL: srv.URL + "/token", ClientID: "id", ClientSecret: "secret"})
}

func TestCalls(t *testing.T) {
	p := &platform{ttl: 1800}
	c, ctx := start(t, p), t.Context()
	id, err := c.Submit(ctx, afnor.File{Name: "F1.pdf", ContentType: "application/pdf", Syntax: afnor.SyntaxFacturX, Profile: afnor.ProfileCIUS,
		Rule: afnor.RuleB2B, TrackingID: "t", Data: []byte("pdf")})
	if err != nil || id != "f1" || p.file != "F1.pdf:pdf" || p.info["flowSyntax"] != "Factur-X" || p.info["trackingId"] != "t" ||
		p.info["processingRule"] != "B2B" || len(p.info["sha256"]) != 64 {
		t.Fatalf("submit %q %v %+v", id, err, p)
	}
	after := time.Date(2026, 1, 1, 0, 0, 0, 0, time.UTC)
	flows, next, err := c.Search(ctx, afnor.Where{UpdatedAfter: &after}, "c")
	if err != nil || next != "n" || len(flows) != 1 || flows[0].Acknowledgement.Status != afnor.AckOk || flows[0].UpdatedAt.Year() != 2026 ||
		p.search["cursor"] != "c" || p.search["where"].(map[string]any)["updatedAfter"] != "2026-01-01T00:00:00Z" {
		t.Fatalf("search %+v %q %v %v", flows, next, err, p.search)
	}
	if b, err := c.Download(ctx, "f/1", afnor.DocOriginal); err != nil || string(b) != "data" {
		t.Errorf("download %q %v", b, err)
	}
	if _, err := c.Download(ctx, "f2", afnor.DocOriginal); !errors.Is(err, afnor.ErrNotFound) {
		t.Errorf("missing file: %v", err)
	}
	for address, want := range map[string]bool{"123456789_A": true, "123456789": false} {
		if ok, err := c.Listed(ctx, address); err != nil || ok != want {
			t.Errorf("%s listed %v %v", address, ok, err)
		}
	}
	if p.tokens != 1 {
		t.Errorf("%d tokens", p.tokens)
	}
}

func TestErrors(t *testing.T) {
	p := &platform{ttl: 1800, status: http.StatusUnauthorized}
	c, ctx := start(t, p), t.Context()
	if _, err := c.Listed(ctx, "1"); err == nil {
		t.Error("unauthorized call accepted")
	}
	p.status = http.StatusUnprocessableEntity
	_, err := c.Submit(ctx, afnor.File{Name: "a"})
	if e, refused := afnor.Refused(err); !refused || e.Code != "BAD" || e.Message != "why" || !strings.Contains(err.Error(), "422 BAD why") {
		t.Errorf("refusal %v", err)
	}
	if p.tokens != 2 {
		t.Errorf("%d tokens: a refused one must be renewed", p.tokens)
	}
	p.status = http.StatusTooManyRequests
	if _, _, err = c.Search(ctx, afnor.Where{TrackingID: "t"}, ""); err == nil {
		t.Error("throttled call accepted")
	}
	for _, err := range []error{err, errors.New("network")} {
		if _, refused := afnor.Refused(err); refused {
			t.Errorf("%v must be tried again", err)
		}
	}
	bad := afnor.New(afnor.Config{TokenURL: "http://127.0.0.1:1/", ClientID: "x"})
	if _, err := bad.Download(ctx, "f", afnor.DocOriginal); err == nil || !strings.Contains(err.Error(), "token") {
		t.Errorf("unreachable: %v", err)
	}
	if !(afnor.Config{ClientID: "x"}).Enabled() || (afnor.Config{}).Enabled() {
		t.Error("enabled")
	}
}

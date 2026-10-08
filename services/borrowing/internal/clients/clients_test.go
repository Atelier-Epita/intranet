package clients_test

import (
	"context"
	"errors"
	"net/http"
	"net/http/httptest"
	"testing"
	"time"

	"github.com/Atelier-Epita/intranet/pkg/principal"
	"github.com/Atelier-Epita/intranet/pkg/problem"
	"github.com/Atelier-Epita/intranet/services/borrowing/internal/clients"
	"github.com/Atelier-Epita/intranet/services/borrowing/internal/testenv"
)

func setup(t *testing.T) (*testenv.Upstream, *clients.Inventory, *clients.Files, *clients.Vision) {
	up := testenv.NewUpstream(t)
	hc := clients.NewHTTP(5 * time.Second)
	return up, &clients.Inventory{BaseURL: up.Server.URL + "/", HTTP: hc}, &clients.Files{BaseURL: up.Server.URL, HTTP: hc},
		&clients.Vision{BaseURL: up.Server.URL, HTTP: hc, Signer: testenv.Signer(t)}
}

func status(err error) int { return problem.From(err).Status }

func TestInventory(t *testing.T) {
	up, inv, _, _ := setup(t)
	up.AddItem(clients.Item{ID: "01J0000000000000000000000A", Name: "Scie", SiteID: "paris", Status: "available", ShortCode: "A-XYZ"})
	ctx := testenv.As(testenv.Member)
	it, err := inv.Item(ctx, "01J0000000000000000000000A")
	if err != nil || it.Name != "Scie" {
		t.Fatalf("item %+v %v", it, err)
	}
	if up.Token("inventory") != "token-"+testenv.Member {
		t.Fatal("principal token not forwarded")
	}
	if it, err = inv.Resolve(ctx, "A-XYZ"); err != nil || it.ID != "01J0000000000000000000000A" {
		t.Fatalf("resolve %+v %v", it, err)
	}
	if _, err := inv.Item(ctx, "missing"); !errors.Is(err, clients.ErrNotFound) {
		t.Fatalf("missing: %v", err)
	}
	cases := map[int]int{http.StatusForbidden: 0, http.StatusUnauthorized: 0, http.StatusRequestEntityTooLarge: 413,
		http.StatusUnsupportedMediaType: 415, http.StatusBadRequest: 422, http.StatusTooManyRequests: 503,
		http.StatusInternalServerError: 503, http.StatusTeapot: 502}
	for in, want := range cases {
		up.Force("/v1/inventory", in)
		_, err := inv.Item(ctx, "x")
		if want == 0 && !errors.Is(err, clients.ErrForbidden) || want != 0 && status(err) != want {
			t.Fatalf("status %d: %v", in, err)
		}
	}
	up.Force("/v1/inventory", 0)
	bad := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, _ *http.Request) { _, _ = w.Write([]byte("{")) }))
	defer bad.Close()
	if _, err := (&clients.Inventory{BaseURL: bad.URL, HTTP: http.DefaultClient}).Item(ctx, "x"); status(err) != 502 {
		t.Fatalf("invalid body: %v", err)
	}
	if _, err := (&clients.Inventory{BaseURL: "http://127.0.0.1:1", HTTP: http.DefaultClient}).Item(ctx, "x"); status(err) != 503 {
		t.Fatalf("unreachable: %v", err)
	}
	if _, err := (&clients.Inventory{BaseURL: "://bad", HTTP: http.DefaultClient}).Item(ctx, "x"); err == nil {
		t.Fatal("invalid base URL accepted")
	}
}

func TestFiles(t *testing.T) {
	up, _, files, _ := setup(t)
	up.AddFile("F1", "atl:borrowing:paris:sheet/S", []byte("photo-bytes"))
	ctx := testenv.As(testenv.Member)
	f, err := files.Get(ctx, "F1")
	if err != nil || f.Owner != "atl:borrowing:paris:sheet/S" {
		t.Fatalf("get %+v %v", f, err)
	}
	data, err := files.Download(ctx, "F1", 100)
	if err != nil || string(data) != "photo-bytes" {
		t.Fatalf("download %q %v", data, err)
	}
	if _, err := files.Download(ctx, "F1", 3); status(err) != 413 {
		t.Fatalf("too large: %v", err)
	}
	if _, err := files.Download(ctx, "missing", 3); !errors.Is(err, clients.ErrNotFound) {
		t.Fatalf("missing: %v", err)
	}
	up.Force("/blob/", http.StatusInternalServerError)
	if _, err := files.Download(ctx, "F1", 100); status(err) != 503 {
		t.Fatalf("storage down: %v", err)
	}
	invalid := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, _ *http.Request) {
		_, _ = w.Write([]byte(`{"url":"http://127.0.0.1:1/x"}`))
	}))
	defer invalid.Close()
	if _, err := (&clients.Files{BaseURL: invalid.URL, HTTP: http.DefaultClient}).Download(ctx, "F1", 10); status(err) != 503 {
		t.Fatalf("unreachable storage: %v", err)
	}
	broken := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, _ *http.Request) {
		_, _ = w.Write([]byte(`{"url":"::"}`))
	}))
	defer broken.Close()
	if _, err := (&clients.Files{BaseURL: broken.URL, HTTP: http.DefaultClient}).Download(ctx, "F1", 10); status(err) != 502 {
		t.Fatalf("invalid URL: %v", err)
	}
}

func TestVision(t *testing.T) {
	up, _, _, vision := setup(t)
	birth := "1999-04-01"
	up.Identity = clients.Identity{DocumentType: "fr_id_card", FirstName: "Élodie", LastName: "Martin", BirthDate: &birth, Confidence: 0.9}
	up.Codes = []clients.Code{{ImageIndex: 1, Text: "https://x/q/A-1", Format: "qr"}}
	ctx := testenv.As(testenv.Member)
	id, err := vision.ExtractIdentity(ctx, clients.Image{Data: testenv.JPEG}, "auto")
	if err != nil || id.FirstName != "Élodie" || id.Warnings == nil {
		t.Fatalf("extract %+v %v", id, err)
	}
	v, _ := principal.NewVerifier(testenv.Signer(t).PublicKey())
	p, err := v.Verify(up.Token("vision"))
	if err != nil || p.Kind != principal.KindService || p.ID != "borrowing" || p.RequestID != "req-1" {
		t.Fatalf("service principal %+v %v", p, err)
	}
	codes, err := vision.DetectQR(ctx, []clients.Image{{Name: "a", Data: testenv.JPEG}, {Data: testenv.JPEG}})
	if err != nil || len(codes) != 1 || codes[0].ImageIndex != 1 {
		t.Fatalf("detect %+v %v", codes, err)
	}
	up.Force("/v1/detect", http.StatusForbidden)
	if _, err := vision.DetectQR(ctx, nil); status(err) != 502 {
		t.Fatalf("rejected: %v", err)
	}
	up.Force("/v1/detect", http.StatusServiceUnavailable)
	if _, err := vision.DetectQR(ctx, nil); status(err) != 503 {
		t.Fatalf("down: %v", err)
	}
	if _, err := (&clients.Vision{BaseURL: up.Server.URL}).DetectQR(context.Background(), nil); status(err) != 503 {
		t.Fatalf("unconfigured: %v", err)
	}
	if _, err := (&clients.Vision{BaseURL: "://bad", Signer: testenv.Signer(t)}).DetectQR(ctx, nil); status(err) != 500 {
		t.Fatalf("invalid URL: %v", err)
	}
}

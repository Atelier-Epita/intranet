package clients_test

import (
	"context"
	"errors"
	"net/http"
	"testing"

	"github.com/Atelier-Epita/intranet/pkg/principal"
	"github.com/Atelier-Epita/intranet/pkg/problem"
	"github.com/Atelier-Epita/intranet/pkg/svcclient"
	"github.com/Atelier-Epita/intranet/pkg/testkit"
	"github.com/Atelier-Epita/intranet/services/borrowing/internal/clients"
	"github.com/Atelier-Epita/intranet/services/borrowing/internal/testenv"
)

func status(err error) int { return problem.From(err).Status }

// asService fails unless the service was last called as the borrowing service principal.
func asService(t *testing.T, up *testenv.Upstream, service string) {
	t.Helper()
	v, err := principal.NewVerifier(testenv.Signer(t).PublicKey())
	if err != nil {
		t.Fatal(err)
	}
	tok, _ := up.Token(service)
	if p, err := v.Verify(tok); err != nil || p.Kind != principal.KindService || p.ID != "borrowing" || p.RequestID != "req-1" {
		t.Fatalf("%s called as %+v: %v", service, p, err)
	}
}

func TestInventory(t *testing.T) {
	up := testenv.NewUpstream(t)
	inv := clients.NewInventory(up.URL)
	up.AddItem(clients.Item{ID: "01J0000000000000000000000A", Name: "Scie", SiteID: "paris", Status: "available", ShortCode: "A-XYZ"})
	ctx := testkit.As(testenv.Member)
	it, err := inv.Item(ctx, "01J0000000000000000000000A")
	if err != nil || it.Name != "Scie" {
		t.Fatalf("item %+v %v", it, err)
	}
	if tok, _ := up.Token("inventory"); tok != "token-"+testenv.Member {
		t.Fatal("caller token not forwarded")
	}
	if it, err = inv.Resolve(ctx, "A-XYZ"); err != nil || it.ID != "01J0000000000000000000000A" {
		t.Fatalf("resolve %+v %v", it, err)
	}
}

func TestFiles(t *testing.T) {
	up := testenv.NewUpstream(t)
	up.AddFile("F1", "atl:borrowing:paris:sheet/S", []byte("photo-bytes"))
	ctx := testkit.As(testenv.Member)
	files := svcclient.NewFiles(up.URL, 11)
	if owner, err := files.Owner(ctx, "F1"); err != nil || owner != "atl:borrowing:paris:sheet/S" {
		t.Fatalf("owner %q %v", owner, err)
	}
	data, err := files.Download(ctx, "F1")
	if err != nil || string(data) != "photo-bytes" {
		t.Fatalf("download %q %v", data, err)
	}
	if tok, _ := up.Token("files"); tok != "token-"+testenv.Member {
		t.Fatal("caller token not forwarded to files")
	}
	if _, err := svcclient.NewFiles(up.URL, 10).Download(ctx, "F1"); status(err) != http.StatusRequestEntityTooLarge {
		t.Fatalf("too large: %v", err)
	}
	if _, err := files.Download(ctx, "missing"); !errors.Is(err, svcclient.ErrNotFound) {
		t.Fatalf("missing: %v", err)
	}
	up.Force("/internal/v1/files/", http.StatusInternalServerError)
	if _, err := files.Download(ctx, "F1"); status(err) != http.StatusServiceUnavailable {
		t.Fatalf("storage down: %v", err)
	}
}

func TestVision(t *testing.T) {
	up := testenv.NewUpstream(t)
	vision := clients.NewVision(up.URL+"/", testenv.Signer(t))
	up.Identity = clients.Identity{DocumentType: "fr_id_card", FirstName: "Élodie", LastName: "Martin", BirthDate: new("1999-04-01"), Confidence: 0.9}
	up.Codes = []clients.Code{{ImageIndex: 1, Text: "https://x/q/A-1", Format: "qr"}}
	ctx := testkit.As(testenv.Member)
	img := clients.Image{Name: "a", Data: testenv.JPEG}
	id, err := vision.ExtractIdentity(ctx, img, "auto")
	if err != nil || id.FirstName != "Élodie" || id.Warnings == nil {
		t.Fatalf("extract %+v %v", id, err)
	}
	asService(t, up, "vision")
	codes, err := vision.DetectQR(ctx, []clients.Image{img, img})
	if err != nil || len(codes) != 1 || codes[0].ImageIndex != 1 {
		t.Fatalf("detect %+v %v", codes, err)
	}
	for answer, want := range map[int]int{
		http.StatusUnauthorized: 502, http.StatusForbidden: 502, http.StatusNotFound: 502, http.StatusTeapot: 502,
		http.StatusRequestEntityTooLarge: 413, http.StatusUnsupportedMediaType: 415,
		http.StatusBadRequest: 422, http.StatusUnprocessableEntity: 422,
		http.StatusTooManyRequests: 503, http.StatusInternalServerError: 503,
	} {
		up.Force("/v1/detect", answer)
		if _, err := vision.DetectQR(ctx, []clients.Image{img}); status(err) != want {
			t.Errorf("vision answers %d: %v, want %d", answer, err, want)
		}
	}
	if _, err := clients.NewVision(up.URL, nil).DetectQR(context.Background(), nil); status(err) != 503 {
		t.Fatalf("unconfigured: %v", err)
	}
}

func TestMembersAndSignedFiles(t *testing.T) {
	up := testenv.NewUpstream(t)
	ctx := testkit.As(testenv.Member)
	members := clients.NewMembers(up.URL)
	if name, err := members.Name(ctx, testenv.Member); err != nil || name != "Ada Lovelace" {
		t.Fatalf("name %q %v", name, err)
	}
	if _, err := members.Name(ctx, "00000000-0000-4000-8000-000000000009"); !errors.Is(err, svcclient.ErrNotFound) {
		t.Fatalf("unknown member: %v", err)
	}
	up.AddFile("F1", "atl:borrowing:paris:sheet/S", nil)
	req := principal.FromContext(ctx)
	req.RequestID = "req-1"
	if err := clients.NewSignedFiles(up.URL, testenv.Signer(t)).Delete(principal.WithContext(ctx, req), "F1"); err != nil || len(up.Files) != 0 {
		t.Fatalf("delete: %v", err)
	}
	asService(t, up, "files")
	if err := clients.NewSignedFiles(up.URL, nil).Delete(ctx, "F1"); status(err) != http.StatusServiceUnavailable {
		t.Fatalf("without signer: %v", err)
	}
}

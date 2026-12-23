package media_test

import (
	"bytes"
	"context"
	"encoding/base64"
	"image/color"
	"image/jpeg"
	"strconv"
	"testing"

	"github.com/Atelier-Epita/intranet/pkg/ids"
	"github.com/Atelier-Epita/intranet/pkg/problem"
	"github.com/Atelier-Epita/intranet/pkg/testkit"
	"github.com/Atelier-Epita/intranet/services/finance/internal/doc"
	"github.com/Atelier-Epita/intranet/services/finance/internal/layout"
	"github.com/Atelier-Epita/intranet/services/finance/internal/media"
	"github.com/Atelier-Epita/intranet/services/finance/internal/money"
	"github.com/Atelier-Epita/intranet/services/finance/internal/testenv"
)

// webp is a 40×20 red rectangle on a transparent background, lossy with alpha as files stores it.
const webp = "UklGRrAAAABXRUJQVlA4WAoAAAAQAAAAJwAAEwAAQUxQSBoAAAABDzD/ERFCUdtGTJmX+PreIBDR/wnAosofo1ZQOCBwAAAAMAMAnQEqKAAUAD5VIo1FI6Ihmq" +
	"YAOAVEtQBj8h6oboUsoAD++e5//2g2f7xxQhvrzk7fzWIjae//nMe1/q3+v+//5/6QH9f8wDcsf/76v/3yZfVz+4tGM48+s0UeN+HyEws5HxuJpf/sXdGKXAAAAA=="

func service(f *testenv.Files) *media.Service { return &media.Service{Files: f, Log: testkit.Logger()} }

func lines(files ...money.File) []money.Line {
	var out []money.Line
	for _, f := range files {
		out = append(out, money.Line{Description: "A", Personalization: []money.Personalization{{Key: "design", Label: "Visuel", Type: money.TypeImage, Files: []money.File{f}}}})
	}
	return out
}

func first(l []money.Line, i int) money.File { return l[i].Personalization[0].Files[0] }

func TestResolve(t *testing.T) {
	f := &testenv.Files{Private: map[string]bool{}}
	mine, secret := f.Add("a.png", "image/png", []byte("a")), f.Add("b.png", "image/png", []byte("b"))
	f.Private[secret.ID] = true
	s, ctx := service(f), context.Background()

	forged := lines(money.File{ID: mine.ID, Name: "x", ContentType: "text/html", SHA256: "y"})
	if err := s.Resolve(ctx, forged, nil); err != nil || first(forged, 0) != mine {
		t.Errorf("metadata from the client: %v %+v", err, first(forged, 0))
	}
	for _, id := range []string{secret.ID, ids.New()} {
		err := s.Resolve(ctx, lines(mine, money.File{ID: id}), nil)
		if p := problem.From(err); p.Status != 422 || p.Fields["lines[1].personalization.design"] != "not_readable" || len(p.Fields) != 1 {
			t.Errorf("unreadable file: %v", err)
		}
	}
	kept := lines(money.File{ID: secret.ID, Name: "x"})
	if err := s.Resolve(ctx, kept, lines(secret)); err != nil || first(kept, 0) != secret {
		t.Errorf("file already there: %v %+v", err, kept)
	}
	f.Fail = true
	if err := s.Resolve(ctx, lines(mine), nil); problem.From(err).Status != 503 {
		t.Errorf("outage: %v", err)
	}
	if err := s.Resolve(ctx, lines(mine), lines(mine)); err != nil {
		t.Errorf("no call needed: %v", err)
	}
}

func TestLoad(t *testing.T) {
	f := &testenv.Files{}
	raw, err := base64.StdEncoding.DecodeString(webp)
	if err != nil {
		t.Fatal(err)
	}
	photo, large := f.Add("photo.webp", "image/webp", raw), f.AddPicture("large.png", 1200, 600, color.NRGBA{G: 200, A: 255})
	bomb := testenv.PNG(8, 8, color.White)
	copy(bomb[16:], []byte{0, 0, 0xff, 0xff, 0, 0, 0xff, 0xff}) // announces 65535×65535 pixels
	d := doc.Document{Lines: lines(photo, photo, large, f.Add("logo.svg", "image/svg+xml", []byte("<svg/>")), f.Add("bomb.png", "image/png", bomb),
		f.Add("broken.webp", "image/webp", raw[:40]), money.File{ID: ids.New(), Name: "lost.png", ContentType: "image/png"}, f.Add("a.stl", "model/stl", nil))}
	s := service(f)
	if err := s.Load(context.Background(), &d); err != nil {
		t.Fatal(err)
	}
	if len(d.Pictures) != 2 || len(d.Layout().Figures) != 6 {
		t.Fatalf("%d pictures, %d figures", len(d.Pictures), len(d.Layout().Figures))
	}
	if p := d.Pictures[large.SHA256]; p.Width != 480 || p.Height != 240 {
		t.Errorf("not reduced: %d×%d", p.Width, p.Height)
	}
	img, err := jpeg.Decode(bytes.NewReader(d.Pictures[photo.SHA256].JPEG))
	if err != nil {
		t.Fatal(err)
	}
	if r, g, _, _ := img.At(20, 10).RGBA(); r < 0xc000 || g > 0x4000 {
		t.Error("the rectangle is not red")
	}
	if r, g, b, _ := img.At(1, 1).RGBA(); min(r, g, b) < 0xf000 {
		t.Error("the transparent background is not white")
	}

	f.Fail = true
	reads := f.Reads
	cached := doc.Document{Lines: lines(photo)}
	if err := s.Load(context.Background(), &cached); err != nil || len(cached.Pictures) != 1 || f.Reads != reads {
		t.Errorf("cache: %v", err)
	}
	partial := doc.Document{Lines: lines(photo, f.AddPicture("new.png", 10, 10, color.Black))}
	if err := s.Load(context.Background(), &partial); problem.From(err).Status != 503 || len(partial.Pictures) != 1 {
		t.Errorf("outage: %v, %d pictures", err, len(partial.Pictures))
	}
	off := doc.Document{Lines: partial.Lines, Print: layout.Print{Options: layout.OptionsTree}}
	if err := s.Load(context.Background(), &off); err != nil || off.Pictures != nil {
		t.Errorf("pictures turned off: %v", err)
	}
	f.Fail = false
	ctx, cancel := context.WithCancel(context.Background())
	cancel()
	if err := s.Load(ctx, &partial); err == nil {
		t.Error("cancelled")
	}
}

func TestLoadLimits(t *testing.T) {
	f := &testenv.Files{}
	s := service(f)
	for round := range 13 { // more than the cache holds
		var files []money.File
		for i := range media.MaxPictures + 6 {
			files = append(files, f.AddPicture("p.png", 9+round, 9+i, color.NRGBA{R: uint8(i), A: 255}))
		}
		d := doc.Document{Lines: lines(files...)}
		if err := s.Load(context.Background(), &d); err != nil || len(d.Pictures) != media.MaxPictures {
			t.Fatalf("round %s: %v, %d pictures", strconv.Itoa(round), err, len(d.Pictures))
		}
	}
}

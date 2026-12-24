package media

import (
	"bytes"
	"encoding/binary"
	"errors"
	"image"
	"io"
	"os"
	"os/exec"
	"path/filepath"
	"strings"
	"testing"

	"github.com/gen2brain/webp"

	"github.com/Atelier-Epita/intranet/services/files/internal/testimg"
)

var limits = Limits{MaxDimension: 64, ThumbDimension: 16, MaxPixels: 1 << 20}

func TestDetect(t *testing.T) {
	var webpBuf bytes.Buffer
	if err := webp.Encode(&webpBuf, testimg.Halves(4, 4)); err != nil {
		t.Fatal(err)
	}
	heif := append([]byte{0, 0, 0, 24}, []byte("ftypheic\x00\x00\x00\x00mif1heic")...)
	cases := []struct {
		name string
		data []byte
		want Format
		err  error
	}{
		{"a.png", testimg.JPEG(4, 4, 1), JPEG, nil},
		{"a.jpg", testimg.PNG(4, 4), PNG, nil},
		{"a", testimg.GIF(4, 4), GIF, nil},
		{"a", webpBuf.Bytes(), WebP, nil},
		{"a", heif, HEIC, nil},
		{"a.txt", []byte("%PDF-1.7\n"), PDF, nil},
		{"a", []byte(`<svg xmlns="http://www.w3.org/2000/svg"/>`), SVG, nil},
		{"a.svg", []byte(`<html><svg/></html>`), Format{}, ErrUnsupported},
		{"a.csv", []byte("\xEF\xBB\xBFa;b\n1;2\n"), CSV, nil},
		{"a.TXT", []byte("bonjour"), Text, nil},
		{"a.xml", []byte("\xEF\xBB\xBF<?xml version=\"1.0\"?><a/>"), XML, nil},
		{"a.xml", []byte("<html><script>alert(1)</script>"), Format{}, ErrUnsupported},
		{"a.txt", []byte("<html><script>alert(1)</script>"), Format{}, ErrUnsupported},
		{"a.csv", []byte("a\x00b"), Format{}, ErrUnsupported},
		{"a.txt", []byte{0xff, 0xfe, 'a'}, Format{}, ErrUnsupported},
		{"a.pes", []byte("#PES0001\x00\x01"), PES, nil},
		{"a.pes", []byte("nope"), Format{}, ErrUnsupported},
		{"a.dst", []byte("LA:design\x00\x01\x02"), DST, nil},
		{"a.jef", []byte{0x74, 0, 0, 0, 0x14, 0, 0, 0, 1, 2}, JEF, nil},
		{"a.exp", []byte{0x80, 0x01, 0x00, 0x00, 0x02}, EXP, nil},
		{"a.exp", []byte("<html>"), Format{}, ErrUnsupported},
		{"a.exe", []byte("MZ\x90\x00"), Format{}, ErrUnsupported},
		{"a.stl", binarySTL(2), STL, nil},
		{"a.stl", binarySTL(2)[:120], Format{}, ErrUnsupported},
		{"a.STL", []byte("solid cube\nfacet normal 0 0 1\nendsolid cube\n"), STL, nil},
		{"a.stl", []byte("hello"), Format{}, ErrUnsupported},
		{"a.obj", []byte("v 0 0 0\nv 1 0 0\nf 1 2 3\n"), OBJ, nil},
		{"a.obj", []byte{0, 1, 2}, Format{}, ErrUnsupported},
		{"a.3mf", []byte("PK\x03\x04\x14\x00"), ThreeMF, nil},
		{"a.3mf", []byte("nope"), Format{}, ErrUnsupported},
		{"a.stp", []byte("ISO-10303-21;\nHEADER;\n"), STEP, nil},
		{"a.step", []byte("solid"), Format{}, ErrUnsupported},
		{"a.svg", []byte(""), Format{}, ErrUnsupported},
	}
	for _, c := range cases {
		got, err := Detect(c.data, c.name)
		if got != c.want || !errors.Is(err, c.err) {
			t.Errorf("%s %q: got %v %v, want %v %v", c.name, c.data[:min(8, len(c.data))], got.Name, err, c.want.Name, c.err)
		}
	}
}

func decodeWebP(t *testing.T, data []byte) image.Image {
	t.Helper()
	img, err := webp.Decode(bytes.NewReader(data))
	if err != nil {
		t.Fatal(err)
	}
	return img
}

func TestProcessJPEGStripsExifAndOrients(t *testing.T) {
	src := testimg.JPEG(200, 100, 6)
	if !bytes.Contains(src, []byte(testimg.Marker)) {
		t.Fatal("fixture has no EXIF")
	}
	vs, err := Process(src, JPEG, limits)
	if err != nil {
		t.Fatal(err)
	}
	if len(vs) != 2 || vs[0].Name != Original || vs[1].Name != Thumb {
		t.Fatalf("variants: %+v", vs)
	}
	for _, v := range vs {
		if v.ContentType != "image/webp" || bytes.Contains(v.Data, []byte(testimg.Marker)) || bytes.Contains(v.Data, []byte("Exif")) {
			t.Fatalf("%s: metadata kept or wrong type", v.Name)
		}
	}
	// 200x100 rotated 90° clockwise and fitted in 64: 32x64; the red left half ends on top.
	if vs[0].Width != 32 || vs[0].Height != 64 || vs[1].Width != 8 || vs[1].Height != 16 {
		t.Fatalf("dimensions: %dx%d %dx%d", vs[0].Width, vs[0].Height, vs[1].Width, vs[1].Height)
	}
	img := decodeWebP(t, vs[0].Data)
	if r, _, b, _ := img.At(16, 4).RGBA(); r < b {
		t.Fatal("orientation not applied")
	}
}

func TestProcessOtherRasters(t *testing.T) {
	var webpBuf bytes.Buffer
	_ = webp.Encode(&webpBuf, testimg.Halves(20, 10))
	for f, data := range map[Format][]byte{PNG: testimg.PNG(10, 10), GIF: testimg.GIF(10, 10), WebP: webpBuf.Bytes()} {
		vs, err := Process(data, f, limits)
		if err != nil || len(vs) != 2 || vs[0].Width != 10 && vs[0].Width != 20 {
			t.Fatalf("%s: %v %+v", f.Name, err, vs)
		}
	}
}

func TestProcessRejects(t *testing.T) {
	if _, err := Process(testimg.PNG(2000, 1000), PNG, limits); !errors.Is(err, ErrTooLarge) {
		t.Fatalf("pixels: %v", err)
	}
	if _, err := Process([]byte("\x89PNG\r\n\x1a\nbroken"), PNG, limits); !errors.Is(err, ErrInvalid) {
		t.Fatalf("broken: %v", err)
	}
	heif := append([]byte{0, 0, 0, 24}, []byte("ftypheic\x00\x00\x00\x00mif1heicgarbage")...)
	if _, err := Process(heif, HEIC, limits); !errors.Is(err, ErrInvalid) {
		t.Fatalf("heic: %v", err)
	}
	if _, err := Process([]byte("x"), Format{Name: "bmp", Raster: true}, limits); !errors.Is(err, ErrUnsupported) {
		t.Fatalf("unknown raster: %v", err)
	}
	if _, err := Process([]byte("<svg"), SVG, limits); !errors.Is(err, ErrInvalid) {
		t.Fatalf("svg: %v", err)
	}
	if _, err := decodeSafely(decoder{decode: panicky}, nil); !errors.Is(err, ErrInvalid) {
		t.Fatalf("panic: %v", err)
	}
}

func panicky(io.Reader) (image.Image, error) { panic("boom") }

func TestProcessPassThrough(t *testing.T) {
	vs, err := Process([]byte("%PDF-1.7"), PDF, limits)
	if err != nil || len(vs) != 1 || vs[0].ContentType != "application/pdf" || string(vs[0].Data) != "%PDF-1.7" {
		t.Fatalf("pdf: %v %+v", err, vs)
	}
	vs, err = Process([]byte(testimg.HostileSVG), SVG, limits)
	if err != nil || len(vs) != 1 || vs[0].ContentType != "image/svg+xml" {
		t.Fatalf("svg: %v", err)
	}
}

func TestOrientations(t *testing.T) {
	src := testimg.Halves(4, 2)
	for o := 1; o <= 8; o++ {
		got := orient(src, o)
		w, h := got.Bounds().Dx(), got.Bounds().Dy()
		if (o >= 5 && (w != 2 || h != 4)) || (o < 5 && (w != 4 || h != 2)) {
			t.Fatalf("orientation %d: %dx%d", o, w, h)
		}
	}
	if orient(src, 9) != src {
		t.Fatal("invalid orientation must be ignored")
	}
}

func TestJPEGOrientationParsing(t *testing.T) {
	for o := uint16(1); o <= 8; o++ {
		if got := jpegOrientation(testimg.JPEG(4, 4, o)); got != int(o) {
			t.Fatalf("orientation %d: got %d", o, got)
		}
	}
	for _, data := range [][]byte{
		{0xFF, 0xD8}, {0xFF, 0xD8, 0x00, 0x00, 0x00, 0x00}, {0xFF, 0xD8, 0xFF, 0xE1, 0x00, 0x01},
		{0xFF, 0xD8, 0xFF, 0xDA, 0x00, 0x02}, testimg.JPEG(4, 4, 0),
	} {
		if jpegOrientation(data) != 1 {
			t.Fatalf("malformed %x", data[:min(6, len(data))])
		}
	}
	for _, tiff := range [][]byte{
		{}, []byte("XX\x2a\x00\x08\x00\x00\x00"), []byte("MM\x00\x2a\x00\x00\x00\x02"),
		[]byte("MM\x00\x2a\x00\x00\x00\x08\x00\x05"), []byte("MM\x00\x2a\x00\x00\x00\x08\x00\x00"),
	} {
		if tiffOrientation(tiff) != 1 {
			t.Fatalf("tiff %q", tiff)
		}
	}
}

func TestSafeNameAndDisposition(t *testing.T) {
	cases := map[string]string{
		"../../etc/passwd.jpg":      "passwd.webp",
		`C:\Users\x\photo .JPG`:     "photo.webp",
		"a\x00b\u202e<script>.png":  "ab_script_.webp",
		"":                          "file.webp",
		"...":                       "file.webp",
		strings.Repeat("é", 300):    strings.Repeat("é", 120) + ".webp",
		"rapport final; v2.tar.png": "rapport final_ v2.tar.webp",
	}
	for in, want := range cases {
		if got := SafeName(in, ".webp"); got != want {
			t.Errorf("SafeName(%q) = %q, want %q", in, got, want)
		}
	}
	if d := Disposition("photo.webp", "image/webp"); d != `inline; filename=photo.webp` {
		t.Fatalf("inline: %s", d)
	}
	if d := Disposition("été.pdf", "application/pdf"); !strings.HasPrefix(d, "attachment; filename*=utf-8''") {
		t.Fatalf("attachment: %s", d)
	}
	if d := Disposition("a\"b", "text/plain"); !strings.HasPrefix(d, "attachment") {
		t.Fatalf("quoted: %s", d)
	}
}

// TestProcessHEIC encodes a HEIC with heif-enc when installed (no binary fixture in the repository).
func TestProcessHEIC(t *testing.T) {
	enc, err := exec.LookPath("heif-enc")
	if err != nil {
		t.Skip("heif-enc not installed")
	}
	dir := t.TempDir()
	in, out := filepath.Join(dir, "in.png"), filepath.Join(dir, "out.heic")
	if err := os.WriteFile(in, testimg.PNG(64, 32), 0o600); err != nil {
		t.Fatal(err)
	}
	if b, err := exec.CommandContext(t.Context(), enc, "-o", out, in).CombinedOutput(); err != nil {
		t.Skipf("heif-enc failed: %v %s", err, b)
	}
	data, err := os.ReadFile(out)
	if err != nil {
		t.Fatal(err)
	}
	f, err := Detect(data, "IMG_0001.HEIC")
	if err != nil || f != HEIC {
		t.Fatalf("detect: %v %v", f.Name, err)
	}
	vs, err := Process(data, f, limits)
	if err != nil || len(vs) != 2 || vs[0].Width != 64 || vs[0].Height != 32 {
		t.Fatalf("process: %v %+v", err, vs)
	}
}

// binarySTL returns a binary STL with n zeroed triangles.
func binarySTL(n int) []byte {
	data := make([]byte, 84+50*n)
	binary.LittleEndian.PutUint32(data[80:84], uint32(n))
	return data
}

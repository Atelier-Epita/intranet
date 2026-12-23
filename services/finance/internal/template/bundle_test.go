package template

import (
	"archive/zip"
	"bytes"
	"io/fs"
	"strconv"
	"strings"
	"testing"

	"github.com/Atelier-Epita/intranet/pkg/problem"
)

func zipped(t *testing.T, files map[string]string) []byte {
	t.Helper()
	b := Bundle{}
	for name, data := range files {
		b[name] = []byte(data)
	}
	out, err := b.Zip()
	if err != nil {
		t.Fatal(err)
	}
	return out
}

func TestReadZip(t *testing.T) {
	for name, files := range map[string]map[string]string{
		"flat":   {"main.typ": "x", "img/logo.png": "y"},
		"folder": {"modele/main.typ": "x", "modele/img/logo.png": "y", "__MACOSX/modele/main.typ": "z", "modele/.DS_Store": "z"},
		"extras": {"main.typ": "x", "img/logo.png": "y", "data.json": "{}", "atelier.typ": "evil", "entry.typ": "evil"},
	} {
		b, err := ReadZip(zipped(t, files))
		if err != nil || len(b) != 2 || string(b["main.typ"]) != "x" || string(b["img/logo.png"]) != "y" {
			t.Errorf("%s: %v %v", name, b, err)
		}
	}
}

func TestReadZipRefused(t *testing.T) {
	many := map[string]string{"main.typ": "x"}
	for i := range maxFiles {
		many[strconv.Itoa(i)] = ""
	}
	var link bytes.Buffer
	w := zip.NewWriter(&link)
	h := &zip.FileHeader{Name: "main.typ"}
	h.SetMode(fs.ModeSymlink | 0o777)
	f, err := w.CreateHeader(h)
	if err != nil {
		t.Fatal(err)
	}
	_, _ = f.Write([]byte("/etc/passwd"))
	_ = w.Close()
	for name, data := range map[string][]byte{
		"not a zip":  []byte("hello"),
		"too large":  make([]byte, MaxZipBytes+1),
		"no main":    zipped(t, map[string]string{"a/x": "", "b/main.typ": ""}),
		"traversal":  zipped(t, map[string]string{"main.typ": "", "../x": ""}),
		"absolute":   zipped(t, map[string]string{"main.typ": "", "/etc/x": ""}),
		"backslash":  zipped(t, map[string]string{"main.typ": "", `..\x`: ""}),
		"many files": zipped(t, many),
		"zip bomb":   zipped(t, map[string]string{"main.typ": strings.Repeat("0", maxBytes+1)}),
		"symlink":    link.Bytes(),
	} {
		if _, err := ReadZip(data); problem.From(err).Code != "template_invalid" {
			t.Errorf("%s: %v", name, err)
		}
	}
}

package template

import (
	"archive/zip"
	"bytes"
	"embed"
	"io"
	"io/fs"
	"maps"
	"path"
	"slices"
	"strings"
	"time"

	"github.com/Atelier-Epita/intranet/pkg/problem"
)

// MaxZipBytes bounds an uploaded template.
const MaxZipBytes = 5 << 20

const (
	maxBytes = 20 << 20 // unpacked
	maxFiles = 100
	mainFile = "main.typ"
	dataFile = "data.json"
)

var (
	//go:embed builtin
	builtinFS embed.FS
	// libFS holds the files the intranet adds to every template.
	//go:embed lib
	libFS embed.FS

	lib = mustRead(libFS, "lib")
)

// Bundle holds the files of a template by slash-separated path.
type Bundle map[string][]byte

// Builtin returns the template a new installation starts with.
func Builtin() Bundle { return mustRead(builtinFS, "builtin") }

func mustRead(f embed.FS, root string) Bundle {
	b := Bundle{}
	err := fs.WalkDir(f, root, func(p string, d fs.DirEntry, err error) error {
		if err != nil || d.IsDir() {
			return err
		}
		data, err := f.ReadFile(p)
		b[strings.TrimPrefix(p, root+"/")] = data
		return err
	})
	if err != nil {
		panic(err) // embedded files
	}
	return b
}

func invalid(detail string) error {
	p := problem.Validation(nil).WithCode("template_invalid")
	p.Detail = detail
	return p
}

// ReadZip checks and unpacks an uploaded template. The files the intranet provides are left out, so
// that a downloaded template can be uploaded again, as is the folder some tools zip around the files.
func ReadZip(data []byte) (Bundle, error) {
	if len(data) > MaxZipBytes {
		return nil, invalid("the archive is larger than 5 MB")
	}
	r, err := zip.NewReader(bytes.NewReader(data), int64(len(data)))
	if err != nil {
		return nil, invalid("the file is not a zip archive")
	}
	b, left := Bundle{}, int64(maxBytes)
	for _, f := range r.File {
		if f.FileInfo().IsDir() || strings.HasPrefix(f.Name, "__MACOSX/") || path.Base(f.Name) == ".DS_Store" {
			continue
		}
		switch {
		case !fs.ValidPath(f.Name) || strings.Contains(f.Name, `\`) || !f.Mode().IsRegular():
			return nil, invalid("invalid file: " + f.Name)
		case len(b) == maxFiles:
			return nil, invalid("the archive has more than 100 files")
		}
		content, err := unpack(f, left)
		if err != nil {
			return nil, err
		}
		left -= int64(len(content))
		b[f.Name] = content
	}
	b = b.unwrap()
	for name := range lib {
		delete(b, name)
	}
	delete(b, dataFile)
	maps.DeleteFunc(b, func(name string, _ []byte) bool { return strings.HasPrefix(name, pictureDir) })
	if _, ok := b[mainFile]; !ok {
		return nil, invalid("the archive has no main.typ")
	}
	return b, nil
}

func unpack(f *zip.File, limit int64) ([]byte, error) {
	rc, err := f.Open()
	if err != nil {
		return nil, invalid("unreadable file: " + f.Name)
	}
	defer func() { _ = rc.Close() }()
	content, err := io.ReadAll(io.LimitReader(rc, limit+1))
	switch {
	case err != nil:
		return nil, invalid("unreadable file: " + f.Name)
	case int64(len(content)) > limit:
		return nil, invalid("the archive is larger than 20 MB once unpacked")
	}
	return content, nil
}

// unwrap removes the single folder that holds every file, if any.
func (b Bundle) unwrap() Bundle {
	if _, ok := b[mainFile]; ok {
		return b
	}
	var top string
	out := Bundle{}
	for name, data := range b {
		dir, rest, ok := strings.Cut(name, "/")
		if !ok || (top != "" && dir != top) {
			return b
		}
		top, out[rest] = dir, data
	}
	return out
}

// Zip packs b with stable bytes.
func (b Bundle) Zip() ([]byte, error) {
	var buf bytes.Buffer
	w := zip.NewWriter(&buf)
	for _, name := range slices.Sorted(maps.Keys(b)) {
		f, err := w.CreateHeader(&zip.FileHeader{Name: name, Method: zip.Deflate, Modified: time.Date(2000, 1, 1, 0, 0, 0, 0, time.UTC)})
		if err != nil {
			return nil, err
		}
		if _, err := f.Write(b[name]); err != nil {
			return nil, err
		}
	}
	err := w.Close()
	return buf.Bytes(), err
}

// with returns b and the files of other, which win.
func (b Bundle) with(other Bundle) Bundle {
	out := maps.Clone(b)
	maps.Copy(out, other)
	return out
}

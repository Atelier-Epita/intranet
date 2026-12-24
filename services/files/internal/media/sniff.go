// Package media detects, validates and converts uploaded content.
//
// The client-provided content type is never trusted: formats are detected from
// the bytes, and the file extension is only used for formats without a magic number.
package media

import (
	"bytes"
	"encoding/binary"
	"errors"
	"net/http"
	"path"
	"slices"
	"strings"
	"unicode/utf8"
)

// Errors returned by Detect and Process.
var (
	// ErrUnsupported means the content is not an allowed format.
	ErrUnsupported = errors.New("media: unsupported format")
	// ErrInvalid means the content claims an allowed format but cannot be processed.
	ErrInvalid = errors.New("media: invalid content")
	// ErrTooLarge means the image exceeds the pixel limit.
	ErrTooLarge = errors.New("media: image too large")
)

// Format is a detected file format.
type Format struct {
	// Name is a short identifier (jpeg, png, svg, pdf...).
	Name string
	// ContentType is the media type of the uploaded bytes.
	ContentType string
	// Ext is the canonical file extension, with the dot.
	Ext string
	// Raster formats are converted to webp.
	Raster bool
}

// Known formats.
var (
	JPEG = Format{Name: "jpeg", ContentType: "image/jpeg", Ext: ".jpg", Raster: true}
	PNG  = Format{Name: "png", ContentType: "image/png", Ext: ".png", Raster: true}
	GIF  = Format{Name: "gif", ContentType: "image/gif", Ext: ".gif", Raster: true}
	WebP = Format{Name: "webp", ContentType: "image/webp", Ext: ".webp", Raster: true}
	HEIC = Format{Name: "heic", ContentType: "image/heic", Ext: ".heic", Raster: true}
	SVG  = Format{Name: "svg", ContentType: "image/svg+xml", Ext: ".svg"}
	PDF  = Format{Name: "pdf", ContentType: "application/pdf", Ext: ".pdf"}
	CSV  = Format{Name: "csv", ContentType: "text/csv; charset=utf-8", Ext: ".csv"}
	Text = Format{Name: "txt", ContentType: "text/plain; charset=utf-8", Ext: ".txt"}
	// XML is served as text: a browser must not interpret it.
	XML     = Format{Name: "xml", ContentType: "text/plain; charset=utf-8", Ext: ".xml"}
	DST     = Format{Name: "dst", ContentType: "application/octet-stream", Ext: ".dst"}
	EXP     = Format{Name: "exp", ContentType: "application/octet-stream", Ext: ".exp"}
	PES     = Format{Name: "pes", ContentType: "application/octet-stream", Ext: ".pes"}
	JEF     = Format{Name: "jef", ContentType: "application/octet-stream", Ext: ".jef"}
	STL     = Format{Name: "stl", ContentType: "model/stl", Ext: ".stl"}
	OBJ     = Format{Name: "obj", ContentType: "model/obj", Ext: ".obj"}
	ThreeMF = Format{Name: "3mf", ContentType: "model/3mf", Ext: ".3mf"}
	STEP    = Format{Name: "step", ContentType: "model/step", Ext: ".step"}
)

// heifBrands are the ftyp brands of HEIC/HEIF images.
var heifBrands = []string{"heic", "heix", "hevc", "hevx", "heim", "heis", "mif1", "msf1"}

// Detect returns the format of data; filename is only used for formats without magic number.
func Detect(data []byte, filename string) (Format, error) {
	switch {
	case bytes.HasPrefix(data, []byte{0xFF, 0xD8, 0xFF}):
		return JPEG, nil
	case bytes.HasPrefix(data, []byte("\x89PNG\r\n\x1a\n")):
		return PNG, nil
	case bytes.HasPrefix(data, []byte("GIF87a")), bytes.HasPrefix(data, []byte("GIF89a")):
		return GIF, nil
	case len(data) >= 12 && string(data[:4]) == "RIFF" && string(data[8:12]) == "WEBP":
		return WebP, nil
	case isHEIF(data):
		return HEIC, nil
	case bytes.HasPrefix(data, []byte("%PDF-")):
		return PDF, nil
	case isSVG(data):
		return SVG, nil
	}
	return detectByExtension(data, strings.ToLower(path.Ext(filename)))
}

func isHEIF(data []byte) bool {
	return len(data) >= 12 && string(data[4:8]) == "ftyp" && slices.Contains(heifBrands, string(data[8:12]))
}

// detectByExtension handles text, embroidery and 3D model formats, which have weak or no magic
// numbers.
func detectByExtension(data []byte, ext string) (Format, error) {
	sniffed := http.DetectContentType(data)
	switch ext {
	case ".csv", ".txt":
		if !isPlainText(data, sniffed) {
			return Format{}, ErrUnsupported
		}
		if ext == ".csv" {
			return CSV, nil
		}
		return Text, nil
	case ".xml":
		body := bytes.TrimPrefix(data, bom)
		if strings.HasPrefix(http.DetectContentType(body), "text/xml") && isText(data) {
			return XML, nil
		}
	case ".pes":
		if bytes.HasPrefix(data, []byte("#PES")) {
			return PES, nil
		}
	case ".dst":
		if bytes.HasPrefix(data, []byte("LA:")) {
			return DST, nil
		}
	case ".stl":
		if isBinarySTL(data) || isPlainText(data, sniffed) && bytes.HasPrefix(bytes.TrimSpace(data), []byte("solid")) {
			return STL, nil
		}
	case ".obj":
		if isPlainText(data, sniffed) {
			return OBJ, nil
		}
	case ".3mf":
		if bytes.HasPrefix(data, []byte("PK\x03\x04")) {
			return ThreeMF, nil
		}
	case ".step", ".stp":
		if isPlainText(data, sniffed) && bytes.HasPrefix(bytes.TrimSpace(data), []byte("ISO-10303-21")) {
			return STEP, nil
		}
	case ".jef", ".exp":
		// No magic number: accept opaque binary content only.
		if sniffed == "application/octet-stream" && len(data) > 0 {
			if ext == ".jef" {
				return JEF, nil
			}
			return EXP, nil
		}
	}
	return Format{}, ErrUnsupported
}

// isBinarySTL checks the binary STL layout: an 80-byte header, a triangle count, 50 bytes per
// triangle.
func isBinarySTL(data []byte) bool {
	if len(data) < 84 {
		return false
	}
	n := uint64(binary.LittleEndian.Uint32(data[80:84]))
	return n > 0 && uint64(len(data)) == 84+50*n
}

// isPlainText accepts UTF-8 text that browsers would not sniff as markup.
func isPlainText(data []byte, sniffed string) bool {
	return isText(data) && strings.HasPrefix(sniffed, "text/plain")
}

// bom is the byte order mark of UTF-8.
var bom = []byte("\xEF\xBB\xBF")

func isText(data []byte) bool {
	body := bytes.TrimPrefix(data, bom)
	return len(body) > 0 && utf8.Valid(body) && !bytes.ContainsRune(body, 0)
}

package media

import (
	"mime"
	"strings"
	"unicode"
)

// maxNameRunes bounds stored file names.
const maxNameRunes = 120

// SafeName returns a display file name without path, control or reserved characters,
// ending with ext (the extension of the stored format).
func SafeName(name, ext string) string {
	if i := strings.LastIndexAny(name, `/\`); i >= 0 {
		name = name[i+1:]
	}
	name = strings.Map(func(r rune) rune {
		switch {
		case r == unicode.ReplacementChar, unicode.IsControl(r), unicode.Is(unicode.Cf, r):
			return -1
		case strings.ContainsRune(`<>:"|?*;`, r):
			return '_'
		}
		return r
	}, name)
	if i := strings.LastIndexByte(name, '.'); i >= 0 {
		name = name[:i]
	}
	name = strings.Trim(strings.Join(strings.Fields(name), " "), " .")
	if r := []rune(name); len(r) > maxNameRunes {
		name = strings.TrimRight(string(r[:maxNameRunes]), " .")
	}
	if name == "" {
		name = "file"
	}
	return name + ext
}

// Disposition returns a Content-Disposition header value; images are shown inline,
// everything else is downloaded.
func Disposition(name, contentType string) string {
	kind := "attachment"
	if strings.HasPrefix(contentType, "image/") {
		kind = "inline"
	}
	if v := mime.FormatMediaType(kind, map[string]string{"filename": name}); v != "" {
		return v
	}
	return kind
}

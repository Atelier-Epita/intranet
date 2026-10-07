package facturx

import (
	"bytes"
	"fmt"
	"regexp"
	"strconv"
)

// Header is the PDF header written by Embed: version 1.7 followed by the binary marker comment
// (four bytes above 127) required by PDF/A (ISO 19005-3, 6.1.2).
const Header = "%PDF-1.7\n%\xe2\xe3\xcf\xd3\n"

var (
	headerRe = regexp.MustCompile(`^%PDF-1\.[0-7]\r?\n`)
	xrefRe   = regexp.MustCompile(`^xref\r?\n0 (\d+)\r?\n`)
)

// rebase replaces the header of base (a single-revision PDF with a classic xref table, as
// written by fpdf) with Header and shifts every xref offset accordingly. It returns the new
// file and the offset of its xref table.
func rebase(base []byte) ([]byte, int, error) {
	start, ok := match(startxrefRe, base)
	h := headerRe.Find(base)
	if !ok || h == nil || start <= len(h) || start >= len(base) {
		return nil, 0, ErrUnsupported
	}
	m := xrefRe.FindSubmatch(base[start:])
	if m == nil {
		return nil, 0, ErrUnsupported
	}
	n, _ := strconv.Atoi(string(m[1]))
	entries := start + len(m[0])
	end := entries + 20*n
	if end > len(base) {
		return nil, 0, ErrUnsupported
	}
	delta := len(Header) - len(h)
	var out bytes.Buffer
	out.Grow(len(base) + delta)
	out.WriteString(Header)
	out.Write(base[len(h):entries])
	for i := range n {
		e := base[entries+20*i : entries+20*i+20]
		off, err := strconv.Atoi(string(e[:10]))
		switch {
		case e[17] != 'n':
			out.Write(e)
		case err != nil:
			return nil, 0, ErrUnsupported
		default:
			fmt.Fprintf(&out, "%010d%s", off+delta, e[10:])
		}
	}
	trailer := base[end:]
	loc := startxrefRe.FindIndex(trailer)
	if loc == nil {
		return nil, 0, ErrUnsupported
	}
	out.Write(trailer[:loc[0]])
	fmt.Fprintf(&out, "startxref\n%d\n%%%%EOF\n", start+delta)
	return out.Bytes(), start + delta, nil
}

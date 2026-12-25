package csvx

import (
	"bufio"
	"strings"
)

// Characters starting a formula, characters a spreadsheet may split a cell on whatever our
// separator is, and characters it may drop before a formula.
const (
	formulaStarts = "=+-@"
	separators    = ";,\t\r\n"
	skipped       = " '\""
)

// escapeFormulas adds a "'" before every formula start that follows the beginning of s or a separator.
func escapeFormulas(s string) string {
	return mapFormulas(s, func(lead string) string { return lead + "'" })
}

// unescapeFormulas is the inverse of escapeFormulas.
func unescapeFormulas(s string) string {
	return mapFormulas(s, func(lead string) string { return strings.TrimSuffix(lead, "'") })
}

// mapFormulas applies fn to the skipped characters before every possible formula start of s.
func mapFormulas(s string, fn func(lead string) string) string {
	if !strings.ContainsAny(s, formulaStarts) {
		return s
	}
	var b strings.Builder
	for s != "" {
		rest := strings.TrimLeft(s, skipped)
		lead := s[:len(s)-len(rest)]
		if rest != "" && strings.IndexByte(formulaStarts, rest[0]) >= 0 {
			lead = fn(lead)
		}
		end := strings.IndexAny(rest, separators) + 1
		if end == 0 {
			end = len(rest)
		}
		b.WriteString(lead)
		b.WriteString(rest[:end])
		s = rest[end:]
	}
	return b.String()
}

// writeRecord writes one CSV line. Unlike encoding/csv it also quotes the cells holding a separator
// other than ours. Write errors are kept by w until Flush.
func writeRecord(w *bufio.Writer, rec []string) error {
	for i, cell := range rec {
		if i > 0 {
			_ = w.WriteByte(',')
		}
		if cell == "" && len(rec) == 1 || strings.ContainsAny(cell, separators+`"`) || strings.HasPrefix(cell, " ") {
			cell = `"` + strings.ReplaceAll(cell, `"`, `""`) + `"`
		}
		_, _ = w.WriteString(cell)
	}
	return w.WriteByte('\n')
}

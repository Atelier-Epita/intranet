// Package csvx reads and writes CSV files for bulk import and export.
//
// Columns are declared once per type and drive both directions. Reading accepts
// "," or ";" separators (French spreadsheets use ";") and a UTF-8 BOM; writing
// neutralises formula injection.
package csvx

import (
	"bufio"
	"bytes"
	"encoding/csv"
	"errors"
	"fmt"
	"io"
	"strings"
)

// Column maps one CSV column to a field of T.
type Column[T any] struct {
	Name     string
	Required bool
	// Get formats the field for export; nil means the column is import-only.
	Get func(T) string
	// Set parses the cell into the field; nil means the column is export-only.
	Set func(*T, string) error
}

// LineError describes an invalid cell or row.
type LineError struct {
	Line    int    `json:"line"`
	Column  string `json:"column,omitempty"`
	Message string `json:"message"`
}

// ErrTooManyRows is returned when the file exceeds the row limit.
var ErrTooManyRows = errors.New("csvx: too many rows")

const bom = "\ufeff"

// Write writes a header and one line per row. A BOM is added for spreadsheet compatibility.
func Write[T any](w io.Writer, cols []Column[T], rows []T) error {
	if _, err := io.WriteString(w, bom); err != nil {
		return err
	}
	cw := csv.NewWriter(w)
	var header []string
	for _, c := range cols {
		if c.Get != nil {
			header = append(header, c.Name)
		}
	}
	if err := cw.Write(header); err != nil {
		return err
	}
	for _, r := range rows {
		var rec []string
		for _, c := range cols {
			if c.Get != nil {
				rec = append(rec, sanitize(c.Get(r)))
			}
		}
		if err := cw.Write(rec); err != nil {
			return err
		}
	}
	cw.Flush()
	return cw.Error()
}

// sanitize prevents spreadsheet formula injection.
func sanitize(s string) string {
	if s != "" && strings.ContainsRune("=+-@\t\r", rune(s[0])) {
		return "'" + s
	}
	return s
}

// Read parses r into values of T. Line errors do not stop parsing; rows with errors are skipped.
func Read[T any](r io.Reader, cols []Column[T], maxRows int) ([]T, []LineError, error) {
	br := bufio.NewReader(r)
	head, _ := br.Peek(4096)
	head = bytes.TrimPrefix(head, []byte(bom))
	sep := ','
	if first, _, _ := bytes.Cut(head, []byte("\n")); bytes.Count(first, []byte(";")) > bytes.Count(first, []byte(",")) {
		sep = ';'
	}
	if b, _ := br.Peek(len(bom)); string(b) == bom {
		_, _ = br.Discard(len(bom))
	}
	cr := csv.NewReader(br)
	cr.Comma = sep
	cr.FieldsPerRecord = -1
	cr.TrimLeadingSpace = true

	header, err := cr.Read()
	if err != nil {
		return nil, nil, fmt.Errorf("csvx: header: %w", err)
	}
	index, errs := mapHeader(header, cols)
	if len(errs) > 0 {
		return nil, errs, nil
	}
	var out []T
	for line := 2; ; line++ {
		rec, err := cr.Read()
		if errors.Is(err, io.EOF) {
			return out, errs, nil
		}
		if err != nil {
			errs = append(errs, LineError{Line: line, Message: err.Error()})
			continue
		}
		if len(out) >= maxRows {
			return nil, nil, ErrTooManyRows
		}
		v, lineErrs := parseRow(rec, line, index, cols)
		if len(lineErrs) > 0 {
			errs = append(errs, lineErrs...)
			continue
		}
		out = append(out, v)
	}
}

func mapHeader[T any](header []string, cols []Column[T]) (map[string]int, []LineError) {
	index := map[string]int{}
	for i, h := range header {
		index[strings.ToLower(strings.TrimSpace(h))] = i
	}
	var errs []LineError
	for _, c := range cols {
		if _, ok := index[c.Name]; !ok && c.Required && c.Set != nil {
			errs = append(errs, LineError{Line: 1, Column: c.Name, Message: "missing column"})
		}
	}
	return index, errs
}

func parseRow[T any](rec []string, line int, index map[string]int, cols []Column[T]) (T, []LineError) {
	var v T
	var errs []LineError
	for _, c := range cols {
		if c.Set == nil {
			continue
		}
		cell := ""
		if i, ok := index[c.Name]; ok && i < len(rec) {
			cell = strings.TrimSpace(rec[i])
		}
		if cell == "" {
			if c.Required {
				errs = append(errs, LineError{Line: line, Column: c.Name, Message: "required"})
			}
			continue
		}
		if err := c.Set(&v, cell); err != nil {
			errs = append(errs, LineError{Line: line, Column: c.Name, Message: err.Error()})
		}
	}
	return v, errs
}

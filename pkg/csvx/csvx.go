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
	s, err := NewStream(w, cols)
	if err != nil {
		return err
	}
	for _, r := range rows {
		if err := s.Write(r); err != nil {
			return err
		}
	}
	return s.Close()
}

// Stream writes rows one by one, for large exports.
type Stream[T any] struct {
	w    *csv.Writer
	cols []Column[T]
}

// NewStream writes the BOM and the header of the exported columns.
func NewStream[T any](w io.Writer, cols []Column[T]) (*Stream[T], error) {
	if _, err := io.WriteString(w, bom); err != nil {
		return nil, err
	}
	s := &Stream[T]{w: csv.NewWriter(w)}
	var header []string
	for _, c := range cols {
		if c.Get != nil {
			s.cols = append(s.cols, c)
			header = append(header, c.Name)
		}
	}
	return s, s.w.Write(header)
}

// Write appends one row.
func (s *Stream[T]) Write(v T) error {
	rec := make([]string, len(s.cols))
	for i, c := range s.cols {
		rec[i] = sanitize(c.Get(v))
	}
	return s.w.Write(rec)
}

// Close flushes the rows; it does not close the underlying writer.
func (s *Stream[T]) Close() error {
	s.w.Flush()
	return s.w.Error()
}

// sanitize prevents spreadsheet formula injection.
func sanitize(s string) string {
	if s != "" && strings.ContainsRune("=+-@\t\r", rune(s[0])) {
		return "'" + s
	}
	return s
}

// Row is a parsed value with its 1-based line number in the file.
type Row[T any] struct {
	Line  int
	Value T
}

// ReadRows is Read keeping the line number of every valid row.
func ReadRows[T any](r io.Reader, cols []Column[T], maxRows int) ([]Row[T], []LineError, error) {
	return read(r, cols, maxRows)
}

// Read parses r into values of T. Unknown header columns are rejected (columns
// declared export-only are accepted so exports can be re-imported). Line errors do not stop parsing; rows with errors are skipped.
func Read[T any](r io.Reader, cols []Column[T], maxRows int) ([]T, []LineError, error) {
	rows, errs, err := read(r, cols, maxRows)
	if rows == nil {
		return nil, errs, err
	}
	out := make([]T, len(rows))
	for i, row := range rows {
		out[i] = row.Value
	}
	return out, errs, err
}

func read[T any](r io.Reader, cols []Column[T], maxRows int) ([]Row[T], []LineError, error) {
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
	var out []Row[T]
	for {
		rec, err := cr.Read()
		if errors.Is(err, io.EOF) {
			return out, errs, nil
		}
		if err != nil {
			var pe *csv.ParseError
			line := 0
			if errors.As(err, &pe) {
				line = pe.StartLine
			}
			errs = append(errs, LineError{Line: line, Message: err.Error()})
			continue
		}
		line, _ := cr.FieldPos(0)
		if len(out) >= maxRows {
			return nil, nil, ErrTooManyRows
		}
		v, lineErrs := parseRow(rec, line, index, cols)
		if len(lineErrs) > 0 {
			errs = append(errs, lineErrs...)
			continue
		}
		out = append(out, Row[T]{Line: line, Value: v})
	}
}

func mapHeader[T any](header []string, cols []Column[T]) (map[string]int, []LineError) {
	index := map[string]int{}
	for i, h := range header {
		index[strings.ToLower(strings.TrimSpace(h))] = i
	}
	var errs []LineError
	known := map[string]bool{}
	for _, c := range cols {
		known[c.Name] = true
	}
	for i, h := range header {
		if name := strings.ToLower(strings.TrimSpace(h)); name != "" && !known[name] {
			errs = append(errs, LineError{Line: 1, Column: header[i], Message: "unknown column"})
		}
	}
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

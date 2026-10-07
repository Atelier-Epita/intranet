package api

import (
	"context"
	"encoding/csv"
	"fmt"
	"io"
	"net/http"
	"sort"
	"strconv"
	"strings"

	"github.com/gin-gonic/gin"

	"github.com/Atelier-Epita/intranet/pkg/audit"
	"github.com/Atelier-Epita/intranet/pkg/csvx"
	"github.com/Atelier-Epita/intranet/pkg/httpx"
	"github.com/Atelier-Epita/intranet/pkg/problem"
	"github.com/Atelier-Epita/intranet/services/inventory/internal/store"
)

const (
	maxImportRows  = 5000
	maxImportBytes = 5 << 20
)

// importLine is the outcome of one imported row.
type importLine struct {
	Line   int    `json:"line"`
	ID     string `json:"id,omitempty"`
	Code   string `json:"short_code,omitempty"`
	Status string `json:"status,omitempty"`
	Error  string `json:"error,omitempty"`
}

// importReport is the response of every CSV import: nothing is written when errors is not empty.
type importReport struct {
	DryRun bool             `json:"dry_run"`
	Valid  int              `json:"valid"`
	Errors []csvx.LineError `json:"errors"`
	Lines  []importLine     `json:"lines,omitempty"`
}

// readUpload parses the multipart "file" field with cols; ok is false when a response was sent.
func readUpload[T any](c *gin.Context, cols []csvx.Column[T]) ([]csvx.Row[T], []csvx.LineError, bool) {
	c.Request.Body = http.MaxBytesReader(c.Writer, c.Request.Body, maxImportBytes)
	fh, err := c.FormFile("file")
	if err != nil {
		httpx.Fail(c, problem.BadRequest("invalid_file", "a CSV file is expected in the multipart field \"file\" (max 5 MiB)"))
		return nil, nil, false
	}
	f, err := fh.Open()
	if err != nil {
		httpx.Fail(c, problem.BadRequest("invalid_file", "file cannot be read"))
		return nil, nil, false
	}
	defer func() { _ = f.Close() }()
	rows, errs, err := csvx.ReadRows(f, cols, maxImportRows)
	if err != nil {
		httpx.Fail(c, problem.BadRequest("invalid_csv", fmt.Sprintf("CSV cannot be parsed (max %d rows)", maxImportRows)))
		return nil, nil, false
	}
	return rows, errs, true
}

func dryRun(c *gin.Context) bool {
	return c.Query("dry_run") == "true" || c.PostForm("dry_run") == "true"
}

// lineErrors converts a domain error into line errors (one per invalid field).
func lineErrors(line int, err error) []csvx.LineError {
	p := problem.From(err)
	if len(p.Fields) == 0 {
		return []csvx.LineError{{Line: line, Message: p.Code}}
	}
	keys := make([]string, 0, len(p.Fields))
	for k := range p.Fields {
		keys = append(keys, k)
	}
	sort.Strings(keys)
	out := make([]csvx.LineError, 0, len(keys))
	for _, k := range keys {
		out = append(out, csvx.LineError{Line: line, Column: k, Message: p.Fields[k]})
	}
	return out
}

// finishImport answers 422 with every error, the dry-run summary, or the result of write.
func finishImport(c *gin.Context, valid int, errs []csvx.LineError, write func() []importLine) {
	rep := importReport{DryRun: dryRun(c), Valid: valid, Errors: errs}
	if rep.Errors == nil {
		rep.Errors = []csvx.LineError{}
	}
	if len(errs) > 0 {
		sort.SliceStable(rep.Errors, func(i, j int) bool { return rep.Errors[i].Line < rep.Errors[j].Line })
		rep.Valid = 0
		c.JSON(http.StatusUnprocessableEntity, rep)
		return
	}
	if !rep.DryRun {
		rep.Lines = write()
	}
	c.JSON(http.StatusOK, rep)
}

// csvStream writes a CSV export row by row (exports may hold 100k+ rows).
type csvStream[T any] struct {
	w    *csv.Writer
	cols []csvx.Column[T]
}

// startCSV sends the headers, BOM and header line of an export.
func startCSV[T any](c *gin.Context, name string, cols []csvx.Column[T]) (*csvStream[T], error) {
	c.Header("Content-Disposition", `attachment; filename="`+name+`"`)
	c.Header("Content-Type", "text/csv; charset=utf-8")
	c.Status(http.StatusOK)
	if _, err := io.WriteString(c.Writer, "\ufeff"); err != nil {
		return nil, err
	}
	s := &csvStream[T]{w: csv.NewWriter(c.Writer), cols: cols}
	header := make([]string, 0, len(cols))
	for _, col := range cols {
		header = append(header, col.Name)
	}
	return s, s.w.Write(header)
}

// write appends one row, neutralising spreadsheet formulas.
func (s *csvStream[T]) write(v T) error {
	rec := make([]string, 0, len(s.cols))
	for _, col := range s.cols {
		cell := col.Get(v)
		if cell != "" && strings.ContainsRune("=+-@\t\r", rune(cell[0])) {
			cell = "'" + cell
		}
		rec = append(rec, cell)
	}
	return s.w.Write(rec)
}

func (s *csvStream[T]) close() error {
	s.w.Flush()
	return s.w.Error()
}

// auditExport records an export (a read of a whole collection).
func (h *Handler) auditExport(ctx context.Context, action, resource string) error {
	rec := store.Record(ctx, action, resource)
	err := h.Items.Store.Tx(ctx, []audit.Record{rec}, func(context.Context) error { return nil })
	if err != nil {
		return problem.Unavailable("audit unavailable").Wrap(err)
	}
	return nil
}

func joinList(s []string) string { return strings.Join(s, "|") }

func splitList(s string) []string {
	out := []string{}
	for _, p := range strings.Split(s, "|") {
		if p = strings.TrimSpace(p); p != "" {
			out = append(out, p)
		}
	}
	return out
}

// parseNum parses a decimal accepting a French comma ("12,5").
func parseNum(s string) (*float64, error) {
	v, err := strconv.ParseFloat(strings.ReplaceAll(s, ",", "."), 64)
	if err != nil {
		return nil, fmt.Errorf("invalid number")
	}
	return &v, nil
}

func formatNum(p *float64) string {
	if p == nil {
		return ""
	}
	return strconv.FormatFloat(*p, 'f', -1, 64)
}

// parseCustom parses "key=value|key=value".
func parseCustom(s string) (map[string]string, error) {
	out := map[string]string{}
	for _, kv := range splitList(s) {
		k, v, ok := strings.Cut(kv, "=")
		if !ok || strings.TrimSpace(k) == "" {
			return nil, fmt.Errorf("expected key=value pairs separated by |")
		}
		out[strings.TrimSpace(k)] = strings.TrimSpace(v)
	}
	return out, nil
}

func formatCustom(m map[string]string) string {
	keys := make([]string, 0, len(m))
	for k := range m {
		keys = append(keys, k)
	}
	sort.Strings(keys)
	parts := make([]string, 0, len(keys))
	for _, k := range keys {
		parts = append(parts, k+"="+m[k])
	}
	return joinList(parts)
}

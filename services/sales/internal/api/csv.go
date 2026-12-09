package api

import (
	"encoding/csv"
	"fmt"
	"io"
	"net/http"
	"regexp"
	"sort"
	"strconv"
	"strings"

	"github.com/gin-gonic/gin"

	"github.com/Atelier-Epita/intranet/pkg/csvx"
	"github.com/Atelier-Epita/intranet/pkg/httpx"
	"github.com/Atelier-Epita/intranet/pkg/problem"
)

const (
	maxImportRows  = 5000
	maxImportBytes = 5 << 20
)

// importLine is the outcome of one imported row.
type importLine struct {
	Line   int    `json:"line"`
	ID     string `json:"id,omitempty"`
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

// csvStream writes a CSV export row by row.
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

var hundredthsRe = regexp.MustCompile(`^(\d{1,12})(?:\.(\d{1,2}))?$`)

// parseHundredths parses a non-negative decimal with at most two decimals ("12,5" or "12.50 €")
// into hundredths: euros to cents, percentages to basis points.
func parseHundredths(s string) (int64, error) {
	s = strings.NewReplacer(",", ".", " ", "", "\u00a0", "", "€", "", "%", "").Replace(strings.TrimSpace(s))
	m := hundredthsRe.FindStringSubmatch(s)
	if m == nil {
		return 0, fmt.Errorf("invalid amount")
	}
	whole, _ := strconv.ParseInt(m[1], 10, 64)
	frac := m[2]
	for len(frac) < 2 {
		frac += "0"
	}
	f, _ := strconv.ParseInt(frac, 10, 64)
	return whole*100 + f, nil
}

// formatHundredths formats hundredths with two decimals ("12.50"); trimmed drops ".00".
func formatHundredths(v int64, trimmed bool) string {
	s := fmt.Sprintf("%d.%02d", v/100, v%100)
	if trimmed {
		s = strings.TrimSuffix(strings.TrimSuffix(s, "0"), ".0")
		s = strings.TrimSuffix(s, ".")
	}
	return s
}

// parseBool accepts true/false, 1/0, yes/no, oui/non.
func parseBool(s string) (bool, error) {
	switch strings.ToLower(strings.TrimSpace(s)) {
	case "true", "1", "yes", "oui", "vrai":
		return true, nil
	case "false", "0", "no", "non", "faux":
		return false, nil
	}
	return false, fmt.Errorf("expected true or false")
}

// parsePairs parses "key=value|key=value".
func parsePairs(s string) (map[string]string, error) {
	out := map[string]string{}
	for _, kv := range strings.Split(s, "|") {
		if kv = strings.TrimSpace(kv); kv == "" {
			continue
		}
		k, v, ok := strings.Cut(kv, "=")
		if !ok || strings.TrimSpace(k) == "" {
			return nil, fmt.Errorf("expected key=value pairs separated by |")
		}
		out[strings.TrimSpace(k)] = strings.TrimSpace(v)
	}
	return out, nil
}

func formatPairs(m map[string]string) string {
	keys := make([]string, 0, len(m))
	for k := range m {
		keys = append(keys, k)
	}
	sort.Strings(keys)
	parts := make([]string, 0, len(keys))
	for _, k := range keys {
		parts = append(parts, k+"="+m[k])
	}
	return strings.Join(parts, "|")
}

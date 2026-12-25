// Package csvimport serves the bulk CSV import and export endpoints.
//
// An import is all or nothing: every line is checked first, and nothing is written when one is
// invalid or when the client asks for a dry run.
package csvimport

import (
	"fmt"
	"maps"
	"net/http"
	"slices"

	"github.com/gin-gonic/gin"

	"github.com/Atelier-Epita/intranet/pkg/csvx"
	"github.com/Atelier-Epita/intranet/pkg/httpx"
	"github.com/Atelier-Epita/intranet/pkg/problem"
)

const (
	maxRows  = 5000
	maxBytes = 5 << 20
)

// Line is the outcome of one imported row.
type Line struct {
	Line   int    `json:"line"`
	ID     string `json:"id,omitempty"`
	Code   string `json:"short_code,omitempty"`
	Status string `json:"status,omitempty"`
	Error  string `json:"error,omitempty"`
}

// report is the response of every import.
type report struct {
	DryRun bool             `json:"dry_run"`
	Valid  int              `json:"valid"`
	Errors []csvx.LineError `json:"errors"`
	Lines  []Line           `json:"lines,omitempty"`
}

// Read parses the multipart "file" field with cols; ok is false when a response was sent.
func Read[T any](c *gin.Context, cols []csvx.Column[T]) (rows []csvx.Row[T], errs []csvx.LineError, ok bool) {
	c.Request.Body = http.MaxBytesReader(c.Writer, c.Request.Body, maxBytes)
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
	if rows, errs, err = csvx.ReadRows(f, cols, maxRows); err != nil {
		httpx.Fail(c, problem.BadRequest("invalid_csv", fmt.Sprintf("CSV cannot be parsed (max %d rows)", maxRows)))
		return nil, nil, false
	}
	return rows, errs, true
}

// LineErrors converts a domain error into line errors (one per invalid field).
func LineErrors(line int, err error) []csvx.LineError {
	p := problem.From(err)
	if len(p.Fields) == 0 {
		return []csvx.LineError{{Line: line, Message: p.Code}}
	}
	out := make([]csvx.LineError, 0, len(p.Fields))
	for _, k := range slices.Sorted(maps.Keys(p.Fields)) {
		out = append(out, csvx.LineError{Line: line, Column: k, Message: p.Fields[k]})
	}
	return out
}

// Finish answers 422 with the errors (see csvx.LimitErrors), the summary of a dry run, or the result of write.
func Finish(c *gin.Context, valid int, errs []csvx.LineError, write func() []Line) {
	if len(errs) > 0 {
		slices.SortStableFunc(errs, func(a, b csvx.LineError) int { return a.Line - b.Line })
		c.JSON(http.StatusUnprocessableEntity, report{DryRun: dryRun(c), Errors: csvx.LimitErrors(errs)})
		return
	}
	rep := report{DryRun: dryRun(c), Valid: valid, Errors: []csvx.LineError{}}
	if !rep.DryRun {
		rep.Lines = write()
	}
	c.JSON(http.StatusOK, rep)
}

func dryRun(c *gin.Context) bool {
	return c.Query("dry_run") == "true" || c.PostForm("dry_run") == "true"
}

// Export starts a CSV download; the caller writes the rows, then closes the stream.
func Export[T any](c *gin.Context, name string, cols []csvx.Column[T]) (*csvx.Stream[T], error) {
	c.Header("Content-Disposition", `attachment; filename="`+name+`"`)
	c.Header("Content-Type", "text/csv; charset=utf-8")
	c.Status(http.StatusOK)
	return csvx.NewStream(c.Writer, cols)
}

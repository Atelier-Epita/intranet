package api

import (
	"context"
	"errors"
	"fmt"
	"net/http"
	"strings"

	"github.com/gin-gonic/gin"

	"github.com/Atelier-Epita/intranet/pkg/csvx"
	"github.com/Atelier-Epita/intranet/pkg/httpx"
	"github.com/Atelier-Epita/intranet/pkg/problem"
	"github.com/Atelier-Epita/intranet/services/members/internal/member"
)

const (
	maxImportRows  = 500
	maxImportBytes = 1 << 20
)

func joinList(s []string) string { return strings.Join(s, "|") }

func splitList(s string) []string {
	var out []string
	for _, p := range strings.Split(s, "|") {
		if p = strings.TrimSpace(p); p != "" {
			out = append(out, p)
		}
	}
	return out
}

func set(fn func(*member.Input, string)) func(*member.Input, string) error {
	return func(in *member.Input, v string) error { fn(in, v); return nil }
}

// importColumns is the documented import format (see openapi.yaml).
func (h *Handler) importColumns(ctx context.Context) []csvx.Column[member.Input] {
	return []csvx.Column[member.Input]{
		{Name: "first_name", Required: true, Set: set(func(in *member.Input, v string) { in.FirstName = v })},
		{Name: "last_name", Required: true, Set: set(func(in *member.Input, v string) { in.LastName = v })},
		{Name: "personal_email", Set: set(func(in *member.Input, v string) { in.PersonalEmail = v })},
		{Name: "phone", Set: set(func(in *member.Input, v string) { in.Phone = v })},
		{Name: "poles", Set: func(in *member.Input, v string) error {
			in.Poles = splitList(v)
			if !member.ValidPoles(in.Poles) {
				return fmt.Errorf("unknown pole (allowed: %s)", joinList(member.Poles))
			}
			return nil
		}},
		{Name: "site", Set: func(in *member.Input, v string) error {
			in.SiteIDs = []string{v}
			if !member.ValidSites(in.SiteIDs) {
				return errors.New("invalid site identifier")
			}
			return nil
		}},
		{Name: "status", Set: func(in *member.Input, v string) error {
			ok, err := h.Membership.StatusExists(ctx, v)
			if err != nil || !ok {
				return errors.New("unknown status")
			}
			in.Status = v
			return nil
		}},
	}
}

var exportColumns = []csvx.Column[member.View]{
	{Name: "id", Get: func(v member.View) string { return v.ID }},
	{Name: "first_name", Get: func(v member.View) string { return v.FirstName }},
	{Name: "last_name", Get: func(v member.View) string { return v.LastName }},
	{Name: "display_name", Get: func(v member.View) string { return v.DisplayName }},
	{Name: "workspace_email", Get: func(v member.View) string { return v.WorkspaceEmail }},
	{Name: "personal_email", Get: func(v member.View) string { return private(v).PersonalEmail }},
	{Name: "phone", Get: func(v member.View) string { return private(v).Phone }},
	{Name: "poles", Get: func(v member.View) string { return joinList(v.Poles) }},
	{Name: "site", Get: func(v member.View) string { return joinList(v.SiteIDs) }},
	{Name: "status", Get: func(v member.View) string { return v.Status }},
}

func private(v member.View) member.Private {
	if v.Private == nil {
		return member.Private{}
	}
	return *v.Private
}

func (h *Handler) exportCSV(c *gin.Context) {
	f, ok := h.filter(c, PermExport)
	if !ok || !h.check(c, PermExport, member.Collection) {
		return
	}
	ctx := c.Request.Context()
	var rows []member.View
	collect := func(v member.View) error { rows = append(rows, v); return nil }
	if err := h.Members.Each(ctx, f, collect); err != nil { //nolint:forbidigo // members.member.export, audited
		httpx.Fail(c, err)
		return
	}
	if err := h.Members.AuditRead(ctx, PermExport, member.Collection.String()); err != nil {
		httpx.Fail(c, err)
		return
	}
	c.Header("Content-Disposition", `attachment; filename="members.csv"`)
	c.Status(http.StatusOK)
	c.Header("Content-Type", "text/csv; charset=utf-8")
	_ = csvx.Write(c.Writer, exportColumns, rows)
}

type importLine struct {
	Line           int    `json:"line"`
	MemberID       string `json:"member_id,omitempty"`
	ProvisioningID string `json:"provisioning_id,omitempty"`
	Error          string `json:"error,omitempty"`
}

type importReport struct {
	DryRun bool             `json:"dry_run"`
	Valid  int              `json:"valid"`
	Errors []csvx.LineError `json:"errors"`
	Lines  []importLine     `json:"lines,omitempty"`
}

func (h *Handler) importCSV(c *gin.Context) {
	if !h.check(c, PermCreate, member.Collection) {
		return
	}
	c.Request.Body = http.MaxBytesReader(c.Writer, c.Request.Body, maxImportBytes)
	fh, err := c.FormFile("file")
	if err != nil {
		httpx.Fail(c, problem.BadRequest("invalid_file", "a CSV file is expected in the multipart field \"file\" (max 1 MiB)"))
		return
	}
	file, err := fh.Open()
	if err != nil {
		httpx.Fail(c, problem.BadRequest("invalid_file", "file cannot be read"))
		return
	}
	defer func() { _ = file.Close() }()
	ctx := c.Request.Context()
	rows, errs, err := csvx.Read(file, h.importColumns(ctx), maxImportRows)
	if err != nil {
		httpx.Fail(c, problem.BadRequest("invalid_csv", fmt.Sprintf("CSV cannot be parsed (max %d rows)", maxImportRows)))
		return
	}
	lines := rowLines(len(rows), errs)
	for i, in := range rows {
		if verr := in.Validate(); verr != nil {
			for field, tag := range problem.From(verr).Fields {
				errs = append(errs, csvx.LineError{Line: lines[i], Column: field, Message: tag})
			}
		}
	}
	rep := importReport{DryRun: c.Query("dry_run") == "true" || c.PostForm("dry_run") == "true", Valid: len(rows), Errors: csvx.LimitErrors(errs)}
	if rep.Errors == nil {
		rep.Errors = []csvx.LineError{}
	}
	if len(errs) > 0 {
		rep.Valid = 0
		c.JSON(http.StatusUnprocessableEntity, rep)
		return
	}
	if !rep.DryRun {
		rep.Lines = h.importRows(ctx, rows, lines)
	}
	c.JSON(http.StatusOK, rep)
}

// rowLines returns the CSV line of each valid row: lines with errors were skipped by the reader.
func rowLines(n int, errs []csvx.LineError) []int {
	bad := map[int]bool{}
	for _, e := range errs {
		bad[e.Line] = true
	}
	out := make([]int, 0, n)
	for line := 2; len(out) < n; line++ {
		if !bad[line] {
			out = append(out, line)
		}
	}
	return out
}

func (h *Handler) importRows(ctx context.Context, rows []member.Input, lines []int) []importLine {
	out := make([]importLine, 0, len(rows))
	for i, in := range rows {
		l := importLine{Line: lines[i]}
		res, err := h.Members.Create(ctx, in)
		switch {
		case err != nil:
			l.Error = problem.From(err).Code
		case res.Member != nil:
			l.MemberID = res.Member.ID
		default:
			l.ProvisioningID, l.Error = res.Provisioning.ID, res.Provisioning.Error
		}
		out = append(out, l)
	}
	return out
}

package order

import (
	"context"
	"io"
	"slices"
	"strconv"
	"strings"

	"github.com/xuri/excelize/v2"

	"github.com/Atelier-Epita/intranet/pkg/problem"
	"github.com/Atelier-Epita/intranet/services/projects/internal/project"
	"github.com/Atelier-Epita/intranet/services/projects/internal/text"
)

// Spreadsheet layout (French, as sent to clients). Personalised operations add one column each,
// named after the operation.
const (
	sheetOrder   = "Commande"
	sheetLists   = "Listes"
	colRecipient = "Destinataire"
	colArticle   = "Article"
	colSize      = "Taille"
	colQuantity  = "Quantité"
)

// personalColumns returns the distinct labels of the personalised operations.
func personalColumns(articles []Article) []string {
	var out []string
	for _, a := range articles {
		for _, o := range a.Operations {
			if o.Personalised && !slices.Contains(out, o.Label) {
				out = append(out, o.Label)
			}
		}
	}
	return out
}

// Template writes the blank spreadsheet of an order, with drop-down lists for article and size.
func (s *Service) Template(ctx context.Context, p project.Project, w io.Writer) error {
	articles, err := s.Articles(ctx, p)
	if err != nil {
		return err
	}
	if len(articles) == 0 {
		return problem.Conflict("no_article", "add an article before generating the spreadsheet")
	}
	f := excelize.NewFile()
	defer func() { _ = f.Close() }()
	if err := fill(f, articles); err != nil {
		return unavailable(err)
	}
	if err := f.Write(w); err != nil {
		return unavailable(err)
	}
	return nil
}

func fill(f *excelize.File, articles []Article) error {
	if err := f.SetSheetName("Sheet1", sheetOrder); err != nil {
		return err
	}
	if _, err := f.NewSheet(sheetLists); err != nil {
		return err
	}
	headers := append([]string{colRecipient, colArticle, colSize, colQuantity}, personalColumns(articles)...)
	if err := f.SetSheetRow(sheetOrder, "A1", &headers); err != nil {
		return err
	}
	var labels, sizes []string
	for _, a := range articles {
		labels = append(labels, a.Label)
		for _, v := range a.Sizes {
			if !slices.Contains(sizes, v) {
				sizes = append(sizes, v)
			}
		}
	}
	for col, list := range map[string][]string{"A": labels, "B": sizes} {
		if err := f.SetSheetCol(sheetLists, col+"1", &list); err != nil {
			return err
		}
	}
	last := strconv.Itoa(MaxBatch + 1)
	for column, source := range map[string]string{
		"B": sheetLists + "!$A$1:$A$" + strconv.Itoa(len(labels)),
		"C": sheetLists + "!$B$1:$B$" + strconv.Itoa(len(sizes)),
	} {
		dv := excelize.NewDataValidation(true)
		dv.Sqref = column + "2:" + column + last
		dv.SetSqrefDropList(source)
		if err := f.AddDataValidation(sheetOrder, dv); err != nil {
			return err
		}
	}
	end, err := excelize.ColumnNumberToName(len(headers))
	if err != nil {
		return err
	}
	if err := f.SetColWidth(sheetOrder, "A", end, 24); err != nil {
		return err
	}
	bold, err := f.NewStyle(&excelize.Style{Font: &excelize.Font{Bold: true}})
	if err != nil {
		return err
	}
	if err := f.SetCellStyle(sheetOrder, "A1", end+"1", bold); err != nil {
		return err
	}
	return f.SetSheetVisible(sheetLists, false)
}

// RowError locates a rejected cell of an imported spreadsheet.
type RowError struct {
	Row     int    `json:"row"`
	Column  string `json:"column"`
	Message string `json:"message"`
}

// ImportReport is the outcome of an import. Nothing is created when it has errors.
type ImportReport struct {
	// Items counts the garments of the valid rows.
	Items   int        `json:"items"`
	Created int        `json:"created"`
	Errors  []RowError `json:"errors"`
}

// readRows returns the rows of the order sheet, or of the first sheet.
func readRows(r io.Reader) ([][]string, error) {
	invalid := problem.Validation(map[string]string{"file": "invalid"})
	f, err := excelize.OpenReader(r, excelize.Options{UnzipSizeLimit: 32 << 20, UnzipXMLSizeLimit: 16 << 20})
	if err != nil {
		return nil, invalid
	}
	defer func() { _ = f.Close() }()
	name := sheetOrder
	if i, err := f.GetSheetIndex(name); err != nil || i < 0 {
		name = f.GetSheetName(0)
	}
	rows, err := f.GetRows(name)
	if err != nil || len(rows) == 0 || len(rows) > MaxBatch+1 {
		return nil, invalid
	}
	return rows, nil
}

// parseRows converts spreadsheet rows to item inputs; lines holds the row number of each input.
func parseRows(rows [][]string, articles []Article) (in []ItemInput, lines []int, errs []RowError) {
	index := map[string]int{}
	for i, h := range rows[0] {
		index[text.Fold(strings.TrimSpace(h))] = i
	}
	for _, required := range []string{colRecipient, colArticle, colSize} {
		if _, ok := index[text.Fold(required)]; !ok {
			errs = append(errs, RowError{Row: 1, Column: required, Message: "missing_column"})
		}
	}
	if len(errs) > 0 {
		return nil, nil, errs
	}
	for n, row := range rows[1:] {
		cell := func(header string) string {
			i, ok := index[text.Fold(header)]
			if !ok || i >= len(row) {
				return ""
			}
			return strings.TrimSpace(row[i])
		}
		if strings.TrimSpace(strings.Join(row, "")) == "" {
			continue
		}
		line := n + 2
		i := slices.IndexFunc(articles, func(a Article) bool { return text.Fold(a.Label) == text.Fold(cell(colArticle)) })
		if i < 0 {
			errs = append(errs, RowError{Row: line, Column: colArticle, Message: "unknown"})
			continue
		}
		a := articles[i]
		v := ItemInput{ArticleID: a.ID, Recipient: cell(colRecipient), Size: cell(colSize), Texts: map[string]string{}}
		if q := cell(colQuantity); q != "" {
			quantity, err := strconv.Atoi(q)
			if err != nil || quantity < 1 || quantity > MaxQuantity {
				errs = append(errs, RowError{Row: line, Column: colQuantity, Message: "invalid"})
				continue
			}
			v.Quantity = quantity
		}
		for _, o := range a.Operations {
			if o.Personalised {
				v.Texts[o.ID] = cell(o.Label)
			}
		}
		in, lines = append(in, v), append(lines, line)
	}
	return in, lines, errs
}

var fieldColumns = map[string]string{"recipient": colRecipient, "size": colSize, "quantity": colQuantity, "article_id": colArticle}

// rowErrors maps "items[i].field" validation errors back to spreadsheet cells.
func rowErrors(fields map[string]string, lines []int) []RowError {
	var out []RowError
	for key, msg := range fields {
		index, field, found := strings.Cut(strings.TrimPrefix(key, "items["), "].")
		i, err := strconv.Atoi(index)
		if !found || err != nil || i >= len(lines) {
			out = append(out, RowError{Column: key, Message: msg})
			continue
		}
		out = append(out, RowError{Row: lines[i], Column: fieldColumns[field], Message: msg})
	}
	slices.SortFunc(out, func(a, b RowError) int { return a.Row - b.Row })
	return out
}

// Import reads a filled spreadsheet and creates its items when every row is valid and dryRun is
// not set.
func (s *Service) Import(ctx context.Context, p project.Project, r io.Reader, dryRun bool) (ImportReport, error) {
	report := ImportReport{Errors: []RowError{}}
	rows, err := readRows(r)
	if err != nil {
		return report, err
	}
	articles, err := s.Articles(ctx, p)
	if err != nil {
		return report, err
	}
	in, lines, errs := parseRows(rows, articles)
	report.Errors = append(report.Errors, errs...)
	if len(in) == 0 {
		return report, nil
	}
	items, _, err := s.Prepare(ctx, p, in)
	if err != nil {
		prob := problem.From(err)
		if len(prob.Fields) == 0 {
			return report, err
		}
		report.Errors = append(report.Errors, rowErrors(prob.Fields, lines)...)
		return report, nil
	}
	report.Items = len(items)
	if dryRun || len(report.Errors) > 0 {
		return report, nil
	}
	created, err := s.CreateItems(ctx, p, in)
	report.Created = len(created)
	return report, err
}

package order_test

import (
	"bytes"
	"net/http"
	"testing"
	"time"

	"github.com/xuri/excelize/v2"

	"github.com/Atelier-Epita/intranet/pkg/ids"
	"github.com/Atelier-Epita/intranet/services/projects/internal/order"
	"github.com/Atelier-Epita/intranet/services/projects/internal/project"
	"github.com/Atelier-Epita/intranet/services/projects/internal/testenv"
)

func TestTaskFilesSurviveResubmission(t *testing.T) {
	f := setup(t)
	if err := f.s.Submit(f.ctx, f.p, []order.ItemInput{f.input("Ada", "Hello")}); err != nil {
		t.Fatal(err)
	}
	quote := f.tasks(t, order.TaskFilter{OperationID: f.quote})[0]
	logo := f.tasks(t, order.TaskFilter{OperationID: f.logo})[0]
	file := ids.New()

	_, err := f.s.SetTaskFile(f.ctx, f.p, logo.ID, file)
	wantStatus(t, err, http.StatusConflict)
	_, err = f.s.SetTaskFile(f.ctx, f.p, quote.ID, "x")
	wantStatus(t, err, http.StatusUnprocessableEntity)
	_, err = f.s.SetTaskFile(f.ctx, f.p, ids.New(), file)
	wantStatus(t, err, http.StatusNotFound)
	if _, err := f.s.SetTaskFile(f.ctx, f.p, quote.ID, file); err != nil {
		t.Fatal(err)
	}

	again := []order.ItemInput{f.input("Ada", "Hello"), f.input("Linus", "Yo")}
	if err := f.s.Submit(f.ctx, f.p, again); err != nil {
		t.Fatal(err)
	}
	files := map[string]string{}
	for _, task := range f.tasks(t, order.TaskFilter{OperationID: f.quote}) {
		files[task.Text] = task.FileID
	}
	if files["Hello"] != file || files["Yo"] != "" {
		t.Fatalf("files: %v", files)
	}
	// An empty list withdraws the garments not yet in production.
	if err := f.s.Submit(f.ctx, f.p, nil); err != nil {
		t.Fatal(err)
	}
	if n := len(f.tasks(t, order.TaskFilter{})); n != 0 {
		t.Fatalf("tasks left: %d", n)
	}
	wantStatus(t, f.s.Submit(f.ctx, f.p, []order.ItemInput{f.input("", "")}), http.StatusUnprocessableEntity)
}

func TestClientLink(t *testing.T) {
	f := setup(t)
	if _, found, err := f.s.Link(f.ctx, f.p); err != nil || found {
		t.Fatalf("no link yet: %v %v", found, err)
	}
	_, _, err := f.s.OpenLink(f.ctx, f.p, order.MaxLinkDays+1)
	wantStatus(t, err, http.StatusUnprocessableEntity)
	_, first, err := f.s.OpenLink(f.ctx, f.p, 0)
	if err != nil {
		t.Fatal(err)
	}
	_, token, err := f.s.OpenLink(f.ctx, f.p, 1)
	if err != nil {
		t.Fatal(err)
	}
	for _, bad := range []string{"", first, "unknown"} {
		_, err := f.s.Resolve(f.ctx, bad)
		wantStatus(t, err, http.StatusNotFound)
	}
	if id, err := f.s.Resolve(f.ctx, token); err != nil || id != f.p.ID {
		t.Fatalf("resolve: %s %v", id, err)
	}

	f.add(t, f.input("Interne", ""))
	if err := f.s.Submit(f.ctx, f.p, []order.ItemInput{f.input("Ada", "Hello")}); err != nil {
		t.Fatal(err)
	}
	view, err := f.s.ClientView(f.ctx, f.p)
	if err != nil || len(view.Items) != 1 || view.Items[0].Locked || len(view.Articles[0].Operations) != 2 {
		t.Fatalf("view: %+v %v", view, err)
	}

	if err := order.Accepting(f.p); err != nil {
		t.Fatal(err)
	}
	done := f.p
	done.Status = project.StatusClosed
	wantStatus(t, order.Accepting(done), http.StatusNotFound)

	f.env.Clock.Advance(48 * time.Hour)
	_, err = f.s.Resolve(f.ctx, token)
	wantStatus(t, err, http.StatusNotFound)
	if err := f.s.CloseLink(f.ctx, f.p); err != nil {
		t.Fatal(err)
	}
	if _, found, _ := f.s.Link(f.ctx, f.p); found {
		t.Fatal("link still there")
	}
}

func workbook(t *testing.T, rows ...[]string) *bytes.Reader {
	t.Helper()
	x := excelize.NewFile()
	defer func() { _ = x.Close() }()
	for i, row := range rows {
		cell, err := excelize.CoordinatesToCellName(1, i+1)
		if err != nil {
			t.Fatal(err)
		}
		if err := x.SetSheetRow("Sheet1", cell, &row); err != nil {
			t.Fatal(err)
		}
	}
	buf, err := x.WriteToBuffer()
	if err != nil {
		t.Fatal(err)
	}
	return bytes.NewReader(buf.Bytes())
}

func TestSpreadsheet(t *testing.T) {
	f := setup(t)
	empty := f.env.Create(t, testenv.Owner, "Vide")
	wantStatus(t, f.s.Template(f.ctx, empty, &bytes.Buffer{}), http.StatusConflict)

	var blank bytes.Buffer
	if err := f.s.Template(f.ctx, f.p, &blank); err != nil {
		t.Fatal(err)
	}
	report, err := f.s.Import(f.ctx, f.p, bytes.NewReader(blank.Bytes()), false)
	if err != nil || report.Items != 0 || len(report.Errors) != 0 {
		t.Fatalf("blank: %+v %v", report, err)
	}
	_, err = f.s.Import(f.ctx, f.p, bytes.NewReader([]byte("not a spreadsheet")), false)
	wantStatus(t, err, http.StatusUnprocessableEntity)

	report, err = f.s.Import(f.ctx, f.p, workbook(t, []string{"Nom"}), false)
	if err != nil || len(report.Errors) != 3 {
		t.Fatalf("headers: %+v %v", report, err)
	}

	header := []string{"destinataire", "Article", "Taille", "Quantité", "Quote"}
	report, err = f.s.Import(f.ctx, f.p, workbook(t, header,
		[]string{"Ada", "Veste", "M"},
		[]string{"Ada", "pull", "M", "zéro"},
		[]string{},
		[]string{"Ada", "pull", "XXS", "1"},
	), false)
	if err != nil || report.Created != 0 || len(report.Errors) != 3 || report.Errors[2].Row != 5 {
		t.Fatalf("rows: %+v %v", report, err)
	}

	good := [][]string{header, {"Ada", "pull", "m", "2", "Hello"}}
	report, err = f.s.Import(f.ctx, f.p, workbook(t, good...), true)
	if err != nil || report.Items != 2 || report.Created != 0 {
		t.Fatalf("dry run: %+v %v", report, err)
	}
	report, err = f.s.Import(f.ctx, f.p, workbook(t, good...), false)
	if err != nil || report.Created != 2 || len(f.tasks(t, order.TaskFilter{OperationID: f.quote})) != 2 {
		t.Fatalf("import: %+v %v", report, err)
	}
}

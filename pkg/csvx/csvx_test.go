package csvx

import (
	"bytes"
	"errors"
	"strconv"
	"strings"
	"testing"
)

type row struct {
	Name string
	Qty  int
}

var cols = []Column[row]{
	{Name: "name", Required: true, Get: func(r row) string { return r.Name }, Set: func(r *row, s string) error { r.Name = s; return nil }},
	{Name: "qty", Get: func(r row) string { return strconv.Itoa(r.Qty) }, Set: func(r *row, s string) error {
		n, err := strconv.Atoi(s)
		if err != nil {
			return errors.New("must be an integer")
		}
		r.Qty = n
		return nil
	}},
	{Name: "export_only", Get: func(row) string { return "x" }},
}

func TestRoundTrip(t *testing.T) {
	var buf bytes.Buffer
	if err := Write(&buf, cols, []row{{"perceuse", 2}, {"=cmd()", 1}}); err != nil {
		t.Fatal(err)
	}
	if !strings.Contains(buf.String(), "'=cmd()") {
		t.Fatal("formula not neutralised")
	}
	got, errs, err := Read(&buf, cols, 10)
	if err != nil || len(errs) != 0 || len(got) != 2 || got[0] != (row{"perceuse", 2}) {
		t.Fatalf("read: %v %v %+v", err, errs, got)
	}
}

func TestReadSemicolonAndErrors(t *testing.T) {
	in := "\ufeffName;Qty\nscie;3\n;4\nmarteau;x\n\"bad\n"
	got, errs, err := Read(strings.NewReader(in), cols, 10)
	if err != nil {
		t.Fatal(err)
	}
	if len(got) != 1 || got[0].Name != "scie" || len(errs) != 3 {
		t.Fatalf("got %+v errs %+v", got, errs)
	}
	if errs[0].Line != 3 || errs[0].Column != "name" || errs[1].Column != "qty" {
		t.Fatalf("errors %+v", errs)
	}
}

func TestReadHeaderAndLimits(t *testing.T) {
	if _, errs, _ := Read(strings.NewReader("qty\n1\n"), cols, 10); len(errs) != 1 || errs[0].Message != "missing column" {
		t.Fatalf("missing column: %+v", errs)
	}
	if _, _, err := Read(strings.NewReader("name\na\nb\n"), cols, 1); !errors.Is(err, ErrTooManyRows) {
		t.Fatalf("limit: %v", err)
	}
	if _, _, err := Read(strings.NewReader(""), cols, 1); err == nil {
		t.Fatal("empty input must fail")
	}
}

func TestReadRows(t *testing.T) {
	rows, errs, err := ReadRows(strings.NewReader("name\n\nscie\n"), cols, 10)
	if err != nil || len(errs) != 0 || len(rows) != 1 || rows[0].Line != 3 {
		t.Fatalf("rows %+v errs %+v err %v", rows, errs, err)
	}
}

func TestUnknownColumns(t *testing.T) {
	_, errs, err := Read(strings.NewReader("name,colour,export_only\nscie,red,x\n"), cols, 10)
	if err != nil || len(errs) != 1 || errs[0].Column != "colour" || errs[0].Message != "unknown column" {
		t.Fatalf("errs %+v err %v", errs, err)
	}
	if rows, errs, _ := Read(strings.NewReader("name,export_only,\nscie,x,\n"), cols, 10); len(errs) != 0 || len(rows) != 1 {
		t.Fatalf("export-only and empty header columns must be accepted: %+v", errs)
	}
}

package csvx

import (
	"bytes"
	"encoding/csv"
	"errors"
	"strings"
	"testing"
)

func export(t *testing.T, names ...string) string {
	t.Helper()
	rows := make([]row, len(names))
	for i, n := range names {
		rows[i].Name = n
	}
	var buf bytes.Buffer
	if err := Write(&buf, cols, rows); err != nil {
		t.Fatal(err)
	}
	return buf.String()
}

// TestFormulasNeutralisedForEverySeparator reads exports as a spreadsheet set to another separator.
func TestFormulasNeutralisedForEverySeparator(t *testing.T) {
	names := []string{"=1+1", "Audit;=1+1;", "a\t+1", "a,-1", "a\n@x", "a; =1", `a;"=1+1"`, "a;b;=1", `";=1`}
	for _, name := range names {
		out := strings.TrimPrefix(export(t, name), bom)
		for _, sep := range ";,\t" {
			r := csv.NewReader(strings.NewReader(out))
			r.Comma, r.LazyQuotes, r.FieldsPerRecord = sep, true, -1
			recs, err := r.ReadAll()
			if err != nil {
				t.Fatalf("%q with %q: %v", name, sep, err)
			}
			for _, cell := range strings.FieldsFunc(out, func(c rune) bool { return c == sep || c == '\n' }) {
				recs = append(recs, []string{cell}) // spreadsheets that ignore the quotes
			}
			for _, rec := range recs {
				for _, cell := range rec {
					if c := strings.TrimLeft(cell, ` "`); c != "" && strings.ContainsRune("=+-@", rune(c[0])) {
						t.Errorf("%q with %q gives the formula %q in %q", name, sep, cell, out)
					}
				}
			}
		}
	}
}

func TestFormulasRoundTrip(t *testing.T) {
	names := []string{"=1+1", "'=1", "''=1", "Audit;=1+1;", "a,'-1", "a\n@x", `a;"=1"`, "+33 6 12", "O'Brien", "-", "a;';", `"`, "M3, - 4 vis"}
	got, errs, err := Read(strings.NewReader(export(t, names...)), cols, 100)
	if err != nil || len(errs) != 0 || len(got) != len(names) {
		t.Fatalf("read: %v %v %+v", err, errs, got)
	}
	for i, n := range names {
		if got[i].Name != n {
			t.Errorf("%q came back as %q", n, got[i].Name)
		}
	}
}

func TestErrorsAreLimited(t *testing.T) {
	invalid := func(n int) string { return "name,qty\n" + strings.Repeat("a,x\n", n) }
	if _, _, err := Read(strings.NewReader(invalid(11)), cols, 10); !errors.Is(err, ErrTooManyRows) {
		t.Errorf("invalid rows not counted: %v", err)
	}
	if _, errs, err := Read(strings.NewReader(invalid(maxErrors)), cols, 5000); err != nil || len(errs) != maxErrors {
		t.Errorf("full report: %d errors, %v", len(errs), err)
	}
	_, errs, err := Read(strings.NewReader(invalid(maxErrors+5)), cols, 5000)
	if err != nil || len(errs) != maxErrors+1 || !strings.Contains(errs[maxErrors].Message, "too many errors") {
		t.Errorf("cut report: %d errors, %v", len(errs), err)
	}
	if _, errs, _ := Read(strings.NewReader("name"+strings.Repeat(",z", 3000)), cols, 10); len(errs) != maxErrors+1 {
		t.Errorf("header errors: %d", len(errs))
	}
}

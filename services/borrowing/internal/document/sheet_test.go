package document

import (
	"bytes"
	"strings"
	"testing"
	"time"
)

func sample(n int) Sheet {
	lines := make([]Line, n)
	for i := range lines {
		lines[i] = Line{Name: "Perceuse à percussion " + strings.Repeat("très longue ", i%3*8), ShortCode: "A-0001"}
	}
	return Sheet{ID: "01JZ00000000000000000ABCDE", Site: "paris", BorrowerName: "Zoë Ångström", External: true,
		ProjectID: "01JZ00000000000000000PROJ1", Purpose: "Atelier robotique",
		CreatedAt: time.Date(2026, 12, 18, 9, 0, 0, 0, time.UTC), DueAt: time.Date(2026, 12, 20, 17, 0, 0, 0, time.UTC), Lines: lines}
}

func TestRenderSinglePage(t *testing.T) {
	out, err := Render(sample(3))
	if err != nil {
		t.Fatal(err)
	}
	if !bytes.HasPrefix(out.PDF, []byte("%PDF-")) || len(out.Fields) != 2 {
		t.Fatalf("pdf %d bytes, %d fields", len(out.PDF), len(out.Fields))
	}
	sig := out.Fields[0]
	if sig.Type != "SIGNATURE" || sig.Page != 1 || sig.X+sig.Width > 100 || sig.Y+sig.Height > 100 || sig.Width <= 0 {
		t.Fatalf("signature field %+v", sig)
	}
	again, _ := Render(sample(3))
	if !bytes.Equal(out.PDF, again.PDF) {
		t.Fatal("rendering is not deterministic")
	}
}

func TestRenderManyItemsSpillsToNextPages(t *testing.T) {
	out, err := Render(sample(100))
	if err != nil {
		t.Fatal(err)
	}
	if out.Fields[0].Page < 3 {
		t.Fatalf("signature on page %d for 100 items", out.Fields[0].Page)
	}
	for _, f := range out.Fields {
		if f.Y+f.Height > 100 {
			t.Fatalf("field outside page %+v", f)
		}
	}
}

func TestReference(t *testing.T) {
	if got := Reference("01JZ00000000000000000abcde"); got != "000ABCDE" {
		t.Fatalf("reference %q", got)
	}
	if got := Reference("abc"); got != "ABC" {
		t.Fatalf("short reference %q", got)
	}
}

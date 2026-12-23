package template

import (
	"bytes"
	"context"
	"errors"
	"os"
	"path/filepath"
	"strconv"
	"strings"
	"testing"

	"github.com/Atelier-Epita/intranet/pkg/signing"
	"github.com/Atelier-Epita/intranet/services/finance/internal/doc"
)

func renderer(t *testing.T) *Renderer {
	t.Helper()
	r, err := NewRenderer("typst")
	if err != nil {
		t.Fatal(err)
	}
	return r
}

const fields = "#signature-field() #date-field() #city-field()\n"

func bundle(main string) Bundle {
	return Bundle{mainFile: []byte("#import \"atelier.typ\": *\n" + main)}
}

// TestBuiltin prints the samples with the built-in template; TEMPLATE_OUT keeps the PDF files.
func TestBuiltin(t *testing.T) {
	r := renderer(t)
	for i, v := range Samples() {
		a, fs, err := r.RenderForSignature(t.Context(), Builtin(), v)
		if err != nil || !bytes.HasPrefix(a, []byte("%PDF-")) || len(fs) != 3 {
			t.Fatalf("sample %d: %v %v", i, fs, err)
		}
		for _, f := range fs {
			if f.Type == signing.FieldText && (f.Label == "" || f.FontSize != fieldFont) || f.Type == signing.FieldSignature && f.FontSize != 0 {
				t.Errorf("sample %d: field %+v", i, f)
			}
		}
		if b, err := r.Render(t.Context(), Builtin(), v); err != nil || !bytes.Equal(a, b) {
			t.Errorf("sample %d: not deterministic %v", i, err)
		}
		if dir := os.Getenv("TEMPLATE_OUT"); dir != "" {
			if err := os.WriteFile(filepath.Join(dir, strconv.Itoa(i)+".pdf"), a, 0o600); err != nil {
				t.Fatal(err)
			}
		}
	}
}

func TestRefused(t *testing.T) {
	r := renderer(t)
	t.Setenv("ATELIER_SECRET", "x")
	for name, tc := range map[string]struct{ main, want string }{
		"syntax":         {"#let", "main.typ:2"},
		"no signature":   {"#date-field() #city-field()", "signature-field once (found 0)"},
		"two dates":      {fields + "#date-field()", "date-field once (found 2)"},
		"outside":        {fields + "#place(dx: 30cm, signature-field())", "outside the page"},
		"unknown field":  {fields + "#metadata((type: \"X\")) <atelier-field>", "unknown signature field"},
		"broken field":   {"#metadata(1) <atelier-field>", "unreadable"},
		"absolute path":  {fields + "#read(\"/../../../../etc/passwd\")", "error"},
		"package":        {"#import \"@preview/cetz:0.3.0\"", "failed to download package"},
		"infinite loop":  {"#while true {}", "always true"},
		"memory":         {"#let s = \"0123456789\" * 1000000\n#let a = range(200).map(i => s + str(i))\n#a.len()", "too many resources"},
		"missing fields": {"Bonjour", "found 0"},
	} {
		_, _, err := r.RenderForSignature(t.Context(), bundle(tc.main), Samples()[0])
		var bad compileError
		if !errors.As(err, &bad) || !strings.Contains(bad.message, tc.want) {
			t.Errorf("%s: %v", name, err)
		}
	}
}

func TestRendererErrors(t *testing.T) {
	if _, err := NewRenderer("no-such-typst"); err == nil {
		t.Error("missing executable accepted")
	}
	r := renderer(t)
	ctx, cancel := context.WithCancel(t.Context())
	cancel()
	var bad compileError
	if _, err := r.Render(ctx, bundle(fields), Samples()[0]); err == nil || errors.As(err, &bad) {
		t.Errorf("cancelled: %v", err)
	}
	r.Bin = "/no/such/typst"
	if _, err := r.Render(t.Context(), bundle(fields), Samples()[0]); err == nil || errors.As(err, &bad) {
		t.Errorf("not started: %v", err)
	}
	if _, err := r.Render(t.Context(), Bundle{"../x": nil}, View{}); err == nil {
		t.Error("file written out of the folder")
	}
}

func TestViewOf(t *testing.T) {
	v := ViewOf(doc.Document{IBAN: "BE68539007547034", PaymentDays: 1, Buyer: doc.Party{Name: "A", Country: "FR"}})
	if v.Bank.RIB != "" || v.Bank.IBAN != "BE68 5390 0754 7034" || v.Payment.Delay != "1 jour" || v.IssueDate != "" ||
		len(v.Buyer.Address) != 1 || v.Buyer.Address[0] != "France" || v.Status != nil {
		t.Errorf("view %+v", v)
	}
	usual, full, least := Samples()[0], Samples()[1], Samples()[2]
	if l := usual.Lines[1]; l.Quantity != "2,5" || l.Discount != "Remise 10\u00a0%" || l.VATRate != "TVA 20\u00a0%" {
		t.Errorf("line %+v", l)
	}
	if l := usual.Lines[0]; l.Title != "Broderie logo personnalisé" || l.Details != "Prestation de service" {
		t.Errorf("description %+v", l)
	}
	if usual.Bank.RIB != "30006 00001 12345678901 89" || len(full.Totals.VAT) != 2 || least.Bank != nil || least.Payment.Delay != "À réception de la facture" {
		t.Errorf("samples %+v %+v %+v", usual.Bank, full.Totals, least)
	}
}

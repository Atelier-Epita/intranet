package envelope

import (
	"strings"
	"testing"

	"github.com/Atelier-Epita/intranet/pkg/problem"
)

func TestValidate(t *testing.T) {
	sig := []FieldInput{{Type: "SIGNATURE", Page: 1, X: 10, Y: 10, Width: 20, Height: 5}}
	cases := map[string]struct {
		mut   func(*CreateInput)
		field string
	}{
		"pattern owner": {func(in *CreateInput) { in.Owner = "atl:borrowing:*:sheet/*" }, "owner"},
		"bad parent":    {func(in *CreateInput) { in.Parents = []string{"x"} }, "parents"},
		"many parents":  {func(in *CreateInput) { in.Parents = make([]string, 5) }, "parents"},
		"kind":          {func(in *CreateInput) { in.Kind = " " }, "kind"},
		"title":         {func(in *CreateInput) { in.Title = strings.Repeat("a", 121) }, "title"},
		"language":      {func(in *CreateInput) { in.Language = "de" }, "language"},
		"redirect":      {func(in *CreateInput) { in.RedirectURL = "javascript:x" }, "redirect_url"},
		"not pdf":       {func(in *CreateInput) { in.Document = []byte("<html>") }, "document"},
		"too large":     {func(in *CreateInput) { in.Document = append([]byte("%PDF-"), make([]byte, 64)...) }, "document"},
		"no signer":     {func(in *CreateInput) { in.Signers = nil }, "signers"},
		"signer name":   {func(in *CreateInput) { in.Signers[0].Name = "" }, "signers.0.name"},
		"signer email":  {func(in *CreateInput) { in.Signers[0].Email = "nope" }, "signers.0.email"},
		"no fields":     {func(in *CreateInput) { in.Signers[0].Fields = nil }, "signers.0.fields"},
		"no signature": {func(in *CreateInput) {
			in.Signers[0].Fields = []FieldInput{{Type: "NAME", Page: 1, Width: 1, Height: 1}}
		}, "signers.0.fields"},
		"field type": {func(in *CreateInput) {
			in.Signers[0].Fields = append(in.Signers[0].Fields, FieldInput{Type: "X", Page: 1, Width: 1, Height: 1})
		}, "signers.0.fields.1"},
		"text without label": {func(in *CreateInput) {
			in.Signers[0].Fields = append(in.Signers[0].Fields, FieldInput{Type: "TEXT", Page: 1, Width: 1, Height: 1, Label: " "})
		}, "signers.0.fields.1"},
		"long label": {func(in *CreateInput) {
			in.Signers[0].Fields = append(in.Signers[0].Fields, FieldInput{Type: "TEXT", Page: 1, Width: 1, Height: 1, Label: strings.Repeat("a", 61)})
		}, "signers.0.fields.1"},
		"font size": {func(in *CreateInput) { in.Signers[0].Fields[0].FontSize = 7 }, "signers.0.fields.0"},
		"field overflows": {func(in *CreateInput) {
			in.Signers[0].Fields = []FieldInput{{Type: "SIGNATURE", Page: 1, X: 90, Width: 20, Height: 1}}
		}, "signers.0.fields.0"},
	}
	for name, tc := range cases {
		t.Run(name, func(t *testing.T) {
			in := input()
			in.Signers = []SignerInput{{Name: "A", Email: "a@b.c", Fields: append([]FieldInput{}, sig...)}}
			tc.mut(&in)
			_, err := in.Validate("borrowing", 32)
			if problem.From(err).Fields[tc.field] == "" {
				t.Fatalf("want %s error, got %v", tc.field, err)
			}
		})
	}
	in := input()
	in.Signers[0].Fields = append(in.Signers[0].Fields, FieldInput{Type: "TEXT", Page: 1, Width: 1, Height: 1, Label: "Ville", FontSize: 8})
	in.Parents = []string{"atl:settings:paris:site/paris"}
	if _, err := in.Validate("borrowing", 32); err != nil {
		t.Fatalf("valid input: %v", err)
	}
	in.Owner = "atl:borrowing:*:sheet/01J"
	if _, err := in.Validate("borrowing", 32); err != nil {
		t.Fatalf("organisation-wide owner: %v", err)
	}
	if (Envelope{Status: StatusCompleted}).Open() {
		t.Fatal("completed envelope open")
	}
}

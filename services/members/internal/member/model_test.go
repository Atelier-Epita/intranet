package member

import (
	"slices"
	"testing"

	"github.com/Atelier-Epita/intranet/pkg/authzclient"
)

func TestNormalize(t *testing.T) {
	if Fold("Élodie Œuvre") != "elodie oeuvre" {
		t.Fatal(Fold("Élodie Œuvre"))
	}
	for in, want := range map[string]string{
		"Jean Pierre": "jean-pierre", "D'Artagnan": "dartagnan", " -Zoé- ": "zoe", "Ñoño_x.y": "nono-x-y", "李": "",
	} {
		if got := EmailLocal(in); got != want {
			t.Fatalf("EmailLocal(%q) = %q, want %q", in, got, want)
		}
	}
	m := &Member{FirstName: "Hélène", LastName: "Garçon", DisplayName: "Hélène G", WorkspaceEmail: "helene.garcon@x.fr"}
	terms := searchTerms(m)
	for _, w := range []string{"helene", "garcon", "g", "helene.garcon"} {
		if !slices.Contains(terms, w) {
			t.Fatalf("missing %q in %v", w, terms)
		}
	}
	if got := searchTerms(&Member{}); got == nil || len(got) != 0 {
		t.Fatal("empty terms")
	}
	if shortID("ab-cd") != "abcd" || shortID("0123456789") != "01234567" {
		t.Fatal("shortID")
	}
}

func TestValidate(t *testing.T) {
	ok := Input{FirstName: "a", LastName: "b", PersonalEmail: "a@b.fr", Phone: "+33 6 00 00 00 00", BirthDate: "2000-01-01",
		Locale: "en", Poles: []string{"tech"}, SiteIDs: []string{"paris"}}
	if err := ok.Validate(); err != nil {
		t.Fatal(err)
	}
	bad := Input{PersonalEmail: "Name <a@b.fr>", Phone: "abc", BirthDate: "3000-01-01", Locale: "de",
		Poles: []string{"x"}, SiteIDs: []string{"Paris!"}}
	if err := bad.Validate(); err == nil {
		t.Fatal("invalid input accepted")
	}
	s := func(x string) *string { return &x }
	if err := (Patch{FirstName: s(" "), LastName: s(""), Poles: &[]string{"x"}, SiteIDs: &[]string{"-"}}).Validate(); err == nil {
		t.Fatal("invalid patch accepted")
	}
	for theme, valid := range map[string]bool{"light": true, "dark": true, "": false, "sepia": false} {
		if err := (Patch{Theme: &theme}).Validate(); (err == nil) != valid {
			t.Fatalf("theme %q: %v", theme, err)
		}
	}
	if (Patch{DisplayName: s("x")}).AdminOnly() || !(Patch{Poles: &[]string{}}).AdminOnly() {
		t.Fatal("AdminOnly")
	}
	if len(SiteParents([]string{"paris"})) != 1 || SiteParents(nil) == nil {
		t.Fatal("parents")
	}
	if ARN("x").String() != "atl:members:*:member/x" || Collection.String() != "atl:members:*:member/*" {
		t.Fatal(ARN("x").String())
	}
}

func TestFilter(t *testing.T) {
	f := Filter{Query: "a b c d e f g", Status: "s", Pole: "p", Site: "x", Scope: authzclient.Scope{Sites: []string{"x"}, IDs: []string{"i"}}}
	if d := f.bson(); len(d) != 6 {
		t.Fatalf("filter: %v", d)
	}
}

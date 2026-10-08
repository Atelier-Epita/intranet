package person

import (
	"testing"

	"github.com/Atelier-Epita/intranet/pkg/problem"
)

func TestInputValidate(t *testing.T) {
	ok := Input{FirstName: "Ada", LastName: "Lovelace", BirthDate: "1990-01-02", Email: "ada@example.org",
		Phone: "+33 6 00 00 00 00", DocumentType: "fr_id_card", SiteID: "paris", MemberID: "00000000-0000-4000-8000-000000000001"}
	if err := ok.Validate(); err != nil {
		t.Fatal(err)
	}
	bad := Input{FirstName: " ", BirthDate: "1800-01-01", Email: "Ada <ada@x.org>", Phone: "abc", DocumentType: "passport", SiteID: "Paris!", MemberID: "x"}
	err := bad.Validate()
	if err == nil {
		t.Fatal("invalid input accepted")
	}
	for _, f := range []string{"first_name", "last_name", "birth_date", "email", "phone", "document_type", "site_id", "member_id"} {
		if _, found := problem.From(err).Fields[f]; !found {
			t.Fatalf("missing %s in %v", f, problem.From(err).Fields)
		}
	}
	if (Input{FirstName: "A", LastName: "B", BirthDate: "2999-01-01", DocumentType: "other", SiteID: "paris"}).Validate() == nil {
		t.Fatal("future birth date accepted")
	}
}

func TestPatchValidate(t *testing.T) {
	empty, name, date, doc := "", "Grace", "2001-02-03", "epita_card"
	if err := (Patch{FirstName: &name, BirthDate: &date, DocumentType: &doc}).Validate(); err != nil {
		t.Fatal(err)
	}
	if (Patch{FirstName: &empty}).Validate() == nil || (Patch{LastName: &empty}).Validate() == nil {
		t.Fatal("empty names accepted")
	}
	bad := "nope"
	if (Patch{BirthDate: &bad}).Validate() == nil || (Patch{DocumentType: &bad}).Validate() == nil {
		t.Fatal("invalid patch accepted")
	}
}

func TestHelpers(t *testing.T) {
	if got := Pseudonym("01JABCDEFGHJKMNPQRSTVWXYZ0"); got != "Personne externe #vwxyz0" {
		t.Fatalf("pseudonym %q", got)
	}
	if c := channels("a@b.c", ""); len(c) != 1 || c[0] != "email" {
		t.Fatalf("channels %v", c)
	}
	if c := channels("", "+33100000000"); len(c) != 1 || c[0] != "phone" {
		t.Fatalf("channels %v", c)
	}
	if ARN("X").String() != "atl:borrowing:*:person/X" || len((Person{SiteIDs: []string{"paris"}}).Parents()) != 1 {
		t.Fatal("arn")
	}
	heic := append([]byte{0, 0, 0, 24}, []byte("ftypheic")...)
	cases := map[string][]byte{"image/heic": heic, "image/png": []byte("\x89PNG\r\n\x1a\n0000"), "": []byte("%PDF-1.4")}
	for want, data := range cases {
		if got, ok := SniffPhoto(data); got != want || ok != (want != "") {
			t.Fatalf("sniff %q: %q %v", want, got, ok)
		}
	}
}

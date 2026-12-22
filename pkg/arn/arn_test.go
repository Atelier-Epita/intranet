package arn

import "testing"

func TestParseRoundTrip(t *testing.T) {
	for _, s := range []string{
		"atl:inventory:paris:item/01JABC",
		"atl:inventory:paris:item/*",
		"atl:projects:*:project/01J/file/*",
		"atl:projects:*:project/01J/*",
		"atl:finance:strasbourg:account/x/statement/y",
	} {
		a, err := Parse(s)
		if err != nil {
			t.Fatalf("Parse(%q): %v", s, err)
		}
		if a.String() != s {
			t.Errorf("round trip %q -> %q", s, a.String())
		}
	}
}

func TestParseInvalid(t *testing.T) {
	for _, s := range []string{
		"", "arn:x:y:a/b", "atl:inventory:paris:item", "atl:Inv:paris:item/1",
		"atl:inventory:paris:item/*/file/1", "atl:inventory:paris:*", "atl:inventory:paris:item/a b", "atl:inventory:pa ris:item/1",
	} {
		if _, err := Parse(s); err == nil {
			t.Errorf("Parse(%q) accepted", s)
		}
	}
}

func TestMatches(t *testing.T) {
	r := New("projects", "paris", "project", "p1", "file", "f1")
	cases := map[string]bool{
		"atl:projects:paris:project/p1/file/f1":     true,
		"atl:projects:*:project/p1/*":               true,
		"atl:projects:*:project/*":                  true,
		"atl:projects:paris:project/p1/file/*":      true,
		"atl:projects:paris:project/p2/file/*":      false,
		"atl:projects:lyon:project/*":               false,
		"atl:inventory:paris:project/*":             false,
		"atl:projects:paris:project/p1":             false,
		"atl:projects:paris:project/p1/file/f1/x/y": false,
		"atl:projects:paris:project/p2/*":           false,
	}
	for s, want := range cases {
		p, err := Parse(s)
		if err != nil {
			t.Fatalf("%s: %v", s, err)
		}
		if got := p.Matches(r); got != want {
			t.Errorf("%s matches = %v, want %v", s, got, want)
		}
	}
}

func TestHelpers(t *testing.T) {
	a := New("inventory", "paris", "item", "*")
	if !a.IsPattern() || a.Leaf().Type != "item" {
		t.Fatal("pattern helpers")
	}
	if New("inventory", "paris", "item", "1").IsPattern() || (ARN{}).Leaf() != (Segment{}) {
		t.Fatal("concrete helpers")
	}
	if Site("paris").String() != "atl:settings:paris:site/paris" || Project("paris", "P1").String() != "atl:projects:paris:project/P1" {
		t.Fatal("parents")
	}
	if !ValidSlug("le-kb_2") || ValidSlug("Paris!") || ValidSlug("") {
		t.Fatal("slugs")
	}
	if !New("inventory", "*").IsPattern() {
		t.Fatal("site wildcard")
	}
}

func TestDescendantsIncludesSelf(t *testing.T) {
	p, _ := Parse("atl:projects:paris:project/p1/*")
	if !p.Matches(New("projects", "paris", "project", "p1")) {
		t.Fatal("descendant pattern must cover the resource itself")
	}
}

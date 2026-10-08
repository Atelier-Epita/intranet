package model

import "testing"

func TestHelpers(t *testing.T) {
	if !ValidType(TypeInvoice) || ValidType("factures") {
		t.Fatal("types")
	}
	if !ValidID("01J0ABC") || ValidID("a/b") || ValidID("") {
		t.Fatal("ids")
	}
	if (Document{Type: TypeItem, ID: "1"}).Key() != "item:1" {
		t.Fatal("key")
	}
	if Clip("  abcdef ", 3) != "abc…" || Clip("ab", 3) != "ab" {
		t.Fatal("clip")
	}
	if Join(" a ", "", "b") != "a · b" || len(Compact("", " ")) != 0 {
		t.Fatal("join")
	}
}

package catalog_test

import (
	"slices"
	"testing"

	"github.com/Atelier-Epita/intranet/pkg/catalog"
)

func TestMatch(t *testing.T) {
	if got := catalog.Match("*"); len(got) != len(catalog.All()) {
		t.Fatalf("* matches %d of %d", len(got), len(catalog.All()))
	}
	for name, want := range map[string]func(catalog.Permission) bool{
		"finance.*":         func(p catalog.Permission) bool { return p.Service() == "finance" },
		"finance.invoice.*": func(p catalog.Permission) bool { return p.ResourceType() == "finance_invoice" },
		"authz.role.read":   func(p catalog.Permission) bool { return p.Name == "authz.role.read" },
	} {
		got := catalog.Match(name)
		if len(got) == 0 {
			t.Errorf("%s matches nothing", name)
		}
		for _, p := range catalog.All() {
			if slices.Contains(got, p) != want(p) {
				t.Errorf("%s: %s", name, p.Name)
			}
			if slices.Contains(catalog.Covering(p.Name), name) != want(p) {
				t.Errorf("Covering(%s) and %s", p.Name, name)
			}
		}
	}
	for _, name := range []string{"", ".*", "nope.*", "fin*", "finance*", "*.invoice.*", "finance.*.read", "finance.invoice.read.*", "**", "nope.nope.nope"} {
		if got := catalog.Match(name); len(got) != 0 {
			t.Errorf("%q matches %d permissions", name, len(got))
		}
	}
}

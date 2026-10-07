package label

import (
	"strings"
	"testing"
)

func TestSVG(t *testing.T) {
	svg, err := SVG(Content{Code: "A-7K3QZ0MD", Name: "Perceuse <sans fil> Bosch professionnelle très longue désignation", Site: "paris",
		URL: "https://atelier-maker.fr/q/A-7K3QZ0MD"})
	if err != nil {
		t.Fatal(err)
	}
	s := string(svg)
	for _, want := range []string{"<svg", "A-7K3QZ0MD", "&lt;sans", "paris", "M0 0h1v1h-1z", "</svg>"} {
		if !strings.Contains(s, want) {
			t.Errorf("missing %q", want)
		}
	}
	if strings.Contains(s, "<sans") {
		t.Fatal("unescaped name")
	}
	if _, err := SVG(Content{URL: strings.Repeat("x", 5000)}); err == nil {
		t.Fatal("oversized QR payload accepted")
	}
}

func TestWrap(t *testing.T) {
	got := wrap("un deux trois quatre cinq six sept huit neuf dix", 10, 2)
	if len(got) != 2 || !strings.HasSuffix(got[1], "…") {
		t.Fatalf("%q", got)
	}
	if got := wrap("anticonstitutionnellement", 10, 3); len([]rune(got[0])) != 10 {
		t.Fatalf("%q", got)
	}
	if len(wrap("", 10, 3)) != 0 {
		t.Fatal("empty")
	}
}

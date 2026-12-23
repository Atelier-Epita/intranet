package production_test

import (
	"strings"
	"testing"

	"github.com/Atelier-Epita/intranet/services/projects/internal/production"
)

func TestNewCode(t *testing.T) {
	seen := map[string]bool{}
	for range 200 {
		c := production.NewCode()
		if !strings.HasPrefix(c, "P-") || len(c) != 10 || strings.ContainsAny(c[2:], "ILOU") || !production.IsCode(c) {
			t.Fatalf("code %q", c)
		}
		if production.NormalizeCode(c) != c {
			t.Fatalf("code %q is not canonical", c)
		}
		seen[c] = true
	}
	if len(seen) < 199 {
		t.Fatalf("only %d distinct codes out of 200", len(seen))
	}
}

func TestNormalizeCode(t *testing.T) {
	for _, c := range [][2]string{
		{"p-7k3qz0md", "P-7K3QZ0MD"}, {" P-7K3QZ0MD ", "P-7K3QZ0MD"}, {"P7K3QZ0MD", "P-7K3QZ0MD"},
		{"P-7K3QZOMD", "P-7K3QZ0MD"}, {"p-7k3qzlmd", "P-7K3QZ1MD"}, {"P-7K3QZIMD", "P-7K3QZ1MD"},
	} {
		if got := production.NormalizeCode(c[0]); got != c[1] {
			t.Errorf("NormalizeCode(%q) = %q, want %q", c[0], got, c[1])
		}
	}
}

func TestIsCode(t *testing.T) {
	for in, want := range map[string]bool{
		"P-7K3QZ0MD": true, "p-7k3qz0md": true, "P7K3QZ0MD": true, "": false, "P-": false, "P-7K3": false,
		"A-7K3QZ0MD": false, "7K3QZ0MD": false, "P-7K3QZ0MDX": false, "hello": false,
	} {
		if got := production.IsCode(in); got != want {
			t.Errorf("IsCode(%q) = %v, want %v", in, got, want)
		}
	}
}

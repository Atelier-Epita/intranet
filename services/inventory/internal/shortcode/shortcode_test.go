package shortcode

import (
	"strings"
	"testing"
)

func TestNew(t *testing.T) {
	for _, p := range []Prefix{Item, Location} {
		c := New(p)
		if len(c) != 10 || !strings.HasPrefix(c, string(p)+"-") || c == New(p) || Normalize(p, c) != c {
			t.Fatal(c)
		}
	}
}

func TestNormalize(t *testing.T) {
	for _, c := range []struct{ in, want string }{
		{"l-7k3qz0md", "L-7K3QZ0MD"},
		{"L7K3QZOMD", "L-7K3QZ0MD"},
		{" 7k3qz0md ", "L-7K3QZ0MD"},
		{"L-LI3QZ0MD", "L-113QZ0MD"},
		{"LK3QZ0MD", "L-1K3QZ0MD"},
		{"A-7K3QZ0MD", "L-A-7K3QZ0MD"},
	} {
		if got := Normalize(Location, c.in); got != c.want {
			t.Errorf("Normalize(%q) = %q, want %q", c.in, got, c.want)
		}
	}
}

package csvx

import "testing"

func TestPairs(t *testing.T) {
	m, err := ParsePairs(" b = 2 || a=1=1 ")
	if err != nil || len(m) != 2 || FormatPairs(m) != "a=1=1|b=2" {
		t.Fatalf("pairs %v %v", m, err)
	}
	for _, s := range []string{"a", "=1"} {
		if _, err := ParsePairs(s); err == nil {
			t.Errorf("%q accepted", s)
		}
	}
}

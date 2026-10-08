package stock

import "testing"

func TestFilament(t *testing.T) {
	for _, c := range []struct {
		mm, gpm float64
		unit    string
		want    float64
		ok      bool
	}{
		{1500, 0, "m", 1.5, true},
		{1000, 0, "g", 2.98, true},
		{1000, 3, "kg", 0.003, true},
		{1000, 0, "piece", 0, false},
	} {
		if got, ok := Filament(c.mm, c.unit, c.gpm); got != c.want || ok != c.ok {
			t.Errorf("%+v: %v %v", c, got, ok)
		}
	}
	if Round(1.23456789) != 1.234568 {
		t.Fatal("round")
	}
}

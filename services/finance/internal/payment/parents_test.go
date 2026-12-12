package payment

import "testing"

func TestParents(t *testing.T) {
	if n := len((Payment{SiteID: "paris", ProjectID: "p1"}).Parents()); n != 2 {
		t.Fatalf("parents %d", n)
	}
}

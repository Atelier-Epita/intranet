package quote

import "testing"

func TestTransitionsAndParents(t *testing.T) {
	q := Quote{Status: StatusSent, SiteID: "paris", ProjectID: "p1"}
	if len(q.Transitions()) == 0 || len(q.Parents()) != 2 {
		t.Fatalf("%v %v", q.Transitions(), q.Parents())
	}
}

package pagination

import "testing"

func TestParse(t *testing.T) {
	p, err := Parse("", "")
	if err != nil || p.Limit != DefaultLimit || p.After != nil {
		t.Fatalf("defaults: %+v %v", p, err)
	}
	p, err = Parse("1000", Cursor{ID: "a", Key: "k"}.Encode())
	if err != nil || p.Limit != MaxLimit || p.After.ID != "a" || p.After.Key != "k" {
		t.Fatalf("parse: %+v %v", p, err)
	}
	for _, bad := range [][2]string{{"0", ""}, {"x", ""}, {"", "%%%"}, {"", "e30"}} {
		if _, err := Parse(bad[0], bad[1]); err == nil {
			t.Errorf("Parse(%q, %q) accepted", bad[0], bad[1])
		}
	}
}

func TestNewPage(t *testing.T) {
	cur := func(s string) Cursor { return Cursor{ID: s} }
	p := NewPage([]string{"a", "b", "c"}, 2, cur)
	if len(p.Items) != 2 || p.NextCursor == "" {
		t.Fatalf("page: %+v", p)
	}
	c, _ := Decode(p.NextCursor)
	if c.ID != "b" {
		t.Fatalf("cursor = %+v", c)
	}
	last := NewPage[string](nil, 2, cur)
	if last.Items == nil || last.NextCursor != "" {
		t.Fatalf("last page: %+v", last)
	}
}

package pagination

import (
	"testing"
	"time"
)

func TestSortableParse(t *testing.T) {
	by := Sortable{"date": {Key: "created_at"}, "name": {Key: "name", Text: true}}
	if o, err := by.Parse("", &Cursor{ID: "a"}); o != nil || err != nil {
		t.Fatalf("ID order: %+v %v", o, err)
	}
	for _, v := range []any{nil, "Zoé", "", true, int64(-3), 1.5, time.UnixMilli(1700000000123)} {
		o, err := by.Parse("-date", nil)
		if err != nil || !o.Desc || o.Key != "created_at" {
			t.Fatalf("parse: %+v %v", o, err)
		}
		o.SetNext("id", v)
		c, err := Decode(o.Next.Encode())
		if err != nil {
			t.Fatal(err)
		}
		if next, err := by.Parse("-date", c); err != nil || next.Seek != v || next.After.ID != "id" {
			t.Errorf("%v: %+v %v", v, next, err)
		}
		for _, other := range []string{"", "date", "name"} {
			if _, err := by.Parse(other, c); err == nil {
				t.Errorf("cursor of -date accepted by %q", other)
			}
		}
	}
	for _, key := range []string{"", "x1", "nil", "i1.5", "tnow", "b?", "f?"} {
		if _, err := by.Parse("date", &Cursor{ID: "a", Sort: "date", Key: key}); err == nil {
			t.Errorf("cursor key %q accepted", key)
		}
	}
	for _, raw := range []string{"-", "secret", "--date"} {
		if _, err := by.Parse(raw, nil); err == nil {
			t.Errorf("sort %q accepted", raw)
		}
	}
}

package history

import (
	"context"
	"errors"
	"testing"
	"time"

	"github.com/Atelier-Epita/intranet/pkg/pagination"
)

func TestHistoryMerge(t *testing.T) {
	base := time.Date(2026, 1, 1, 0, 0, 0, 0, time.UTC)
	a := SourceFunc(func(context.Context, string) ([]Entry, error) {
		return []Entry{{ID: "a1", At: base}, {ID: "a2", At: base.Add(2 * time.Hour)}}, nil
	})
	b := SourceFunc(func(context.Context, string) ([]Entry, error) {
		return []Entry{{ID: "b1", At: base.Add(time.Hour)}, {ID: "b2", At: base.Add(time.Hour)}}, nil
	})
	s := &Service{Sources: []Source{a, b}}
	ctx := context.Background()
	page, err := s.History(ctx, "m", nil, 2)
	if err != nil || len(page) != 2 || page[0].ID != "a2" || page[1].ID != "b2" {
		t.Fatalf("first page: %v %+v", err, page)
	}
	cur := CursorOf(page[1])
	next, _ := s.History(ctx, "m", &cur, 10)
	if len(next) != 2 || next[0].ID != "b1" || next[1].ID != "a1" {
		t.Fatalf("next page: %+v", next)
	}
	if _, err := s.History(ctx, "m", &pagination.Cursor{ID: "x", Key: "bad"}, 1); err == nil {
		t.Fatal("bad cursor accepted")
	}
	failing := &Service{Sources: []Source{SourceFunc(func(context.Context, string) ([]Entry, error) {
		return nil, errors.New("down")
	})}}
	if _, err := failing.History(ctx, "m", nil, 1); err == nil {
		t.Fatal("source error ignored")
	}
}

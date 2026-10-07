// Package history merges the timeline of a member from several sources.
//
// Sources are pluggable: participation in projects and events will be added as
// new Source implementations fed by projections of those services' events.
package history

import (
	"cmp"
	"context"
	"slices"
	"time"

	"github.com/Atelier-Epita/intranet/pkg/pagination"
	"github.com/Atelier-Epita/intranet/pkg/problem"
)

// Entry is one timeline item. Data never holds other members' personal data.
type Entry struct {
	ID   string         `json:"id"`
	Kind string         `json:"kind"`
	At   time.Time      `json:"at"`
	Data map[string]any `json:"data,omitempty"`
}

// Source provides the entries of a member (a member has at most a few hundred entries).
type Source interface {
	Entries(ctx context.Context, memberID string) ([]Entry, error)
}

// SourceFunc adapts a function to Source.
type SourceFunc func(ctx context.Context, memberID string) ([]Entry, error)

// Entries implements Source.
func (f SourceFunc) Entries(ctx context.Context, memberID string) ([]Entry, error) {
	return f(ctx, memberID)
}

// Service merges sources.
type Service struct {
	Sources []Source
}

// CursorOf returns the pagination cursor of an entry.
func CursorOf(e Entry) pagination.Cursor {
	return pagination.Cursor{ID: e.ID, Key: e.At.UTC().Format(time.RFC3339Nano)}
}

// newer orders entries newest first, then by ID descending.
func newer(a, b Entry) int {
	if c := b.At.Compare(a.At); c != 0 {
		return c
	}
	return cmp.Compare(b.ID, a.ID)
}

// History returns up to limit entries, newest first, after the cursor.
func (s *Service) History(ctx context.Context, memberID string, after *pagination.Cursor, limit int) ([]Entry, error) {
	var all []Entry
	for _, src := range s.Sources {
		es, err := src.Entries(ctx, memberID)
		if err != nil {
			return nil, problem.Unavailable("history unavailable").Wrap(err)
		}
		all = append(all, es...)
	}
	slices.SortFunc(all, newer)
	if after != nil {
		at, err := time.Parse(time.RFC3339Nano, after.Key)
		if err != nil {
			return nil, problem.BadRequest("invalid_cursor", "cursor is malformed")
		}
		mark := Entry{ID: after.ID, At: at}
		i, _ := slices.BinarySearchFunc(all, mark, newer)
		for i < len(all) && newer(all[i], mark) <= 0 {
			i++
		}
		all = all[i:]
	}
	return all[:min(limit, len(all))], nil
}

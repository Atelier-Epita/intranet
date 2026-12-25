package store

import (
	"cmp"
	"context"
	"slices"

	"github.com/Atelier-Epita/intranet/pkg/audit"
)

// Own returns up to limit records of what a user did, by themselves or with their API keys, newest first
// before the given ID. Each query reads one index.
func (s *Store) Own(ctx context.Context, userID, before string, limit int) ([]audit.Record, error) {
	out, err := s.Query(ctx, Filter{ActorID: userID, Before: before}, limit)
	if err != nil {
		return nil, err
	}
	keys, err := s.Query(ctx, Filter{OwnerID: userID, Before: before}, limit)
	if err != nil {
		return nil, err
	}
	out = append(out, keys...)
	slices.SortFunc(out, func(a, b audit.Record) int { return cmp.Compare(b.ID, a.ID) })
	out = slices.CompactFunc(out, func(a, b audit.Record) bool { return a.ID == b.ID })
	return out[:min(limit, len(out))], nil
}

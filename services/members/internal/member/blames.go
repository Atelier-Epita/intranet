package member

import (
    "context"

    "github.com/Atelier-Epita/intranet/pkg/eventstore"
    "github.com/Atelier-Epita/intranet/pkg/problem"
)

const maxBlames = 9999

// AdjustBlames adjusts the counter by exactly one. Writes are event-sourced,
// audited and protected against concurrent modifications.
func (s *Service) AdjustBlames(ctx context.Context, id string, delta int) (View, error) {
    if delta != 1 && delta != -1 {
        return View{}, problem.Validation(map[string]string{"delta": "oneof"})
    }
    m, err := s.Load(ctx, id)
    if err != nil {
        return View{}, err
    }
    if m.ErasedAt != nil {
        return View{}, errErased
    }
    if m.DeletedAt != nil {
        return View{}, errDeleted
    }
    next := m.BlameCount + delta
    if next < 0 || next > maxBlames {
        return View{}, problem.Validation(map[string]string{"delta": "out_of_range"})
    }
    before := m.BlameCount
    m.BlameCount = next
    if err := s.save(ctx, &m, m.Version, "blame_adjust", eventstore.Change{
        Type: EventBlameChanged,
        Data: BlameChangedData{From: before, To: next, Delta: delta},
    }); err != nil {
        return View{}, err
    }
    return s.View(ctx, m, false)
}

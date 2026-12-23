package roles

import (
	"context"
	"net/http"

	"github.com/Atelier-Epita/intranet/pkg/problem"
	"github.com/Atelier-Epita/intranet/services/authz/internal/model"
	"github.com/Atelier-Epita/intranet/services/authz/internal/schema"
)

// maxRewrites bounds the attempts of RewriteEach on documents changed at the same time.
const maxRewrites = 10

// Rewrite returns the new grants, and whether they differ.
type Rewrite func([]model.Grant) ([]model.Grant, bool)

// RewriteEach saves every document changed by save, and returns how many it changed. find returns the
// documents left to rewrite; it is called again when another replica or a user changed one meanwhile.
func RewriteEach[T any](ctx context.Context, find func(context.Context) ([]T, error), save func(context.Context, T) (bool, error)) (int, error) {
	n := 0
	for attempt := 1; ; attempt++ {
		docs, err := find(ctx)
		if err != nil {
			return n, err
		}
		var conflict error
		for _, d := range docs {
			switch changed, err := save(ctx, d); {
			case err != nil && problem.From(err).Status == http.StatusConflict:
				conflict = err
			case err != nil:
				return n, err
			case changed:
				n++
			}
		}
		if conflict == nil || attempt == maxRewrites {
			return n, conflict
		}
	}
}

// RewriteGrants applies f to every role granting one of the permissions, which may have left the
// catalogue, and returns how many roles changed. Each role is saved with its audit record.
func (s *Service) RewriteGrants(ctx context.Context, permissions []string, f Rewrite) (int, error) {
	find := func(ctx context.Context) ([]model.Role, error) { return s.st.RolesGrantingAny(ctx, permissions) }
	return RewriteEach(ctx, find, func(ctx context.Context, r model.Role) (bool, error) {
		grants, changed := f(r.Grants)
		if !changed {
			return false, nil
		}
		before := schema.RoleTuples(r)
		r.Grants, r.UpdatedAt = grants, s.now.Now()
		if err := s.save(ctx, &r, "grants_replaced", "update"); err != nil {
			return false, err
		}
		add, del := schema.Diff(before, schema.RoleTuples(r))
		s.sync.Apply(ctx, add, del)
		return true, nil
	})
}

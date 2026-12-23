package apikeys

import (
	"context"

	"github.com/Atelier-Epita/intranet/services/authz/internal/model"
	"github.com/Atelier-Epita/intranet/services/authz/internal/roles"
	"github.com/Atelier-Epita/intranet/services/authz/internal/schema"
)

// RewriteGrants is roles.Service.RewriteGrants for the active API keys.
func (s *Service) RewriteGrants(ctx context.Context, permissions []string, f roles.Rewrite) (int, error) {
	find := func(ctx context.Context) ([]model.APIKey, error) { return s.st.KeysGrantingAny(ctx, permissions) }
	return roles.RewriteEach(ctx, find, func(ctx context.Context, k model.APIKey) (bool, error) {
		grants, changed := f(k.Grants)
		if !changed {
			return false, nil
		}
		before := schema.KeyTuples(k)
		k.Grants = grants
		if err := s.save(ctx, &k, "updated", "update"); err != nil {
			return false, err
		}
		add, del := schema.Diff(before, schema.KeyTuples(k))
		s.sync.Apply(ctx, add, del)
		return true, nil
	})
}

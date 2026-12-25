package production

import (
	"context"

	"github.com/Atelier-Epita/intranet/services/projects/internal/store"
)

// OfUser returns a page of the tasks assigned to a user, in any project.
func (s *Service) OfUser(ctx context.Context, userID, after string, limit int) ([]Task, error) {
	return store.Page[Task](ctx, s.Store.Tasks, append(store.By("assignee_id", userID), store.Unset("importing")), after, limit)
}

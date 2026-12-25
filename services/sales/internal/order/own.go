package order

import (
	"context"

	"github.com/Atelier-Epita/intranet/pkg/mongox"
	"github.com/Atelier-Epita/intranet/services/sales/internal/store"
)

// OfUser returns a page of the live orders created by a user, on any site.
func (s *Service) OfUser(ctx context.Context, userID, after string, limit int) ([]Order, error) {
	return store.Page[Order](ctx, s.Store.Orders, mongox.NotDeleted(store.By("created_by", userID)), after, limit)
}

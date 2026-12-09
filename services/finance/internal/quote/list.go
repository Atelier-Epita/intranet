package quote

import (
	"context"

	"go.mongodb.org/mongo-driver/v2/bson"

	"github.com/Atelier-Epita/intranet/pkg/authzclient"
	"github.com/Atelier-Epita/intranet/pkg/mongox"
	"github.com/Atelier-Epita/intranet/services/finance/internal/access"
	"github.com/Atelier-Epita/intranet/services/finance/internal/store"
)

// Filter narrows a list. Statuses are OR-ed; Query searches the number, subject and customer name.
type Filter struct {
	Scope    authzclient.Scope
	Site     string
	Project  string
	Customer string
	Order    string
	Statuses []string
	Query    string
}

// List returns a page of live quotes within the scope.
func (s *Service) List(ctx context.Context, f Filter, after string, limit int) ([]Quote, error) {
	d := mongox.NotDeleted(bson.D{})
	for _, kv := range [][2]string{{"site_id", f.Site}, {"project_id", f.Project}, {"customer_id", f.Customer}, {"order_id", f.Order}} {
		if kv[1] != "" {
			d = append(d, bson.E{Key: kv[0], Value: kv[1]})
		}
	}
	if len(f.Statuses) > 0 {
		d = append(d, bson.E{Key: "status", Value: bson.D{{Key: "$in", Value: f.Statuses}}})
	}
	and := bson.A{}
	if sc := access.ScopeFilter(f.Scope); sc != nil {
		and = append(and, sc)
	}
	if f.Query != "" {
		q, err := s.Store.SearchFilter(ctx, f.Query, s.Store.Customers, "customer_id")
		if err != nil {
			return nil, unavailable(err)
		}
		and = append(and, q)
	}
	if len(and) > 0 {
		d = append(d, bson.E{Key: "$and", Value: and})
	}
	out, err := store.Page[Quote](ctx, s.Store.Quotes, d, after, limit)
	if err != nil {
		return nil, unavailable(err)
	}
	return out, nil
}

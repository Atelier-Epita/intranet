package purchase

import (
	"context"

	"go.mongodb.org/mongo-driver/v2/bson"

	"github.com/Atelier-Epita/intranet/pkg/authzclient"
	"github.com/Atelier-Epita/intranet/pkg/mongox"
	"github.com/Atelier-Epita/intranet/services/finance/internal/access"
	"github.com/Atelier-Epita/intranet/services/finance/internal/store"
)

// Filter narrows a list; the requester always sees their own requests. Statuses are OR-ed;
// Query searches the title, the supplier invoice reference and the supplier name.
type Filter struct {
	Scope     authzclient.Scope
	UserID    string
	Mine      bool
	Site      string
	Project   string
	Statuses  []string
	Budget    string
	Requester string
	Query     string
}

// List returns a page of purchases.
func (s *Service) List(ctx context.Context, f Filter, after string, limit int) ([]Purchase, error) {
	d := mongox.NotDeleted(bson.D{})
	for _, kv := range [][2]string{{"site_id", f.Site}, {"project_id", f.Project}, {"budget_id", f.Budget}, {"requested_by", f.Requester}} {
		if kv[1] != "" {
			d = append(d, bson.E{Key: kv[0], Value: kv[1]})
		}
	}
	if len(f.Statuses) > 0 {
		d = append(d, bson.E{Key: "status", Value: bson.D{{Key: "$in", Value: f.Statuses}}})
	}
	and := bson.A{}
	if f.Mine {
		d = append(d, bson.E{Key: "requested_by", Value: f.UserID})
	} else {
		var own []bson.D
		if f.UserID != "" {
			own = append(own, bson.D{{Key: "requested_by", Value: f.UserID}})
		}
		if sc := access.ScopeFilter(f.Scope, own...); sc != nil {
			and = append(and, sc)
		}
	}
	if f.Query != "" {
		q, err := s.Store.SearchFilter(ctx, f.Query, s.Store.Suppliers, "supplier_id")
		if err != nil {
			return nil, unavailable(err)
		}
		and = append(and, q)
	}
	if len(and) > 0 {
		d = append(d, bson.E{Key: "$and", Value: and})
	}
	out, err := store.Page[Purchase](ctx, s.Store.Purchases, d, after, limit)
	if err != nil {
		return nil, unavailable(err)
	}
	return out, nil
}

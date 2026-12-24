package member

import (
	"context"
	"regexp"

	"go.mongodb.org/mongo-driver/v2/bson"
	"go.mongodb.org/mongo-driver/v2/mongo/options"

	"github.com/Atelier-Epita/intranet/pkg/authzclient"
	"github.com/Atelier-Epita/intranet/pkg/mongox"
	"github.com/Atelier-Epita/intranet/pkg/pagination"
	"github.com/Atelier-Epita/intranet/pkg/problem"
)

// Sorts are the sort orders of the member list.
var Sorts = pagination.Sortable{
	"email":  {Key: "workspace_email"},
	"name":   {Key: "display_name", Text: true},
	"status": {Key: "status"},
}

// Filter narrows a member list. Scope restricts results to what the caller may read.
type Filter struct {
	Order          *pagination.Order
	Query          string
	Status         string
	Pole           string
	Site           string
	IncludeDeleted bool
	Scope          authzclient.Scope
}

func (f Filter) bson() bson.D {
	d := bson.D{}
	if !f.IncludeDeleted {
		d = mongox.NotDeleted(d)
	}
	if f.Status != "" {
		d = append(d, bson.E{Key: "status", Value: f.Status})
	}
	if f.Pole != "" {
		d = append(d, bson.E{Key: "poles", Value: f.Pole})
	}
	if f.Site != "" {
		d = append(d, bson.E{Key: "site_ids", Value: f.Site})
	}
	if toks := Tokens(f.Query); len(toks) > 0 {
		res := bson.A{}
		for _, t := range toks[:min(len(toks), 5)] {
			res = append(res, bson.Regex{Pattern: "^" + regexp.QuoteMeta(t)})
		}
		d = append(d, bson.E{Key: "search_terms", Value: bson.D{{Key: "$all", Value: res}}})
	}
	if !f.Scope.All {
		or := bson.A{}
		if len(f.Scope.Sites) > 0 {
			or = append(or, bson.D{{Key: "site_ids", Value: bson.D{{Key: "$in", Value: f.Scope.Sites}}}})
		}
		if len(f.Scope.IDs) > 0 {
			or = append(or, bson.D{{Key: "_id", Value: bson.D{{Key: "$in", Value: f.Scope.IDs}}}})
		}
		if len(or) == 0 {
			or = append(or, bson.D{{Key: "_id", Value: bson.D{{Key: "$in", Value: bson.A{}}}}})
		}
		d = append(d, bson.E{Key: "$or", Value: or})
	}
	return d
}

// List returns up to limit members after the given ID (ascending).
func (s *Service) List(ctx context.Context, f Filter, after string, limit int) ([]View, error) {
	ms, err := mongox.PageBy[Member](ctx, s.Store.Members, f.bson(), f.Order, after, limit)
	if err != nil {
		return nil, unavailable(err)
	}
	out := make([]View, 0, len(ms))
	for _, m := range ms {
		out = append(out, ViewOf(m))
	}
	return out, nil
}

// Each calls fn for every matching member with private fields (exports: check members.member.export).
func (s *Service) Each(ctx context.Context, f Filter, fn func(View) error) error {
	cur, err := s.Store.Members.Find(ctx, f.bson(), options.Find().SetSort(bson.D{{Key: "_id", Value: 1}}))
	if err != nil {
		return unavailable(err)
	}
	defer func() { _ = cur.Close(ctx) }()
	for cur.Next(ctx) {
		var m Member
		if err := cur.Decode(&m); err != nil {
			return problem.Internal(err)
		}
		v, err := s.PrivateView(ctx, m) //nolint:forbidigo // exports, see Each
		if err != nil {
			return err
		}
		if err := fn(v); err != nil {
			return err
		}
	}
	return cur.Err()
}

package item

import (
	"context"
	"regexp"

	"go.mongodb.org/mongo-driver/v2/bson"
	"go.mongodb.org/mongo-driver/v2/mongo/options"

	"github.com/Atelier-Epita/intranet/pkg/authzclient"
	"github.com/Atelier-Epita/intranet/pkg/mongox"
	"github.com/Atelier-Epita/intranet/pkg/problem"
	"github.com/Atelier-Epita/intranet/services/inventory/internal/store"
	"github.com/Atelier-Epita/intranet/services/inventory/internal/text"
)

// Filter narrows an item list. Scope restricts results to what the caller may read.
type Filter struct {
	Sort           string
	Query          string
	Site           string
	Location       string // subtree of this location
	Kinds          []string
	Status         string
	Category       string
	Tag            string
	Project        string
	LowStock       bool
	IncludeDeleted bool
	Scope          authzclient.Scope
}

// ScopeFilter translates an authz lookup scope into a Mongo condition (nil when unrestricted).
func ScopeFilter(s authzclient.Scope, siteField, projectField, idField string) bson.E {
	if s.All {
		return bson.E{}
	}
	in := func(v []string) bson.D { return bson.D{{Key: "$in", Value: append([]string{}, v...)}} }
	or := bson.A{bson.D{{Key: idField, Value: in(s.IDs)}}}
	if len(s.Sites) > 0 {
		or = append(or, bson.D{{Key: siteField, Value: in(s.Sites)}})
	}
	if len(s.Projects) > 0 && projectField != "" {
		or = append(or, bson.D{{Key: projectField, Value: in(s.Projects)}})
	}
	return bson.E{Key: "$or", Value: or}
}

// Bson returns the Mongo filter of f.
func (s *Service) Bson(ctx context.Context, f Filter) (bson.D, error) {
	d := bson.D{}
	if !f.IncludeDeleted {
		d = mongox.NotDeleted(d)
	}
	eq := func(key, v string) {
		if v != "" {
			d = append(d, bson.E{Key: key, Value: v})
		}
	}
	eq("site_id", f.Site)
	eq("status", f.Status)
	eq("category", f.Category)
	eq("project_id", f.Project)
	if f.Tag != "" {
		if t := normTags([]string{f.Tag}); len(t) == 1 {
			eq("tags", t[0])
		}
	}
	switch len(f.Kinds) {
	case 0:
	case 1:
		eq("kind", f.Kinds[0])
	default:
		d = append(d, bson.E{Key: "kind", Value: bson.D{{Key: "$in", Value: f.Kinds}}})
	}
	if f.LowStock {
		d = append(d, bson.E{Key: "low_stock", Value: true})
	}
	if f.Location != "" {
		l, err := s.Locations.Get(ctx, f.Location)
		if err != nil {
			return nil, err
		}
		d = append(d, bson.E{Key: "location_path", Value: bson.Regex{Pattern: "^" + regexp.QuoteMeta(l.Path)}})
	}
	if m := text.Match(f.Query); m != nil {
		d = append(d, bson.E{Key: "search_terms", Value: m})
	}
	if e := ScopeFilter(f.Scope, "site_id", "project_id", "_id"); e.Key != "" {
		d = append(d, e)
	}
	return d, nil
}

// List returns up to limit items after the given ID (ascending).
func (s *Service) List(ctx context.Context, f Filter, after string, limit int) ([]Item, error) {
	d, err := s.Bson(ctx, f)
	if err != nil {
		return nil, err
	}
	out, err := store.Page[Item](ctx, s.Store.Items, d, after, limit)
	if err != nil {
		return nil, unavailable(err)
	}
	return out, nil
}

// Each calls fn for every matching item, ascending ID (exports).
func (s *Service) Each(ctx context.Context, f Filter, fn func(Item) error) error {
	d, err := s.Bson(ctx, f)
	if err != nil {
		return err
	}
	cur, err := s.Store.Items.Find(ctx, d, options.Find().SetSort(bson.D{{Key: "_id", Value: 1}}))
	if err != nil {
		return unavailable(err)
	}
	defer func() { _ = cur.Close(ctx) }()
	for cur.Next(ctx) {
		var it Item
		if err := cur.Decode(&it); err != nil {
			return unavailable(err)
		}
		if err := fn(it); err != nil {
			return err
		}
	}
	return cur.Err()
}

// ByCode returns the live item with a short code.
func (s *Service) ByCode(ctx context.Context, code string) (Item, error) {
	it, found, err := store.FindOne[Item](ctx, s.Store.Items, bson.D{{Key: "short_code", Value: NormalizeCode(code)}})
	switch {
	case err != nil:
		return it, unavailable(err)
	case !found || it.DeletedAt != nil:
		return it, problem.NotFound("item_not_found", "no item with this code")
	}
	return it, nil
}

package item

import (
	"context"
	"regexp"
	"strings"

	"go.mongodb.org/mongo-driver/v2/bson"

	"github.com/Atelier-Epita/intranet/pkg/authzclient"
	"github.com/Atelier-Epita/intranet/pkg/mongox"
	"github.com/Atelier-Epita/intranet/pkg/pagination"
	"github.com/Atelier-Epita/intranet/pkg/problem"
	"github.com/Atelier-Epita/intranet/pkg/text"
	"github.com/Atelier-Epita/intranet/services/inventory/internal/store"
)

// Sorts are the sort orders of the item list, besides RecentUsage.
var Sorts = pagination.Sortable{
	"code":     {Key: "short_code"},
	"kind":     {Key: "kind"},
	"name":     {Key: "name", Text: true},
	"quantity": {Key: "quantity"},
	"site":     {Key: "site_id"},
	"status":   {Key: "status"},
	"updated":  {Key: "updated_at"},
}

// Filter narrows an item list. Scope restricts results to what the caller may read.
type Filter struct {
	Order          *pagination.Order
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

// Bson returns the Mongo filter of f.
func (s *Service) Bson(ctx context.Context, f Filter) (bson.D, error) {
	d := store.Where("site_id", f.Site, "status", f.Status, "category", f.Category, "project_id", f.Project,
		"tags", strings.Join(normTags([]string{f.Tag}), ""))
	if !f.IncludeDeleted {
		d = mongox.NotDeleted(d)
	}
	if len(f.Kinds) > 0 {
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
	return store.InScope(d, f.Scope, "site_id", "project_id", "_id"), nil
}

// List returns up to limit items after the given ID (ascending).
func (s *Service) List(ctx context.Context, f Filter, after string, limit int) ([]Item, error) {
	d, err := s.Bson(ctx, f)
	if err != nil {
		return nil, err
	}
	out, err := mongox.PageBy[Item](ctx, s.Store.Items, d, f.Order, after, limit)
	return out, unavailable(err)
}

// Each calls fn for every matching item, ascending ID (exports).
func (s *Service) Each(ctx context.Context, f Filter, fn func(Item) error) error {
	d, err := s.Bson(ctx, f)
	if err != nil {
		return err
	}
	return store.Each(ctx, s.Store.Items, d, bson.D{{Key: "_id", Value: 1}}, unavailable, fn)
}

var errNoCode = problem.NotFound("item_not_found", "no item with this code")

// ByCode returns the live item with a short code.
func (s *Service) ByCode(ctx context.Context, code string) (Item, error) {
	it, err := store.Load[Item](ctx, s.Store.Items, bson.D{{Key: "short_code", Value: NormalizeCode(code)}}, errNoCode, unavailable)
	if err == nil && it.DeletedAt != nil {
		return it, errNoCode
	}
	return it, err
}

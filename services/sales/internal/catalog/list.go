package catalog

import (
	"context"
	"maps"
	"slices"
	"strconv"

	"go.mongodb.org/mongo-driver/v2/bson"
	"go.mongodb.org/mongo-driver/v2/mongo/options"

	"github.com/Atelier-Epita/intranet/pkg/pagination"
	"github.com/Atelier-Epita/intranet/pkg/problem"
	"github.com/Atelier-Epita/intranet/pkg/text"
	"github.com/Atelier-Epita/intranet/services/sales/internal/store"
)

// NoCategory is the category filter of the products without a category.
const NoCategory = "none"

// ProductSorts are the sort orders of the product list, instead of the default one.
var ProductSorts = pagination.Sortable{
	"kind":   {Key: "kind"},
	"name":   {Key: "name", Text: true},
	"status": {Key: "active"},
}

// ProductFilter narrows a product list.
type ProductFilter struct {
	Order *pagination.Order
	Query string
	// CategoryID is a category or NoCategory; Descendants adds the products of its subcategories.
	CategoryID  string
	Descendants bool
	Kind        string
	// Active filters on the active flag when set.
	Active  *bool
	Deleted bool
}

// ByPosition reports whether the list is the content of one category, sorted by position then ID
// instead of ID.
func (f ProductFilter) ByPosition() bool {
	return f.Order == nil && f.CategoryID != "" && (!f.Descendants || f.CategoryID == NoCategory)
}

// Cursor returns the cursor of p in the list.
func (f ProductFilter) Cursor(p Product) pagination.Cursor {
	c := pagination.Cursor{ID: p.ID}
	if f.ByPosition() {
		c.Key = strconv.Itoa(p.Position)
	}
	return c
}

// ListProducts returns a page of products after a cursor (nil for the first page).
func (s *Service) ListProducts(ctx context.Context, f ProductFilter, after *pagination.Cursor, limit int) ([]Product, error) {
	ps, err := s.listProducts(ctx, f, after, limit)
	if err == nil {
		err = s.repriceAll(ctx, ps)
	}
	return ps, err
}

func (s *Service) listProducts(ctx context.Context, f ProductFilter, after *pagination.Cursor, limit int) ([]Product, error) {
	d := append(store.Deleted(f.Deleted), store.Where("kind", f.Kind)...)
	if f.Active != nil {
		d = append(d, bson.E{Key: "active", Value: *f.Active})
	}
	if m := text.Match(f.Query); m != nil {
		d = append(d, bson.E{Key: "search_terms", Value: m})
	}
	if f.ByPosition() {
		var category any = f.CategoryID
		if f.CategoryID == NoCategory {
			category = nil // the field is missing
		}
		return s.byPosition(ctx, append(d, bson.E{Key: "category_id", Value: category}), after, limit)
	}
	switch {
	case f.CategoryID == "":
	case f.CategoryID == NoCategory:
		d = append(d, bson.E{Key: "category_id", Value: nil}) // the field is missing
	case !f.Descendants:
		d = append(d, bson.E{Key: "category_id", Value: f.CategoryID})
	default:
		t, err := s.Tree(ctx)
		if err != nil {
			return nil, err
		}
		d = append(d, bson.E{Key: "category_id", Value: store.In(slices.Collect(maps.Keys(t.Subtree(f.CategoryID))))})
	}
	id := ""
	if after != nil {
		id = after.ID
	}
	return store.PageBy[Product](ctx, s.Store.Products, d, f.Order, id, limit)
}

// byPosition pages in (position, ID) order. The products stored before positions existed have none
// and count as 0, which a sort on the field would not do: position 0 is read apart, by ID.
func (s *Service) byPosition(ctx context.Context, filter bson.D, after *pagination.Cursor, limit int) ([]Product, error) {
	position, id := 0, ""
	if after != nil {
		n, err := strconv.Atoi(after.Key)
		if err != nil || n < 0 {
			return nil, problem.BadRequest("invalid_cursor", "cursor is malformed")
		}
		position, id = n, after.ID
	}
	out := []Product{}
	rest := store.By("position", store.By("$gt", position))
	if position == 0 {
		var err error
		zero := append(slices.Clone(filter), bson.E{Key: "position", Value: store.By("$in", bson.A{nil, 0})})
		if out, err = store.Page[Product](ctx, s.Store.Products, zero, id, limit); err != nil || len(out) >= limit {
			return out, err
		}
	} else {
		rest = store.By("$or", bson.A{rest, bson.D{{Key: "position", Value: position}, {Key: "_id", Value: store.By("$gt", id)}}})
	}
	more, err := store.Find[Product](ctx, s.Store.Products, append(slices.Clone(filter), rest...),
		options.Find().SetSort(bson.D{{Key: "position", Value: 1}, {Key: "_id", Value: 1}}).SetLimit(int64(limit-len(out))))
	return append(out, more...), err
}

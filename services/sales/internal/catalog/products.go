package catalog

import (
	"context"
	"fmt"

	"go.mongodb.org/mongo-driver/v2/bson"

	"github.com/Atelier-Epita/intranet/pkg/ids"
	"github.com/Atelier-Epita/intranet/pkg/principal"
	"github.com/Atelier-Epita/intranet/pkg/problem"
	"github.com/Atelier-Epita/intranet/services/sales/internal/store"
	"github.com/Atelier-Epita/intranet/services/sales/internal/text"
)

// validate checks p entirely: fields, category schema and bundle components.
func (s *Service) validate(ctx context.Context, p Product) error {
	f := map[string]string{}
	validateFields(p, f)
	schema, err := s.categoryOf(ctx, p.CategoryID)
	if err != nil {
		return err
	}
	validateWithSchema(p, schema, f)
	if len(f) == 0 {
		if err := s.checkComponents(ctx, p, f); err != nil {
			return err
		}
	}
	if len(f) > 0 {
		return problem.Validation(f)
	}
	return nil
}

// checkComponents requires bundle components to be live non-bundle products (no nesting),
// with an existing variant when one is named, and refuses to turn a component into a bundle.
func (s *Service) checkComponents(ctx context.Context, p Product, f map[string]string) error {
	if p.IsBundle() {
		used, err := s.Store.Products.CountDocuments(ctx, bson.D{{Key: "deleted_at", Value: nil}, {Key: "components.product_id", Value: p.ID}})
		if err != nil {
			return unavailable(err)
		}
		if used > 0 {
			f["components"] = "used_in_bundle"
			return nil
		}
	}
	for i, c := range p.Components {
		at := fmt.Sprintf("components[%d].", i)
		cp, err := s.LoadProduct(ctx, c.ProductID)
		switch {
		case problem.From(err).Status == 404:
			f[at+"product_id"] = "not_found"
			continue
		case err != nil:
			return err
		case cp.IsBundle():
			f[at+"product_id"] = "nested_bundle"
		}
		if _, ok := cp.Variant(c.VariantSKU); c.VariantSKU != "" && !ok {
			f[at+"variant_sku"] = "not_found"
		}
	}
	return nil
}

func (s *Service) putProduct(ctx context.Context, p Product, action string) error {
	p.UpdatedAt = s.now()
	terms := []string{p.Name, p.SKU, p.SupplierRef}
	for _, v := range p.Variants {
		terms = append(terms, v.SKU)
	}
	p.SearchTerms = text.Terms(terms...)
	return s.save(ctx, write{coll: s.Store.Products, typ: TypeProduct, id: p.ID, version: p.Version, doc: p, action: action})
}

// CreateProduct validates and stores a new product.
func (s *Service) CreateProduct(ctx context.Context, in ProductInput) (Product, error) {
	p := Product{ID: ids.New(), Version: 1, CreatedBy: principal.FromContext(ctx).ID, CreatedAt: s.now()}
	p.apply(normalizeProduct(in))
	if err := s.validate(ctx, p); err != nil {
		return Product{}, err
	}
	p.SKUKeys = p.skuKeys()
	return p, s.putProduct(ctx, p, actionCreate)
}

// LoadProduct returns a live product.
func (s *Service) LoadProduct(ctx context.Context, id string) (Product, error) {
	return load[Product](ctx, s.Store.Products, TypeProduct, id, false)
}

// LoadDeletedProduct returns a soft-deleted product.
func (s *Service) LoadDeletedProduct(ctx context.Context, id string) (Product, error) {
	p, err := load[Product](ctx, s.Store.Products, TypeProduct, id, true)
	if err == nil && p.DeletedAt == nil {
		err = notFound(TypeProduct)
	}
	return p, err
}

// UpdateProduct replaces the editable fields of p.
func (s *Service) UpdateProduct(ctx context.Context, p Product, in ProductInput) (Product, error) {
	p.apply(normalizeProduct(in))
	if err := s.validate(ctx, p); err != nil {
		return p, err
	}
	p.SKUKeys = p.skuKeys()
	p.Version++
	return p, s.putProduct(ctx, p, actionUpdate)
}

// DeleteProduct soft-deletes p (its SKUs are released). Products used by a live bundle cannot
// be deleted.
func (s *Service) DeleteProduct(ctx context.Context, p Product) error {
	n, err := s.Store.Products.CountDocuments(ctx, bson.D{{Key: "deleted_at", Value: nil}, {Key: "components.product_id", Value: p.ID}})
	switch {
	case err != nil:
		return unavailable(err)
	case n > 0:
		return problem.Conflict("product_in_bundle", fmt.Sprintf("%d bundle(s) still contain this product", n))
	}
	now := s.now()
	purge := now.Add(s.PurgeDelay)
	p.DeletedAt, p.PurgeAt, p.SKUKeys = &now, &purge, nil
	p.Version++
	return s.putProduct(ctx, p, actionDelete)
}

// RestoreProduct brings back a soft-deleted product; it fails when its SKUs were reused or it
// is no longer valid (e.g. its category was deleted).
func (s *Service) RestoreProduct(ctx context.Context, p Product) (Product, error) {
	p.DeletedAt, p.PurgeAt = nil, nil
	if err := s.validate(ctx, p); err != nil {
		return p, err
	}
	p.SKUKeys = p.skuKeys()
	p.Version++
	return p, s.putProduct(ctx, p, actionRestore)
}

// ProductFilter narrows a product list.
type ProductFilter struct {
	Query      string
	CategoryID string
	Kind       string
	// Active filters on the active flag when set.
	Active  *bool
	Deleted bool
}

// ListProducts returns a page of products.
func (s *Service) ListProducts(ctx context.Context, f ProductFilter, after string, limit int) ([]Product, error) {
	d := deletedFilter(f.Deleted)
	if f.CategoryID != "" {
		d = append(d, bson.E{Key: "category_id", Value: f.CategoryID})
	}
	if f.Kind != "" {
		d = append(d, bson.E{Key: "kind", Value: f.Kind})
	}
	if f.Active != nil {
		d = append(d, bson.E{Key: "active", Value: *f.Active})
	}
	if m := text.Match(f.Query); m != nil {
		d = append(d, bson.E{Key: "search_terms", Value: m})
	}
	ps, err := store.Page[Product](ctx, s.Store.Products, d, after, limit)
	if err != nil {
		return nil, unavailable(err)
	}
	return ps, nil
}

// FindProductBySKU returns the live product owning sku (its own SKU or a variant SKU).
func (s *Service) FindProductBySKU(ctx context.Context, sku string) (Product, bool, error) {
	p, found, err := store.Get[Product](ctx, s.Store.Products, bson.D{{Key: "sku_keys", Value: sku}})
	if err != nil {
		return p, false, unavailable(err)
	}
	return p, found, nil
}

// CheckInput validates in as the new content of the product id (empty for a new product)
// without writing anything (used by imports in dry-run mode).
func (s *Service) CheckInput(ctx context.Context, id string, in ProductInput) error {
	p := Product{ID: id}
	if id == "" {
		p.ID = ids.New()
	}
	p.apply(normalizeProduct(in))
	return s.validate(ctx, p)
}

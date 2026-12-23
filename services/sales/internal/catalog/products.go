package catalog

import (
	"cmp"
	"context"
	"fmt"

	"go.mongodb.org/mongo-driver/v2/bson"
	"go.mongodb.org/mongo-driver/v2/mongo/options"

	"github.com/Atelier-Epita/intranet/pkg/ids"
	"github.com/Atelier-Epita/intranet/pkg/mongox"
	"github.com/Atelier-Epita/intranet/pkg/principal"
	"github.com/Atelier-Epita/intranet/pkg/problem"
	"github.com/Atelier-Epita/intranet/pkg/text"
	"github.com/Atelier-Epita/intranet/services/sales/internal/store"
)

// validate checks p entirely: fields, category schema and bundle components.
func (s *Service) validate(ctx context.Context, p Product) error {
	f := map[string]string{}
	validateFields(p, f)
	var t Tree
	if p.CategoryID != "" || len(p.OptionGroups) > 0 {
		var err error
		if t, err = s.Tree(ctx); err != nil {
			return err
		}
	}
	if _, ok := t[p.CategoryID]; !ok && p.CategoryID != "" {
		return problem.Validation(map[string]string{"category_id": "not_found"})
	}
	validateGroups(p.OptionGroups, t, f)
	for i, g := range p.OptionGroups {
		if g.Required && t.Covers(g.CategoryID, p.CategoryID) {
			f[fmt.Sprintf("option_groups[%d].category_id", i)] = "self_required"
		}
	}
	validateWithSchema(p, t.Effective(p.CategoryID).Attributes, f)
	if len(f) == 0 {
		if err := s.checkComponents(ctx, p, f); err != nil {
			return err
		}
	}
	return problem.Invalid(f)
}

// checkComponents requires bundle components to be live non-bundle products (no nesting),
// with an existing variant when one is named, and refuses to turn a component into a bundle.
func (s *Service) checkComponents(ctx context.Context, p Product, f map[string]string) error {
	if p.IsBundle() {
		used, err := s.bundlesWith(ctx, p.ID)
		if err != nil {
			return err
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

// bundlesWith counts the live bundles containing a product.
func (s *Service) bundlesWith(ctx context.Context, id string) (int64, error) {
	n, err := s.Store.Products.CountDocuments(ctx, mongox.NotDeleted(store.By("components.product_id", id)))
	return n, store.Unavailable(err)
}

// lastPosition returns the position after the other live products of the category of p.
func (s *Service) lastPosition(ctx context.Context, p Product) (int, error) {
	var category any = p.CategoryID
	if p.CategoryID == "" {
		category = nil // the field is missing
	}
	ps, err := store.Find[Product](ctx, mongox.Primary(s.Store.Products), mongox.NotDeleted(bson.D{{Key: "category_id", Value: category},
		{Key: "_id", Value: store.By("$ne", p.ID)}}), options.Find().SetSort(store.By("position", -1)).SetLimit(1))
	if err != nil || len(ps) == 0 {
		return 0, err
	}
	return min(ps[0].Position+1, MaxPosition), nil
}

func (s *Service) putProduct(ctx context.Context, p Product, action string) error {
	p.UpdatedAt = s.Clock.Now()
	terms := []string{p.Name, p.SKU, p.SupplierRef}
	for _, v := range p.Variants {
		terms = append(terms, v.SKU)
	}
	p.SearchTerms = text.Terms(terms...)
	return s.save(ctx, write{coll: s.Store.Products, typ: TypeProduct, id: p.ID, version: p.Version, doc: p, action: action})
}

// CreateProduct validates and stores a new product.
func (s *Service) CreateProduct(ctx context.Context, in ProductInput) (Product, error) {
	p := Product{ID: ids.New(), Version: 1, CreatedBy: principal.FromContext(ctx).ID, CreatedAt: s.Clock.Now()}
	p.apply(normalizeProduct(in))
	if err := s.validate(ctx, p); err != nil {
		return Product{}, err
	}
	if in.Position == nil {
		var err error
		if p.Position, err = s.lastPosition(ctx, p); err != nil {
			return Product{}, err
		}
	}
	p.SKUKeys = p.skuKeys()
	return p, s.putProduct(ctx, p, actionCreate)
}

// LoadProduct returns a live product.
func (s *Service) LoadProduct(ctx context.Context, id string) (Product, error) {
	return load[Product](ctx, s.Store.Products, TypeProduct, id)
}

// LoadDeletedProduct returns a soft-deleted product.
func (s *Service) LoadDeletedProduct(ctx context.Context, id string) (Product, error) {
	return loadDeleted[Product](ctx, s.Store.Products, TypeProduct, id)
}

// UpdateProduct replaces the editable fields of p.
func (s *Service) UpdateProduct(ctx context.Context, p Product, in ProductInput) (Product, error) {
	category := p.CategoryID
	p.apply(normalizeProduct(in))
	if err := s.validate(ctx, p); err != nil {
		return p, err
	}
	if in.Position == nil && p.CategoryID != category {
		var err error
		if p.Position, err = s.lastPosition(ctx, p); err != nil {
			return p, err
		}
	}
	p.SKUKeys = p.skuKeys()
	p.Version++
	return p, s.putProduct(ctx, p, actionUpdate)
}

// DeleteProduct soft-deletes p (its SKUs are released). Products used by a live bundle cannot
// be deleted.
func (s *Service) DeleteProduct(ctx context.Context, p Product) error {
	n, err := s.bundlesWith(ctx, p.ID)
	switch {
	case err != nil:
		return err
	case n > 0:
		return problem.Conflict("product_in_bundle", fmt.Sprintf("%d bundle(s) still contain this product", n))
	}
	now := s.Clock.Now()
	p.DeletedAt, p.PurgeAt, p.SKUKeys = &now, new(now.Add(s.PurgeDelay)), nil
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

// FindProductBySKU returns the live product owning sku (its own SKU or a variant SKU), or a 404
// problem.
func (s *Service) FindProductBySKU(ctx context.Context, sku string) (Product, error) {
	return store.Load[Product](ctx, s.Store.Products, store.By("sku_keys", sku), notFound(TypeProduct))
}

// CheckInput validates in as the new content of the product id (empty for a new product)
// without writing anything (used by imports in dry-run mode).
func (s *Service) CheckInput(ctx context.Context, id string, in ProductInput) error {
	p := Product{ID: cmp.Or(id, ids.New())}
	p.apply(normalizeProduct(in))
	return s.validate(ctx, p)
}

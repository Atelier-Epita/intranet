package catalog

import (
	"context"
	"fmt"
	"strings"
	"time"

	"github.com/Atelier-Epita/intranet/pkg/ids"
	"github.com/Atelier-Epita/intranet/pkg/mongox"
	"github.com/Atelier-Epita/intranet/pkg/principal"
	"github.com/Atelier-Epita/intranet/pkg/problem"
	"github.com/Atelier-Epita/intranet/pkg/text"
	"github.com/Atelier-Epita/intranet/services/sales/internal/store"
)

// Category limits.
const (
	MaxName        = 200
	MaxDescription = 5000
	// maxSchemaCheck bounds the products re-validated when a category schema changes.
	maxSchemaCheck = 2000
)

// Category groups products and declares their attribute schema.
type Category struct {
	ID          string     `bson:"_id" json:"id"`
	Version     int64      `bson:"version" json:"version"`
	Name        string     `bson:"name" json:"name"`
	NameKey     string     `bson:"name_key,omitempty" json:"-"`
	Description string     `bson:"description" json:"description"`
	Attributes  Schema     `bson:"attributes" json:"attributes"`
	CreatedBy   string     `bson:"created_by" json:"created_by"`
	CreatedAt   time.Time  `bson:"created_at" json:"created_at"`
	UpdatedAt   time.Time  `bson:"updated_at" json:"updated_at"`
	DeletedAt   *time.Time `bson:"deleted_at,omitempty" json:"deleted_at,omitempty"`
	PurgeAt     *time.Time `bson:"purge_at,omitempty" json:"-"`
}

// CategoryInput holds the editable fields of a category.
type CategoryInput struct {
	Name        string `json:"name" binding:"max=200"`
	Description string `json:"description" binding:"max=5000"`
	Attributes  Schema `json:"attributes" binding:"max=30"`
}

func (in CategoryInput) normalize() (CategoryInput, error) {
	in.Name = strings.TrimSpace(in.Name)
	in.Description = strings.TrimSpace(in.Description)
	in.Attributes = normalizeSchema(in.Attributes)
	f := map[string]string{}
	if in.Name == "" {
		f["name"] = "required"
	}
	validateSchema(in.Attributes, f)
	return in, problem.Invalid(f)
}

func (c *Category) apply(in CategoryInput) {
	c.Name, c.NameKey, c.Description, c.Attributes = in.Name, text.Fold(in.Name), in.Description, in.Attributes
}

func (s *Service) putCategory(ctx context.Context, c Category, action string) error {
	c.UpdatedAt = s.Clock.Now()
	return s.save(ctx, write{coll: s.Store.Categories, typ: TypeCategory, id: c.ID, version: c.Version, doc: c, action: action})
}

// CreateCategory validates and stores a new category.
func (s *Service) CreateCategory(ctx context.Context, in CategoryInput) (Category, error) {
	in, err := in.normalize()
	if err != nil {
		return Category{}, err
	}
	c := Category{ID: ids.New(), Version: 1, CreatedBy: principal.FromContext(ctx).ID, CreatedAt: s.Clock.Now()}
	c.apply(in)
	return c, s.putCategory(ctx, c, actionCreate)
}

// LoadCategory returns a live category.
func (s *Service) LoadCategory(ctx context.Context, id string) (Category, error) {
	return load[Category](ctx, s.Store.Categories, TypeCategory, id)
}

// UpdateCategory replaces the editable fields of c. A schema change is refused when it would
// make a live product of the category invalid.
func (s *Service) UpdateCategory(ctx context.Context, c Category, in CategoryInput) (Category, error) {
	in, err := in.normalize()
	if err != nil {
		return c, err
	}
	if err := s.checkSchema(ctx, c.ID, in.Attributes); err != nil {
		return c, err
	}
	c.apply(in)
	c.Version++
	return c, s.putCategory(ctx, c, actionUpdate)
}

// checkSchema verifies that every live product of a category stays valid under schema.
func (s *Service) checkSchema(ctx context.Context, categoryID string, schema Schema) error {
	ps, err := store.Page[Product](ctx, s.Store.Products, mongox.NotDeleted(store.By("category_id", categoryID)), "", maxSchemaCheck)
	if err != nil {
		return err
	}
	var broken []string
	for _, p := range ps {
		fields := map[string]string{}
		validateWithSchema(p, schema, fields)
		if len(fields) > 0 {
			broken = append(broken, p.SKU)
		}
	}
	if len(broken) > 0 {
		return problem.Conflict("schema_breaks_products",
			fmt.Sprintf("the new attributes make %d product(s) invalid: %s", len(broken), strings.Join(broken[:min(len(broken), 10)], ", ")))
	}
	return nil
}

// DeleteCategory soft-deletes c; categories still used by live products cannot be deleted.
func (s *Service) DeleteCategory(ctx context.Context, c Category) error {
	n, err := s.Store.Products.CountDocuments(ctx, mongox.NotDeleted(store.By("category_id", c.ID)))
	switch {
	case err != nil:
		return store.Unavailable(err)
	case n > 0:
		return problem.Conflict("category_in_use", fmt.Sprintf("%d product(s) still use this category", n))
	}
	now := s.Clock.Now()
	c.DeletedAt, c.PurgeAt, c.NameKey = &now, new(now.Add(s.PurgeDelay)), ""
	c.Version++
	return s.putCategory(ctx, c, actionDelete)
}

// LoadDeletedCategory returns a soft-deleted category.
func (s *Service) LoadDeletedCategory(ctx context.Context, id string) (Category, error) {
	return loadDeleted[Category](ctx, s.Store.Categories, TypeCategory, id)
}

// RestoreCategory brings back a soft-deleted category (fails when its name was reused).
func (s *Service) RestoreCategory(ctx context.Context, c Category) (Category, error) {
	c.DeletedAt, c.PurgeAt, c.NameKey = nil, nil, text.Fold(c.Name)
	c.Version++
	return c, s.putCategory(ctx, c, actionRestore)
}

// ListCategories returns a page of categories (live ones, or only deleted ones).
func (s *Service) ListCategories(ctx context.Context, deleted bool, after string, limit int) ([]Category, error) {
	return store.Page[Category](ctx, s.Store.Categories, store.Deleted(deleted), after, limit)
}

// categoryOf returns the schema of a live category ("" means no category, empty schema).
func (s *Service) categoryOf(ctx context.Context, id string) (Schema, error) {
	if id == "" {
		return nil, nil
	}
	c, err := s.LoadCategory(ctx, id)
	if problem.From(err).Status == 404 {
		return nil, problem.Validation(map[string]string{"category_id": "not_found"})
	}
	return c.Attributes, err
}

// FindCategoryByName returns the live category whose folded name matches name, or a 404 problem.
func (s *Service) FindCategoryByName(ctx context.Context, name string) (Category, error) {
	return store.Load[Category](ctx, s.Store.Categories, store.By("name_key", text.Fold(strings.TrimSpace(name))), notFound(TypeCategory))
}

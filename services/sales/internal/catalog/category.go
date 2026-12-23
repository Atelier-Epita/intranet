package catalog

import (
	"context"
	"fmt"
	"maps"
	"reflect"
	"slices"
	"strings"
	"time"

	"github.com/Atelier-Epita/intranet/pkg/ids"
	"github.com/Atelier-Epita/intranet/pkg/principal"
	"github.com/Atelier-Epita/intranet/pkg/problem"
	"github.com/Atelier-Epita/intranet/pkg/text"
	"github.com/Atelier-Epita/intranet/services/sales/internal/store"
)

// Category limits.
const (
	MaxName        = 200
	MaxDescription = 5000
)

// Category is a node of the catalogue tree. It gives its products and those of its descendants
// attributes, personalisation fields and accepted option groups.
type Category struct {
	ID           string            `bson:"_id" json:"id"`
	Version      int64             `bson:"version" json:"version"`
	Name         string            `bson:"name" json:"name"`
	NameKey      string            `bson:"name_key,omitempty" json:"-"`
	Description  string            `bson:"description" json:"description"`
	ParentID     string            `bson:"parent_id,omitempty" json:"parent_id"`
	Position     int               `bson:"position" json:"position"`
	Attributes   Schema            `bson:"attributes" json:"attributes"`
	OptionGroups List[OptionGroup] `bson:"option_groups" json:"option_groups"`
	Fields       List[Field]       `bson:"fields" json:"fields"`
	Defaults     Defaults          `bson:"defaults" json:"defaults"`
	CreatedBy    string            `bson:"created_by" json:"created_by"`
	CreatedAt    time.Time         `bson:"created_at" json:"created_at"`
	UpdatedAt    time.Time         `bson:"updated_at" json:"updated_at"`
	DeletedAt    *time.Time        `bson:"deleted_at,omitempty" json:"deleted_at,omitempty"`
	PurgeAt      *time.Time        `bson:"purge_at,omitempty" json:"-"`
}

// CategoryInput holds the editable fields of a category.
type CategoryInput struct {
	Name        string `json:"name" binding:"max=200"`
	Description string `json:"description" binding:"max=5000"`
	ParentID    string `json:"parent_id" binding:"max=26"`
	// Position is kept when nil; a new category, or one changing parent, then goes last.
	Position     *int          `json:"position"`
	Attributes   Schema        `json:"attributes" binding:"max=30"`
	OptionGroups []OptionGroup `json:"option_groups" binding:"max=30"`
	Fields       []Field       `json:"fields" binding:"max=30"`
	Defaults     Defaults      `json:"defaults"`
}

func (in CategoryInput) normalize() CategoryInput {
	in.Name, in.Description, in.ParentID = strings.TrimSpace(in.Name), strings.TrimSpace(in.Description), strings.TrimSpace(in.ParentID)
	in.Attributes = normalizeSchema(in.Attributes)
	in.OptionGroups, in.Fields, in.Defaults = normalizeGroups(in.OptionGroups), normalizeFields(in.Fields), in.Defaults.normalize()
	return in
}

// validate checks in against t, which already holds the category (it may accept itself as option).
func (in CategoryInput) validate(t Tree) error {
	f := map[string]string{}
	if in.Name == "" {
		f["name"] = "required"
	}
	validateSchema(in.Attributes, f)
	validateFieldDefs(in.Fields, f)
	validateGroups(in.OptionGroups, t, f)
	if in.Position != nil {
		validatePosition(*in.Position, f)
	}
	in.Defaults.validate(f)
	return problem.Invalid(f)
}

func (c *Category) apply(in CategoryInput) {
	c.Name, c.NameKey, c.Description, c.Attributes = in.Name, text.Fold(in.Name), in.Description, in.Attributes
	c.ParentID, c.OptionGroups, c.Fields, c.Defaults = in.ParentID, in.OptionGroups, in.Fields, in.Defaults
	if in.Position != nil {
		c.Position = *in.Position
	}
}

func (s *Service) categoryWrite(c *Category, action string) []write {
	c.UpdatedAt = s.Clock.Now()
	return []write{{coll: s.Store.Categories, typ: TypeCategory, id: c.ID, version: c.Version, doc: *c, action: action}}
}

// CreateCategory validates and stores a new category.
func (s *Service) CreateCategory(ctx context.Context, in CategoryInput) (Category, error) {
	in = in.normalize()
	c := Category{ID: ids.New(), Version: 1, CreatedBy: principal.FromContext(ctx).ID, CreatedAt: s.Clock.Now()}
	c.apply(in)
	err := s.changeTree(ctx, func(_ context.Context, t Tree) ([]write, error) {
		if in.Position == nil {
			c.Position = t.last(c)
		}
		t[c.ID] = c
		if err := in.validate(t); err != nil {
			return nil, err
		}
		if err := t.place(c.ID, "parent_id"); err != nil {
			return nil, err
		}
		return s.categoryWrite(&c, actionCreate), t.checkRequired(c.ID, "parent_id")
	})
	if err != nil {
		return Category{}, err
	}
	return c, nil
}

// LoadCategory returns a live category.
func (s *Service) LoadCategory(ctx context.Context, id string) (Category, error) {
	return load[Category](ctx, s.Store.Categories, TypeCategory, id)
}

// UpdateCategory replaces the editable fields of c. A change is refused when it would make a live
// product of the category or of its descendants invalid.
func (s *Service) UpdateCategory(ctx context.Context, c Category, in CategoryInput) (Category, error) {
	in, prev := in.normalize(), c
	c.apply(in)
	c.Version++
	err := s.changeTree(ctx, func(ctx context.Context, t Tree) ([]write, error) {
		if in.Position == nil && prev.ParentID != c.ParentID {
			c.Position = t.last(c)
		}
		t[c.ID] = c
		if err := in.validate(t); err != nil {
			return nil, err
		}
		if err := t.place(c.ID, "parent_id"); err != nil {
			return nil, err
		}
		field := "option_groups"
		if prev.ParentID != c.ParentID {
			field = "parent_id"
		}
		if err := t.checkRequired(c.ID, field); err != nil {
			return nil, err
		}
		if prev.ParentID != c.ParentID || !reflect.DeepEqual(prev.Attributes, c.Attributes) {
			if err := s.checkProducts(ctx, t, slices.Collect(maps.Keys(t.Subtree(c.ID))), nil); err != nil {
				return nil, err
			}
		}
		return s.categoryWrite(&c, actionUpdate), nil
	})
	if err != nil {
		return prev, err
	}
	return c, nil
}

func hasGroup(groups []OptionGroup, id string) bool {
	return slices.ContainsFunc(groups, func(g OptionGroup) bool { return g.CategoryID == id })
}

// DeleteCategory soft-deletes c; a category with subcategories, still used by live products or
// accepted as an option group cannot be deleted.
func (s *Service) DeleteCategory(ctx context.Context, c Category) error {
	now := s.Clock.Now()
	c.DeletedAt, c.PurgeAt, c.NameKey = &now, new(now.Add(s.PurgeDelay)), ""
	c.Version++
	return s.changeTree(ctx, func(ctx context.Context, t Tree) ([]write, error) {
		for _, o := range t {
			switch {
			case o.ParentID == c.ID:
				return nil, problem.Conflict("category_has_children", "move or delete the subcategories first")
			case o.ID != c.ID && hasGroup(o.OptionGroups, c.ID):
				return nil, problem.Conflict("category_is_option_group", "the category "+o.Name+" accepts this category as options")
			}
		}
		for _, use := range []struct{ key, code, detail string }{
			{"category_id", "category_in_use", "%d product(s) still use this category"},
			{"option_groups.category_id", "category_is_option_group", "%d product(s) accept this category as options"},
		} {
			if n, err := s.countProducts(ctx, store.By(use.key, c.ID)); err != nil {
				return nil, err
			} else if n > 0 {
				return nil, problem.Conflict(use.code, fmt.Sprintf(use.detail, n))
			}
		}
		return s.categoryWrite(&c, actionDelete), nil
	})
}

// LoadDeletedCategory returns a soft-deleted category.
func (s *Service) LoadDeletedCategory(ctx context.Context, id string) (Category, error) {
	return loadDeleted[Category](ctx, s.Store.Categories, TypeCategory, id)
}

// RestoreCategory brings back a soft-deleted category. It fails when its name was reused, or when
// its parent is gone or now too deep; option groups deleted meanwhile are simply not offered.
func (s *Service) RestoreCategory(ctx context.Context, c Category) (Category, error) {
	c.DeletedAt, c.PurgeAt, c.NameKey = nil, nil, text.Fold(c.Name)
	c.Version++
	return c, s.changeTree(ctx, func(_ context.Context, t Tree) ([]write, error) {
		t[c.ID] = c
		if err := t.place(c.ID, "parent_id"); err != nil {
			return nil, err
		}
		return s.categoryWrite(&c, actionRestore), t.checkRequired(c.ID, "parent_id")
	})
}

// ListCategories returns a page of categories (live ones, or only deleted ones).
func (s *Service) ListCategories(ctx context.Context, deleted bool, after string, limit int) ([]Category, error) {
	return store.Page[Category](ctx, s.Store.Categories, store.Deleted(deleted), after, limit)
}

// FindCategoryByName returns the live category whose folded name matches name, or a 404 problem.
func (s *Service) FindCategoryByName(ctx context.Context, name string) (Category, error) {
	return store.Load[Category](ctx, s.Store.Categories, store.By("name_key", text.Fold(strings.TrimSpace(name))), notFound(TypeCategory))
}

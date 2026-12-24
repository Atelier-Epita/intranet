package catalog

import (
	"context"
	"fmt"
	"maps"
	"slices"

	"github.com/Atelier-Epita/intranet/pkg/mongox"
	"github.com/Atelier-Epita/intranet/pkg/problem"
	"github.com/Atelier-Epita/intranet/services/sales/internal/store"
)

// MaxMoves bounds the moves of one arrangement.
const MaxMoves = 500

// CategoryMove places a category under a parent ("" for the root), at a position.
type CategoryMove struct {
	ID       string `json:"id" binding:"required,len=26"`
	Version  int64  `json:"version"`
	ParentID string `json:"parent_id" binding:"omitempty,len=26"`
	Position int    `json:"position" binding:"min=0,max=1000000"`
}

// ProductMove places a product in a category ("" for none), at a position.
type ProductMove struct {
	ID         string `json:"id" binding:"required,len=26"`
	Version    int64  `json:"version"`
	CategoryID string `json:"category_id" binding:"omitempty,len=26"`
	Position   int    `json:"position" binding:"min=0,max=1000000"`
}

// ArrangeInput moves categories and products of the catalogue tree at once.
type ArrangeInput struct {
	Categories []CategoryMove `json:"categories" binding:"max=500,dive"`
	Products   []ProductMove  `json:"products" binding:"max=500,dive"`
}

// Arranged holds the documents named by an arrangement, as stored after it.
type Arranged struct {
	Categories []Category `json:"categories"`
	Products   []Product  `json:"products"`
}

func (in ArrangeInput) check() error {
	f := map[string]string{}
	if len(in.Categories)+len(in.Products) > MaxMoves {
		f["categories"] = "max"
	}
	seen := map[string]bool{}
	for i, m := range in.Categories {
		if seen[m.ID] {
			f[fmt.Sprintf("categories[%d].id", i)] = "duplicate"
		}
		seen[m.ID] = true
	}
	for i, m := range in.Products {
		if seen[m.ID] {
			f[fmt.Sprintf("products[%d].id", i)] = "duplicate"
		}
		seen[m.ID] = true
	}
	return problem.Invalid(f)
}

// Arrange applies every move of in, or none: the tree must stay a tree of at most MaxDepth levels
// and the products must stay valid in their new category.
func (s *Service) Arrange(ctx context.Context, in ArrangeInput) (Arranged, error) {
	if err := in.check(); err != nil {
		return Arranged{}, err
	}
	var out Arranged
	err := s.changeTree(ctx, func(ctx context.Context, t Tree) ([]write, error) {
		out = Arranged{Categories: []Category{}, Products: []Product{}}
		affected, ws, err := s.moveCategories(t, in.Categories, &out)
		if err != nil {
			return nil, err
		}
		moved, pws, err := s.moveProducts(ctx, t, in.Products, &out)
		if err != nil {
			return nil, err
		}
		for i, p := range out.Products {
			out.Products[i].reprice(t.Effective(p.CategoryID).Defaults.Pricing)
		}
		return append(ws, pws...), s.checkProducts(ctx, t, affected, moved)
	})
	return out, err
}

func stale(typ string) error {
	return problem.Conflict("concurrent_modification", typ+" was modified concurrently, retry")
}

// moveCategories applies moves to t and returns the categories whose attributes may have changed.
func (s *Service) moveCategories(t Tree, moves []CategoryMove, out *Arranged) (affected []string, ws []write, err error) {
	reparented := map[string]bool{}
	for i, m := range moves {
		c, ok := t[m.ID]
		switch {
		case !ok:
			return nil, nil, problem.Validation(map[string]string{fmt.Sprintf("categories[%d].id", i): "not_found"})
		case c.Version != m.Version:
			return nil, nil, stale(TypeCategory)
		}
		if c.ParentID != m.ParentID || c.Position != m.Position {
			reparented[c.ID] = c.ParentID != m.ParentID
			c.ParentID, c.Position, c.UpdatedAt = m.ParentID, m.Position, s.Clock.Now()
			c.Version++
			ws = append(ws, write{coll: s.Store.Categories, typ: TypeCategory, id: c.ID, version: c.Version, doc: c, action: actionArrange})
			t[c.ID] = c
		}
		out.Categories = append(out.Categories, c)
	}
	below := map[string]int{}
	for i, m := range moves {
		if err := t.place(m.ID, fmt.Sprintf("categories[%d].parent_id", i)); err != nil {
			return nil, nil, err
		}
		if reparented[m.ID] {
			if _, found := t.selfRequired(m.ID); found {
				return nil, nil, problem.Validation(map[string]string{fmt.Sprintf("categories[%d].parent_id", i): "self_required"})
			}
			maps.Copy(below, t.Subtree(m.ID))
		}
	}
	return slices.Collect(maps.Keys(below)), ws, nil
}

// moveProducts returns the products of moves whose category changed.
func (s *Service) moveProducts(ctx context.Context, t Tree, moves []ProductMove, out *Arranged) (map[string]Product, []write, error) {
	moved := map[string]Product{}
	if len(moves) == 0 {
		return moved, nil, nil
	}
	list := make([]string, len(moves))
	for i, m := range moves {
		list[i] = m.ID
	}
	ps, err := store.Find[Product](ctx, mongox.Primary(s.Store.Products), mongox.NotDeleted(store.By("_id", store.In(list))))
	if err != nil {
		return nil, nil, err
	}
	byID := map[string]Product{}
	for _, p := range ps {
		byID[p.ID] = p
	}
	var ws []write
	for i, m := range moves {
		p, ok := byID[m.ID]
		if !ok {
			return nil, nil, problem.Validation(map[string]string{fmt.Sprintf("products[%d].id", i): "not_found"})
		}
		if p.Version != m.Version {
			return nil, nil, stale(TypeProduct)
		}
		if _, ok := t[m.CategoryID]; !ok && m.CategoryID != "" {
			return nil, nil, problem.Validation(map[string]string{fmt.Sprintf("products[%d].category_id", i): "not_found"})
		}
		if p.CategoryID != m.CategoryID || p.Position != m.Position {
			changed := p.CategoryID != m.CategoryID
			if changed && slices.ContainsFunc(p.OptionGroups, func(g OptionGroup) bool { return g.Required && t.Covers(g.CategoryID, m.CategoryID) }) {
				return nil, nil, problem.Validation(map[string]string{fmt.Sprintf("products[%d].category_id", i): "self_required"})
			}
			p.CategoryID, p.Position, p.UpdatedAt = m.CategoryID, m.Position, s.Clock.Now()
			p.Version++
			if changed {
				moved[p.ID] = p
			}
			ws = append(ws, write{coll: s.Store.Products, typ: TypeProduct, id: p.ID, version: p.Version, doc: p, action: actionArrange})
		}
		out.Products = append(out.Products, p)
	}
	return moved, ws, nil
}

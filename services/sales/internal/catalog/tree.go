package catalog

import (
	"context"
	"fmt"
	"maps"
	"slices"
	"strings"

	"go.mongodb.org/mongo-driver/v2/bson"

	"github.com/Atelier-Epita/intranet/pkg/docstore"
	"github.com/Atelier-Epita/intranet/pkg/mongox"
	"github.com/Atelier-Epita/intranet/pkg/problem"
	"github.com/Atelier-Epita/intranet/services/sales/internal/store"
)

// MaxDepth is the number of levels of the category tree.
const MaxDepth = 6

// checkPage is the number of products read at a time when a schema change is verified.
const checkPage = 500

// Tree holds the live categories by ID.
type Tree map[string]Category

// Tree reads the live categories.
func (s *Service) Tree(ctx context.Context) (Tree, error) {
	cs, err := store.Find[Category](ctx, mongox.Primary(s.Store.Categories), store.Deleted(false))
	t := make(Tree, len(cs))
	for _, c := range cs {
		t[c.ID] = c
	}
	return t, err
}

// Path returns the categories from the root down to id (empty when id is unknown).
func (t Tree) Path(id string) []Category {
	var out []Category
	for c, ok := t[id]; ok && len(out) <= len(t); c, ok = t[c.ParentID] {
		out = append(out, c)
	}
	slices.Reverse(out)
	return out
}

// Subtree returns id and its descendants, with their depth below id.
func (t Tree) Subtree(id string) map[string]int {
	kids := map[string][]string{}
	for _, c := range t {
		kids[c.ParentID] = append(kids[c.ParentID], c.ID)
	}
	out := map[string]int{id: 0}
	for queue := []string{id}; len(queue) > 0; queue = queue[1:] {
		for _, k := range kids[queue[0]] {
			if _, seen := out[k]; !seen {
				out[k] = out[queue[0]] + 1
				queue = append(queue, k)
			}
		}
	}
	return out
}

// last returns the position after the siblings of c.
func (t Tree) last(c Category) int {
	last := -1
	for _, o := range t {
		if o.ParentID == c.ParentID && o.ID != c.ID {
			last = max(last, o.Position)
		}
	}
	return min(last+1, MaxPosition)
}

// place reports why the category id cannot stay where it is: its parent is unknown, it is its own
// ancestor (a conflict), or its branch is too deep.
func (t Tree) place(id, field string) error {
	if p := t[id].ParentID; p != "" {
		if _, ok := t[p]; !ok {
			return problem.Validation(map[string]string{field: "not_found"})
		}
	}
	path := t.Path(id)
	if len(path) > len(t) {
		return problem.Conflict("category_cycle", "a category cannot be placed inside itself")
	}
	for _, below := range t.Subtree(id) {
		if len(path)+below > MaxDepth {
			return problem.Validation(map[string]string{field: "depth"})
		}
	}
	return nil
}

// GroupView is an accepted option group with the name of its category.
type GroupView struct {
	CategoryID string `json:"category_id"`
	Name       string `json:"name"`
	Required   bool   `json:"required"`
	Max        int    `json:"max"`
}

// Effective is what a category gives to its products, its ancestors included.
type Effective struct {
	Attributes   Schema          `json:"attributes"`
	OptionGroups List[GroupView] `json:"option_groups"`
	Fields       List[Field]     `json:"fields"`
	Defaults     Defaults        `json:"defaults"`
}

// Configuration is what the lines of a product can be given.
type Configuration struct {
	Fields       List[Field]     `json:"fields"`
	OptionGroups List[GroupView] `json:"option_groups"`
}

// merge adds the elements of next to base; one with a known key takes the place of the former.
func merge[T any](base, next []T, key func(T) string) []T {
	for _, v := range next {
		if i := slices.IndexFunc(base, func(b T) bool { return key(b) == key(v) }); i >= 0 {
			base[i] = v
		} else {
			base = append(base, v)
		}
	}
	return base
}

func (t Tree) groups(base List[GroupView], next []OptionGroup) List[GroupView] {
	var vs []GroupView
	for _, g := range next {
		if c, ok := t[g.CategoryID]; ok {
			vs = append(vs, GroupView{CategoryID: g.CategoryID, Name: c.Name, Required: g.Required, Max: g.Max})
		}
	}
	return merge(base, vs, func(g GroupView) string { return g.CategoryID })
}

func fieldKey(f Field) string { return f.Key }

// Effective merges the settings of the path of a category: the closest one wins.
func (t Tree) Effective(id string) Effective {
	e := Effective{Attributes: Schema{}}
	for _, c := range t.Path(id) {
		e.Attributes = merge(e.Attributes, c.Attributes, func(a Attribute) string { return a.Key })
		e.Fields = merge(e.Fields, c.Fields, fieldKey)
		e.OptionGroups = t.groups(e.OptionGroups, c.OptionGroups)
		d := c.Defaults
		if d.Kind != "" {
			e.Defaults.Kind = d.Kind
		}
		if d.Unit != "" {
			e.Defaults.Unit = d.Unit
		}
		if d.VATRateBP != nil {
			e.Defaults.VATRateBP = d.VATRateBP
		}
		if d.Sourcing != "" {
			e.Defaults.Sourcing = d.Sourcing
		}
		if d.CostVATRateBP != nil {
			e.Defaults.CostVATRateBP = d.CostVATRateBP
		}
		if d.Pricing.Mode != "" {
			e.Defaults.Pricing = d.Pricing
		}
		if len(d.Tasks) > 0 {
			e.Defaults.Tasks = d.Tasks
		}
	}
	return e
}

// Configure returns the fields and option groups of p, those of its categories included.
func (t Tree) Configure(p Product) Configuration {
	e := t.Effective(p.CategoryID)
	return Configuration{Fields: merge(e.Fields, p.Fields, fieldKey), OptionGroups: t.groups(e.OptionGroups, p.OptionGroups)}
}

// Covers reports whether the category id is group or one of its descendants.
func (t Tree) Covers(group, id string) bool {
	return slices.ContainsFunc(t.Path(id), func(c Category) bool { return c.ID == group })
}

// selfRequired returns a required option group which covers a category of the branch id getting it:
// its products would need, as options, products needing options themselves.
func (t Tree) selfRequired(id string) (string, bool) {
	for _, c := range slices.Sorted(maps.Keys(t.Subtree(id))) {
		for _, g := range t.Effective(c).OptionGroups {
			if g.Required && t.Covers(g.CategoryID, c) {
				return g.CategoryID, true
			}
		}
	}
	return "", false
}

// checkRequired refuses a self-required group of the branch id, on the group when the category
// declares it, else on field.
func (t Tree) checkRequired(id, field string) error {
	group, found := t.selfRequired(id)
	if !found {
		return nil
	}
	if i := slices.IndexFunc(t[id].OptionGroups, func(g OptionGroup) bool { return g.CategoryID == group }); i >= 0 {
		field = fmt.Sprintf("option_groups[%d].category_id", i)
	}
	return problem.Validation(map[string]string{field: "self_required"})
}

// changeTree runs fn on the live categories and stores the writes it returns, in one transaction.
// Changes of the tree are serialised: two moves valid on their own could form a cycle together.
func (s *Service) changeTree(ctx context.Context, fn func(ctx context.Context, t Tree) ([]write, error)) error {
	return s.Store.Write(ctx, TypeCategory, func(ctx context.Context) (docstore.Effects, error) {
		var eff docstore.Effects
		if err := s.Store.LockTree(ctx); err != nil {
			return eff, err
		}
		t, err := s.Tree(ctx)
		if err != nil {
			return eff, err
		}
		ws, err := fn(ctx, t)
		if err != nil {
			return eff, err
		}
		for _, w := range ws {
			if err := store.Put(ctx, w.coll, w.id, w.version, w.doc); err != nil {
				return eff, err
			}
			eff.Add(s.effects(ctx, w.typ, w.id, w.action, w.doc))
		}
		return eff, nil
	})
}

// checkProducts verifies that the live products of categories, apart from those in moved, and the
// moved ones stay valid under the attributes of t.
func (s *Service) checkProducts(ctx context.Context, t Tree, categories []string, moved map[string]Product) error {
	schemas := map[string]Schema{}
	var broken []string
	check := func(p Product) {
		schema, ok := schemas[p.CategoryID]
		if !ok {
			schema = t.Effective(p.CategoryID).Attributes
			schemas[p.CategoryID] = schema
		}
		f := map[string]string{}
		if validateWithSchema(p, schema, f); len(f) > 0 {
			broken = append(broken, p.SKU)
		}
	}
	for _, p := range moved {
		check(p)
	}
	filter := mongox.NotDeleted(store.By("category_id", store.In(categories)))
	for after := ""; len(categories) > 0; {
		ps, err := store.Page[Product](ctx, mongox.Primary(s.Store.Products), slices.Clone(filter), after, checkPage)
		if err != nil {
			return err
		}
		for _, p := range ps {
			if _, ok := moved[p.ID]; !ok {
				check(p)
			}
		}
		if len(ps) < checkPage {
			break
		}
		after = ps[len(ps)-1].ID
	}
	if len(broken) == 0 {
		return nil
	}
	slices.Sort(broken)
	return problem.Conflict("schema_breaks_products",
		fmt.Sprintf("the new attributes make %d product(s) invalid: %s", len(broken), strings.Join(broken[:min(len(broken), 10)], ", ")))
}

// countProducts counts the live products matching filter.
func (s *Service) countProducts(ctx context.Context, filter bson.D) (int64, error) {
	n, err := mongox.Primary(s.Store.Products).CountDocuments(ctx, mongox.NotDeleted(filter))
	return n, store.Unavailable(err)
}

// Count returns how many of the categories the group covers.
func (t Tree) Count(group string, categories []string) int {
	n := 0
	for _, id := range categories {
		if t.Covers(group, id) {
			n++
		}
	}
	return n
}

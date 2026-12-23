package catalog_test

import (
	"fmt"
	"slices"
	"strings"
	"sync"
	"testing"

	"go.mongodb.org/mongo-driver/v2/bson"

	"github.com/Atelier-Epita/intranet/pkg/ids"
	"github.com/Atelier-Epita/intranet/pkg/mongox"
	"github.com/Atelier-Epita/intranet/pkg/pagination"
	"github.com/Atelier-Epita/intranet/pkg/problem"
	"github.com/Atelier-Epita/intranet/services/sales/internal/catalog"
	"github.com/Atelier-Epita/intranet/services/sales/internal/testenv"
)

func category(t *testing.T, e *testenv.Env, in catalog.CategoryInput) catalog.Category {
	t.Helper()
	c, err := e.Catalog.CreateCategory(ctx, in)
	if err != nil {
		t.Fatalf("category %s: %v", in.Name, err)
	}
	return c
}

func product(t *testing.T, e *testenv.Env, in catalog.ProductInput) catalog.Product {
	t.Helper()
	in.Kind, in.VATRateBP, in.Active = catalog.KindGood, 2000, true
	if in.Name == "" {
		in.Name = in.SKU
	}
	p, err := e.Catalog.CreateProduct(ctx, in)
	if err != nil {
		t.Fatalf("product %s: %v", in.SKU, err)
	}
	return p
}

func TestSettingsAreInherited(t *testing.T) {
	e := testenv.New(t)
	options := category(t, e, catalog.CategoryInput{Name: "Broderies"})
	prints := category(t, e, catalog.CategoryInput{Name: "Impressions"})
	root := category(t, e, catalog.CategoryInput{Name: "Textile",
		Attributes:   catalog.Schema{{Key: "size", Label: "Taille", Type: catalog.AttrText}, {Key: "colour", Label: "Couleur", Type: catalog.AttrText}},
		OptionGroups: []catalog.OptionGroup{{CategoryID: options.ID}},
		Fields:       []catalog.Field{{Key: "name", Label: "Prénom", Type: catalog.FieldText}, {Key: "logo", Label: "Logo", Type: catalog.FieldImage}},
		Defaults:     catalog.Defaults{Kind: catalog.KindGood, Unit: "pièce", VATRateBP: new(2000), Tasks: []catalog.TaskTemplate{{Name: " Plier ", Mode: catalog.TaskPerUnit}}}})
	leaf := category(t, e, catalog.CategoryInput{Name: "Sweats", ParentID: root.ID, Position: new(3),
		Attributes:   catalog.Schema{{Key: "size", Label: "Taille FR", Type: catalog.AttrText}},
		OptionGroups: []catalog.OptionGroup{{CategoryID: options.ID, Required: true, Max: 2}, {CategoryID: prints.ID}},
		Fields:       []catalog.Field{{Key: "name", Label: "Nom", Type: catalog.FieldText, MaxLength: 12}},
		Defaults:     catalog.Defaults{Unit: "sweat", Sourcing: catalog.SourcingCustomerSupplied}})
	p := product(t, e, catalog.ProductInput{SKU: "S", CategoryID: leaf.ID, OptionGroups: []catalog.OptionGroup{{CategoryID: prints.ID, Max: 1}},
		Fields: []catalog.Field{{Key: "file", Label: "Modèle 3D", Type: catalog.FieldFile, MaxFiles: 3}}})

	tree, err := e.Catalog.Tree(ctx)
	if err != nil {
		t.Fatal(err)
	}
	eff := tree.Effective(leaf.ID)
	if len(eff.Attributes) != 2 || eff.Attributes[0].Label != "Taille FR" || eff.Attributes[1].Key != "colour" {
		t.Fatalf("attributes %+v", eff.Attributes)
	}
	if !slices.Equal(eff.OptionGroups, []catalog.GroupView{{CategoryID: options.ID, Name: "Broderies", Required: true, Max: 2}, {CategoryID: prints.ID, Name: "Impressions"}}) {
		t.Fatalf("groups %+v", eff.OptionGroups)
	}
	if len(eff.Fields) != 2 || eff.Fields[0].Label != "Nom" || eff.Fields[0].MaxLength != 12 || eff.Fields[1].MaxFiles != 1 {
		t.Fatalf("fields %+v", eff.Fields)
	}
	d := eff.Defaults
	if d.Kind != catalog.KindGood || d.Unit != "sweat" || *d.VATRateBP != 2000 || d.Sourcing != catalog.SourcingCustomerSupplied || d.Tasks[0].Name != "Plier" {
		t.Fatalf("defaults %+v", d)
	}
	conf := tree.Configure(p)
	if len(conf.Fields) != 3 || conf.OptionGroups[1].Max != 1 || len(conf.OptionGroups) != 2 {
		t.Fatalf("configuration %+v", conf)
	}
	if f := tree.Effective(root.ID).Fields[0]; f.MaxLength != catalog.DefaultTextLimit {
		t.Fatalf("default length %+v", f)
	}
	if !tree.Covers(root.ID, leaf.ID) || tree.Covers(leaf.ID, root.ID) || tree.Count(root.ID, []string{leaf.ID, options.ID, ""}) != 1 {
		t.Fatal("covers")
	}
}

func TestCategoryValidation(t *testing.T) {
	e := testenv.New(t)
	other := category(t, e, catalog.CategoryInput{Name: "Autre"})
	long := make([]catalog.Field, catalog.MaxFields+1)
	for key, c := range map[string]struct {
		in     catalog.CategoryInput
		reason string
	}{
		"parent_id":                    {catalog.CategoryInput{ParentID: ids.New()}, "not_found"},
		"position":                     {catalog.CategoryInput{Position: new(-1)}, "range"},
		"fields":                       {catalog.CategoryInput{Fields: long}, "max"},
		"fields[0].key":                {catalog.CategoryInput{Fields: []catalog.Field{{Key: "É", Label: "x", Type: "text"}}}, "format"},
		"fields[1].key":                {catalog.CategoryInput{Fields: []catalog.Field{{Key: "a", Label: "x", Type: "text"}, {Key: "a", Label: "x", Type: "text"}}}, "duplicate"},
		"fields[0].label":              {catalog.CategoryInput{Fields: []catalog.Field{{Key: "a", Type: "text"}}}, "required"},
		"fields[0].type":               {catalog.CategoryInput{Fields: []catalog.Field{{Key: "a", Label: "x", Type: "date"}}}, "oneof"},
		"fields[0].help":               {catalog.CategoryInput{Fields: []catalog.Field{{Key: "a", Label: "x", Type: "text", Help: strings.Repeat("x", 501)}}}, "max"},
		"fields[0].max_length":         {catalog.CategoryInput{Fields: []catalog.Field{{Key: "a", Label: "x", Type: "text", MaxLength: 2001}}}, "range"},
		"fields[0].max_files":          {catalog.CategoryInput{Fields: []catalog.Field{{Key: "a", Label: "x", Type: "file", MaxFiles: 11}}}, "range"},
		"option_groups":                {catalog.CategoryInput{OptionGroups: make([]catalog.OptionGroup, 31)}, "max"},
		"option_groups[0].category_id": {catalog.CategoryInput{OptionGroups: []catalog.OptionGroup{{CategoryID: "x"}}}, "format"},
		"option_groups[1].category_id": {catalog.CategoryInput{OptionGroups: []catalog.OptionGroup{{CategoryID: other.ID}, {CategoryID: other.ID}}}, "duplicate"},
		"option_groups[0].max":         {catalog.CategoryInput{OptionGroups: []catalog.OptionGroup{{CategoryID: other.ID, Max: -1}}}, "range"},
		"defaults.kind":                {catalog.CategoryInput{Defaults: catalog.Defaults{Kind: "car"}}, "oneof"},
		"defaults.unit":                {catalog.CategoryInput{Defaults: catalog.Defaults{Unit: strings.Repeat("x", 40)}}, "max"},
		"defaults.vat_rate_bp":         {catalog.CategoryInput{Defaults: catalog.Defaults{VATRateBP: new(1234)}}, "oneof"},
		"defaults.sourcing":            {catalog.CategoryInput{Defaults: catalog.Defaults{Sourcing: "stolen"}}, "oneof"},
	} {
		c.in.Name = "Nouvelle"
		_, err := e.Catalog.CreateCategory(ctx, c.in)
		field(t, err, key, c.reason)
	}
	_, err := e.Catalog.CreateCategory(ctx, catalog.CategoryInput{Name: "x", OptionGroups: []catalog.OptionGroup{{CategoryID: ids.New()}}})
	field(t, err, "option_groups[0].category_id", "not_found")
	_, err = e.Catalog.CreateProduct(ctx, catalog.ProductInput{SKU: "A", Name: "A", Kind: "good", VATRateBP: 2000, OptionGroups: []catalog.OptionGroup{{CategoryID: ids.New()}}})
	field(t, err, "option_groups[0].category_id", "not_found")
}

func TestTreeRules(t *testing.T) {
	e := testenv.New(t)
	var chain []catalog.Category
	parent := ""
	sizes := func(options ...string) catalog.Schema {
		return catalog.Schema{{Key: "size", Label: "Taille", Type: catalog.AttrEnum, Options: options}}
	}
	for i := range catalog.MaxDepth {
		in := catalog.CategoryInput{Name: fmt.Sprint("N", i), ParentID: parent}
		if i == 0 {
			in.Attributes = sizes("S", "M")
		}
		c := category(t, e, in)
		chain, parent = append(chain, c), c.ID
	}
	_, err := e.Catalog.CreateCategory(ctx, catalog.CategoryInput{Name: "Trop", ParentID: parent})
	field(t, err, "parent_id", "depth")
	_, err = e.Catalog.UpdateCategory(ctx, chain[0], catalog.CategoryInput{Name: "N0", ParentID: chain[3].ID})
	code(t, err, "category_cycle")
	_, err = e.Catalog.UpdateCategory(ctx, chain[0], catalog.CategoryInput{Name: "N0", ParentID: chain[0].ID})
	code(t, err, "category_cycle")
	top := category(t, e, catalog.CategoryInput{Name: "Racine"})
	_, err = e.Catalog.UpdateCategory(ctx, chain[0], catalog.CategoryInput{Name: "N0", ParentID: top.ID})
	field(t, err, "parent_id", "depth")

	// A schema change is checked on the products of the descendants, and so is a move.
	p := product(t, e, catalog.ProductInput{SKU: "DEEP", CategoryID: chain[5].ID, Attributes: map[string]string{"size": "M"}})
	_, err = e.Catalog.UpdateCategory(ctx, chain[0], catalog.CategoryInput{Name: "N0", Attributes: sizes("S")})
	code(t, err, "schema_breaks_products")
	needy := category(t, e, catalog.CategoryInput{Name: "Exigeante", Attributes: sizes("L")})
	_, err = e.Catalog.Arrange(ctx, catalog.ArrangeInput{Categories: []catalog.CategoryMove{{ID: chain[5].ID, Version: 1, ParentID: needy.ID}}})
	code(t, err, "schema_breaks_products")
	_, err = e.Catalog.Arrange(ctx, catalog.ArrangeInput{Products: []catalog.ProductMove{{ID: p.ID, Version: 1, CategoryID: needy.ID}}})
	code(t, err, "schema_breaks_products")

	// Deleting is refused with children, or while used as an option group.
	code(t, e.Catalog.DeleteCategory(ctx, chain[0]), "category_has_children")
	user := category(t, e, catalog.CategoryInput{Name: "Utilise", OptionGroups: []catalog.OptionGroup{{CategoryID: top.ID}}})
	code(t, e.Catalog.DeleteCategory(ctx, top), "category_is_option_group")
	if err := e.Catalog.DeleteCategory(ctx, user); err != nil {
		t.Fatal(err)
	}
	q := product(t, e, catalog.ProductInput{SKU: "Q", OptionGroups: []catalog.OptionGroup{{CategoryID: top.ID}}})
	code(t, e.Catalog.DeleteCategory(ctx, top), "category_is_option_group")
	if err := e.Catalog.DeleteProduct(ctx, q); err != nil {
		t.Fatal(err)
	}

	// A category comes back only under a live parent.
	child := category(t, e, catalog.CategoryInput{Name: "Fille", ParentID: top.ID})
	for _, id := range []string{child.ID, top.ID} {
		c, err := e.Catalog.LoadCategory(ctx, id)
		if err == nil {
			err = e.Catalog.DeleteCategory(ctx, c)
		}
		if err != nil {
			t.Fatal(err)
		}
	}
	gone, err := e.Catalog.LoadDeletedCategory(ctx, child.ID)
	if err != nil {
		t.Fatal(err)
	}
	_, err = e.Catalog.RestoreCategory(ctx, gone)
	field(t, err, "parent_id", "not_found")
}

func TestArrange(t *testing.T) {
	e := testenv.New(t)
	a, b := category(t, e, catalog.CategoryInput{Name: "A"}), category(t, e, catalog.CategoryInput{Name: "B"})
	p := product(t, e, catalog.ProductInput{SKU: "P", CategoryID: a.ID})
	still := product(t, e, catalog.ProductInput{SKU: "STILL", CategoryID: a.ID})
	out, err := e.Catalog.Arrange(ctx, catalog.ArrangeInput{
		Categories: []catalog.CategoryMove{{ID: b.ID, Version: 1, ParentID: a.ID, Position: 2}},
		Products:   []catalog.ProductMove{{ID: p.ID, Version: 1, CategoryID: b.ID, Position: 7}, {ID: still.ID, Version: 1, CategoryID: a.ID, Position: still.Position}},
	})
	if err != nil || out.Categories[0].Version != 2 || out.Categories[0].ParentID != a.ID || out.Products[0].Position != 7 ||
		out.Products[0].CategoryID != b.ID || out.Products[1].Version != 1 {
		t.Fatalf("arranged %+v %v", out, err)
	}
	if n := len(e.Audits(t, "sales.product.arrange")) + len(e.Audits(t, "sales.category.arrange")); n != 2 {
		t.Fatalf("audit records %d", n)
	}
	for name, c := range map[string]struct {
		in        catalog.ArrangeInput
		want, key string
	}{
		"stale category": {catalog.ArrangeInput{Categories: []catalog.CategoryMove{{ID: b.ID, Version: 1}}}, "concurrent_modification", ""},
		"stale product":  {catalog.ArrangeInput{Products: []catalog.ProductMove{{ID: p.ID, Version: 1}}}, "concurrent_modification", ""},
		"cycle": {catalog.ArrangeInput{Categories: []catalog.CategoryMove{{ID: a.ID, Version: 1, ParentID: b.ID}},
			Products: []catalog.ProductMove{{ID: p.ID, Version: 2}}}, "category_cycle", ""},
		"unknown category": {catalog.ArrangeInput{Categories: []catalog.CategoryMove{{ID: ids.New()}}}, "", "categories[0].id"},
		"unknown product":  {catalog.ArrangeInput{Products: []catalog.ProductMove{{ID: ids.New()}}}, "", "products[0].id"},
		"unknown parent":   {catalog.ArrangeInput{Categories: []catalog.CategoryMove{{ID: a.ID, Version: 1, ParentID: ids.New()}}}, "", "categories[0].parent_id"},
		"unknown target":   {catalog.ArrangeInput{Products: []catalog.ProductMove{{ID: p.ID, Version: 2, CategoryID: ids.New()}}}, "", "products[0].category_id"},
		"twice": {catalog.ArrangeInput{Categories: []catalog.CategoryMove{{ID: a.ID, Version: 1}, {ID: a.ID, Version: 1}},
			Products: []catalog.ProductMove{{ID: p.ID}, {ID: p.ID}}}, "", "products[1].id"},
		"too many": {catalog.ArrangeInput{Categories: make([]catalog.CategoryMove, 300), Products: make([]catalog.ProductMove, 300)}, "", "categories"},
	} {
		_, err := e.Catalog.Arrange(ctx, c.in)
		if pb := problem.From(err); err == nil || c.want != "" && pb.Code != c.want || c.key != "" && pb.Fields[c.key] == "" {
			t.Errorf("%s: %v", name, err)
		}
	}
	// Nothing of the refused arrangements was kept.
	if got, err := e.Catalog.LoadProduct(ctx, p.ID); err != nil || got.Version != 2 || got.CategoryID != b.ID {
		t.Fatalf("product %+v %v", got, err)
	}
}

func TestConcurrentMovesCannotFormACycle(t *testing.T) {
	e := testenv.New(t)
	a, b := category(t, e, catalog.CategoryInput{Name: "A"}), category(t, e, catalog.CategoryInput{Name: "B"})
	var wg sync.WaitGroup
	errs := make([]error, 2)
	for i, m := range []catalog.CategoryMove{{ID: a.ID, Version: 1, ParentID: b.ID}, {ID: b.ID, Version: 1, ParentID: a.ID}} {
		wg.Go(func() {
			_, errs[i] = e.Catalog.Arrange(ctx, catalog.ArrangeInput{Categories: []catalog.CategoryMove{m}})
		})
	}
	wg.Wait()
	if (errs[0] == nil) == (errs[1] == nil) {
		t.Fatalf("exactly one move must win: %v", errs)
	}
}

// TestProductsPageByPosition mixes products stored before positions existed (without the field)
// with equal and different positions.
func TestProductsPageByPosition(t *testing.T) {
	e := testenv.New(t)
	root := category(t, e, catalog.CategoryInput{Name: "Racine"})
	sub := category(t, e, catalog.CategoryInput{Name: "Fille", ParentID: root.ID})
	unset := func(p catalog.Product) {
		if _, err := e.Store.Products.UpdateOne(ctx, mongox.ByID(p.ID), bson.D{{Key: "$unset", Value: bson.D{{Key: "position", Value: ""}}}}); err != nil {
			t.Fatal(err)
		}
	}
	for _, home := range []string{root.ID, ""} {
		var want []catalog.Product
		for i, position := range []int{5, 0, -1, 5, 0, -1, 2, 5, 11} { // -1: an old product
			p := product(t, e, catalog.ProductInput{SKU: fmt.Sprintf("P%d%s", i, home), CategoryID: home, Position: new(max(0, position))})
			if position < 0 {
				unset(p)
			}
			want = append(want, p)
		}
		slices.SortStableFunc(want, func(a, b catalog.Product) int { return a.Position - b.Position }) // created in ID order
		f := catalog.ProductFilter{CategoryID: home}
		if home == "" {
			f = catalog.ProductFilter{CategoryID: catalog.NoCategory, Descendants: true}
		}
		for limit := 1; limit <= len(want)+1; limit++ {
			var got []string
			var after *pagination.Cursor
			for range len(want) + 2 {
				ps, err := e.Catalog.ListProducts(ctx, f, after, limit)
				if err != nil {
					t.Fatal(err)
				}
				if len(ps) == 0 {
					break
				}
				for _, p := range ps {
					got = append(got, p.SKU)
				}
				after = new(f.Cursor(ps[len(ps)-1]))
			}
			var skus []string
			for _, p := range want {
				skus = append(skus, p.SKU)
			}
			if !slices.Equal(got, skus) {
				t.Fatalf("limit %d: %v, want %v", limit, got, skus)
			}
		}
	}
	product(t, e, catalog.ProductInput{SKU: "SUB", CategoryID: sub.ID})
	all, err := e.Catalog.ListProducts(ctx, catalog.ProductFilter{CategoryID: root.ID, Descendants: true}, nil, 50)
	if err != nil || len(all) != 10 || !slices.IsSortedFunc(all, func(a, b catalog.Product) int { return strings.Compare(a.ID, b.ID) }) {
		t.Fatalf("descendants %d %v", len(all), err)
	}
	_, err = e.Catalog.ListProducts(ctx, catalog.ProductFilter{CategoryID: root.ID}, &pagination.Cursor{ID: all[0].ID, Key: "x"}, 5)
	code(t, err, "invalid_cursor")
}

func TestUpdateKeepsThePlaceUnlessGiven(t *testing.T) {
	e := testenv.New(t)
	c := category(t, e, catalog.CategoryInput{Name: "Textile", Position: new(4)})
	p := product(t, e, catalog.ProductInput{SKU: "S", CategoryID: c.ID, Position: new(7)})

	c, err := e.Catalog.UpdateCategory(ctx, c, catalog.CategoryInput{Name: "Textiles"})
	if err != nil || c.Position != 4 {
		t.Fatalf("category = %d, %v; want position 4", c.Position, err)
	}
	in := p.Input()
	in.Position, in.Name = nil, "Sweat"
	if p, err = e.Catalog.UpdateProduct(ctx, p, in); err != nil || p.Position != 7 {
		t.Fatalf("product = %d, %v; want position 7", p.Position, err)
	}
	in.Position = new(0)
	if p, err = e.Catalog.UpdateProduct(ctx, p, in); err != nil || p.Position != 0 {
		t.Fatalf("product = %d, %v; want position 0", p.Position, err)
	}
}

func TestEntriesGoLastWithoutPosition(t *testing.T) {
	e := testenv.New(t)
	a := category(t, e, catalog.CategoryInput{Name: "A", Position: new(4)})
	b := category(t, e, catalog.CategoryInput{Name: "B"})
	c := category(t, e, catalog.CategoryInput{Name: "C", ParentID: a.ID, Position: new(9)})
	if b.Position != 5 || category(t, e, catalog.CategoryInput{Name: "D", ParentID: b.ID}).Position != 0 {
		t.Fatalf("created at %d", b.Position)
	}
	c, err := e.Catalog.UpdateCategory(ctx, c, catalog.CategoryInput{Name: "C2", ParentID: a.ID})
	if err != nil || c.Position != 9 {
		t.Fatalf("kept %d %v", c.Position, err)
	}
	if c, err = e.Catalog.UpdateCategory(ctx, c, catalog.CategoryInput{Name: "C2"}); err != nil || c.Position != 6 {
		t.Fatalf("new parent: %d %v", c.Position, err)
	}

	for _, home := range []string{a.ID, ""} {
		product(t, e, catalog.ProductInput{SKU: "FIRST" + home, CategoryID: home, Position: new(7)})
		if p := product(t, e, catalog.ProductInput{SKU: "NEXT" + home, CategoryID: home}); p.Position != 8 {
			t.Fatalf("product created at %d", p.Position)
		}
	}
	p := product(t, e, catalog.ProductInput{SKU: "MOVED", CategoryID: b.ID, Position: new(3)})
	in := p.Input()
	in.CategoryID = a.ID
	if p, err = e.Catalog.UpdateProduct(ctx, p, in); err != nil || p.Position != 9 {
		t.Fatalf("new category: %d %v", p.Position, err)
	}
	in.CategoryID, in.Position = b.ID, new(2)
	if p, err = e.Catalog.UpdateProduct(ctx, p, in); err != nil || p.Position != 2 {
		t.Fatalf("explicit position: %d %v", p.Position, err)
	}
}

func TestRequiredGroupsCannotNeedThemselves(t *testing.T) {
	e := testenv.New(t)
	need := func(id string) []catalog.OptionGroup { return []catalog.OptionGroup{{CategoryID: id, Required: true}} }
	root := category(t, e, catalog.CategoryInput{Name: "Broderies"})
	child := category(t, e, catalog.CategoryInput{Name: "Dos", ParentID: root.ID})
	const group = "option_groups[0].category_id"
	for name, id := range map[string]string{"itself": root.ID, "a child, which inherits the group": child.ID} {
		if _, err := e.Catalog.UpdateCategory(ctx, root, catalog.CategoryInput{Name: "Broderies", OptionGroups: need(id)}); problem.From(err).Fields[group] != "self_required" {
			t.Errorf("%s: %v", name, err)
		}
	}
	_, err := e.Catalog.CreateCategory(ctx, catalog.CategoryInput{Name: "Citations", ParentID: child.ID, OptionGroups: need(root.ID)})
	field(t, err, group, "self_required")
	in := catalog.ProductInput{SKU: "A", Name: "A", Kind: catalog.KindGood, VATRateBP: 2000, CategoryID: child.ID, OptionGroups: need(root.ID)}
	_, err = e.Catalog.CreateProduct(ctx, in)
	field(t, err, group, "self_required")

	// Nor by a move.
	in.CategoryID = ""
	p := product(t, e, in)
	_, err = e.Catalog.Arrange(ctx, catalog.ArrangeInput{Products: []catalog.ProductMove{{ID: p.ID, Version: 1, CategoryID: child.ID}}})
	field(t, err, "products[0].category_id", "self_required")
	sweats := category(t, e, catalog.CategoryInput{Name: "Sweats", OptionGroups: need(root.ID)})
	_, err = e.Catalog.Arrange(ctx, catalog.ArrangeInput{Categories: []catalog.CategoryMove{{ID: root.ID, Version: 1, ParentID: sweats.ID}}})
	field(t, err, "categories[0].parent_id", "self_required")
	_, err = e.Catalog.UpdateCategory(ctx, root, catalog.CategoryInput{Name: "Broderies", ParentID: sweats.ID})
	field(t, err, "parent_id", "self_required")
	// Unless the options say they do not need any.
	free := catalog.CategoryInput{Name: "Broderies", ParentID: sweats.ID, OptionGroups: []catalog.OptionGroup{{CategoryID: root.ID}}}
	if _, err = e.Catalog.UpdateCategory(ctx, root, free); err != nil {
		t.Fatal(err)
	}
}

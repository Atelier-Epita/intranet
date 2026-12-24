package catalog_test

import (
	"context"
	"testing"

	"github.com/Atelier-Epita/intranet/pkg/ids"
	"github.com/Atelier-Epita/intranet/pkg/pagination"
	"github.com/Atelier-Epita/intranet/pkg/problem"
	"github.com/Atelier-Epita/intranet/pkg/testkit"
	"github.com/Atelier-Epita/intranet/services/sales/internal/catalog"
	"github.com/Atelier-Epita/intranet/services/sales/internal/testenv"
)

var ctx = testkit.As(testenv.Seller)

func code(t *testing.T, err error, want string) {
	t.Helper()
	if got := problem.From(err).Code; err == nil || got != want {
		t.Fatalf("error %v (code %q), want %q", err, got, want)
	}
}

func field(t *testing.T, err error, key, want string) {
	t.Helper()
	if got := problem.From(err).Fields[key]; got != want {
		t.Fatalf("field %s = %q, want %q (%v)", key, got, want, err)
	}
}

func clothing(t *testing.T, e *testenv.Env) catalog.Category {
	t.Helper()
	c, err := e.Catalog.CreateCategory(ctx, catalog.CategoryInput{Name: "Vêtements", Attributes: catalog.Schema{
		{Key: "size", Label: "Taille", Type: catalog.AttrEnum, Required: true, Options: []string{"S", "M", "L"}},
		{Key: "colour", Label: "Couleur", Type: catalog.AttrText},
	}})
	if err != nil {
		t.Fatal(err)
	}
	return c
}

func poloInput(categoryID string) catalog.ProductInput {
	return catalog.ProductInput{
		SKU: "polo", Name: "Polo vierge", Kind: catalog.KindGood, PriceCents: 1200, VATRateBP: 2000, Active: true,
		CategoryID: categoryID, VariantAxes: []string{"size"},
		Variants: []catalog.Variant{{SKU: "polo-s", Values: map[string]string{"size": "S"}, Active: true}},
	}
}

func TestCategories(t *testing.T) {
	e := testenv.New(t)
	c := clothing(t, e)
	if c.Version != 1 || c.CreatedBy != testenv.Seller || len(e.Audits(t, "sales.category.create")) != 1 ||
		len(e.Published(t, "sales.category.v1", "sales.category.created")) != 1 {
		t.Fatalf("create: %+v", c)
	}
	_, err := e.Catalog.CreateCategory(ctx, catalog.CategoryInput{Name: "vetements"})
	code(t, err, "category_exists")
	if found, err := e.Catalog.FindCategoryByName(ctx, " VÊTEMENTS "); err != nil || found.ID != c.ID {
		t.Fatalf("find by name: %v", err)
	}

	p, err := e.Catalog.CreateProduct(ctx, poloInput(c.ID))
	if err != nil {
		t.Fatal(err)
	}
	_, err = e.Catalog.UpdateCategory(ctx, c, catalog.CategoryInput{Name: "Vêtements", Attributes: catalog.Schema{
		{Key: "size", Label: "Taille", Type: catalog.AttrEnum, Options: []string{"M", "L"}}}})
	code(t, err, "schema_breaks_products")
	c, err = e.Catalog.UpdateCategory(ctx, c, catalog.CategoryInput{Name: "Textile", Attributes: append(c.Attributes,
		catalog.Attribute{Key: "fabric", Label: "Matière", Type: catalog.AttrText})})
	if err != nil || c.Version != 2 || len(c.Attributes) != 3 {
		t.Fatalf("update: %+v %v", c, err)
	}
	_, err = e.Catalog.UpdateCategory(ctx, catalog.Category{ID: c.ID, Version: 1}, catalog.CategoryInput{Name: "Old", Attributes: c.Attributes})
	code(t, err, "concurrent_modification")
	code(t, e.Catalog.DeleteCategory(ctx, c), "category_in_use")

	if err := e.Catalog.DeleteProduct(ctx, p); err != nil {
		t.Fatal(err)
	}
	if err := e.Catalog.DeleteCategory(ctx, c); err != nil {
		t.Fatal(err)
	}
	_, err = e.Catalog.LoadCategory(ctx, c.ID)
	code(t, err, "category_not_found")
	if live, _ := e.Catalog.ListCategories(ctx, false, "", 10); len(live) != 0 {
		t.Fatalf("deleted category listed: %v", live)
	}
	if trash, _ := e.Catalog.ListCategories(ctx, true, "", 10); len(trash) != 1 {
		t.Fatalf("trash: %v", trash)
	}
	reused, err := e.Catalog.CreateCategory(ctx, catalog.CategoryInput{Name: "Textile"})
	if err != nil {
		t.Fatal("name of a deleted category not released:", err)
	}
	deleted, err := e.Catalog.LoadDeletedCategory(ctx, c.ID)
	if err != nil {
		t.Fatal(err)
	}
	_, err = e.Catalog.RestoreCategory(ctx, deleted)
	code(t, err, "category_exists")
	if err := e.Catalog.DeleteCategory(ctx, reused); err != nil {
		t.Fatal(err)
	}
	if c, err = e.Catalog.RestoreCategory(ctx, deleted); err != nil || c.DeletedAt != nil {
		t.Fatalf("restore: %+v %v", c, err)
	}
	_, err = e.Catalog.LoadDeletedCategory(ctx, c.ID)
	code(t, err, "category_not_found")
}

func TestProducts(t *testing.T) {
	e := testenv.New(t)
	c := clothing(t, e)
	p, err := e.Catalog.CreateProduct(ctx, poloInput(c.ID))
	if err != nil {
		t.Fatal(err)
	}
	if p.SKU != "POLO" || p.Variants[0].SKU != "POLO-S" || len(e.Published(t, "sales.product.v1", "sales.product.created")) != 1 {
		t.Fatalf("create: %+v", p)
	}
	dup := poloInput(c.ID)
	dup.SKU, dup.Variants = "other", []catalog.Variant{{SKU: "POLO-S", Values: map[string]string{"size": "S"}}}
	_, err = e.Catalog.CreateProduct(ctx, dup)
	code(t, err, "product_exists")

	bad := poloInput(ids.New())
	bad.SKU = "bad-cat"
	_, err = e.Catalog.CreateProduct(ctx, bad)
	field(t, err, "category_id", "not_found")
	bad = poloInput("")
	bad.SKU = "no-cat"
	_, err = e.Catalog.CreateProduct(ctx, bad)
	field(t, err, "variant_axes[0]", "invalid")

	in := p.Input()
	in.Variants = append(in.Variants, catalog.Variant{SKU: "POLO-M", Values: map[string]string{"size": "M"}, Pricing: catalog.PriceRule{Mode: catalog.PriceFixed, Value: 1400}})
	in.Tasks = []catalog.TaskTemplate{{Name: "Broder", Mode: catalog.TaskPerUnit}}
	if p, err = e.Catalog.UpdateProduct(ctx, p, in); err != nil || p.Version != 2 || len(p.Variants) != 2 {
		t.Fatalf("update: %+v %v", p, err)
	}
	if found, err := e.Catalog.FindProductBySKU(ctx, "POLO-M"); err != nil || found.ID != p.ID {
		t.Fatalf("find by variant sku: %v", err)
	}

	other, err := e.Catalog.CreateProduct(ctx, catalog.ProductInput{SKU: "CAP", Name: "Casquette brodée", Kind: catalog.KindGood, PriceCents: 900, VATRateBP: 2000})
	if err != nil {
		t.Fatal(err)
	}
	active := true
	for q, want := range map[catalog.ProductFilter]int{
		{}: 2, {Query: "polo"}: 1, {Query: "brod"}: 1, {Query: "polo-m"}: 1, {CategoryID: c.ID}: 1,
		{Kind: catalog.KindService}: 0, {Active: &active}: 1,
	} {
		if got, err := e.Catalog.ListProducts(ctx, q, nil, 10); err != nil || len(got) != want {
			t.Errorf("list %+v: %d products, want %d (%v)", q, len(got), want, err)
		}
	}
	first, last := min(p.ID, other.ID), max(p.ID, other.ID)
	if page, _ := e.Catalog.ListProducts(ctx, catalog.ProductFilter{}, &pagination.Cursor{ID: first}, 10); len(page) != 1 || page[0].ID != last {
		t.Fatalf("cursor page: %v", page)
	}

	if err := e.Catalog.DeleteProduct(ctx, p); err != nil {
		t.Fatal(err)
	}
	_, err = e.Catalog.LoadProduct(ctx, p.ID)
	code(t, err, "product_not_found")
	_, err = e.Catalog.FindProductBySKU(ctx, "POLO")
	code(t, err, "product_not_found")
	deleted, err := e.Catalog.LoadDeletedProduct(ctx, p.ID)
	if err != nil {
		t.Fatal(err)
	}
	_, err = e.Catalog.LoadDeletedProduct(ctx, other.ID)
	code(t, err, "product_not_found")
	if p, err = e.Catalog.RestoreProduct(ctx, deleted); err != nil || p.DeletedAt != nil {
		t.Fatalf("restore: %v", err)
	}
	if len(e.Audits(t, "sales.product.restore")) != 1 {
		t.Fatal("restore not audited")
	}
	if err := e.Catalog.CheckInput(ctx, "", poloInput(c.ID)); err != nil {
		t.Fatal("check input:", err)
	}
}

func TestBundles(t *testing.T) {
	e := testenv.New(t)
	c := clothing(t, e)
	blank, err := e.Catalog.CreateProduct(ctx, poloInput(c.ID))
	if err != nil {
		t.Fatal(err)
	}
	design, err := e.Catalog.CreateProduct(ctx, catalog.ProductInput{SKU: "DOS", Name: "Broderie dos", Kind: catalog.KindDesign, PriceCents: 800, VATRateBP: 2000})
	if err != nil {
		t.Fatal(err)
	}
	bundleIn := catalog.ProductInput{SKU: "POLO-BRODE", Name: "Polo brodé", Kind: catalog.KindGood, VATRateBP: 2000,
		Components: []catalog.Component{{ProductID: blank.ID, VariantSKU: "polo-s", Quantity: 1}, {ProductID: design.ID, Quantity: 1}}}
	bundle, err := e.Catalog.CreateProduct(ctx, bundleIn)
	if err != nil || !bundle.IsBundle() {
		t.Fatalf("bundle: %v", err)
	}
	nested := catalog.ProductInput{SKU: "PACK", Name: "Pack", Kind: catalog.KindGood, VATRateBP: 2000,
		Components: []catalog.Component{{ProductID: bundle.ID, Quantity: 2}, {ProductID: ids.New(), Quantity: 1}, {ProductID: design.ID, VariantSKU: "X", Quantity: 1}}}
	_, err = e.Catalog.CreateProduct(ctx, nested)
	field(t, err, "components[0].product_id", "nested_bundle")
	field(t, err, "components[1].product_id", "not_found")
	field(t, err, "components[2].variant_sku", "not_found")

	in := design.Input()
	in.Components = []catalog.Component{{ProductID: blank.ID, Quantity: 1}}
	_, err = e.Catalog.UpdateProduct(ctx, design, in)
	field(t, err, "components", "used_in_bundle")
	code(t, e.Catalog.DeleteProduct(ctx, blank), "product_in_bundle")

	if err := e.Catalog.DeleteProduct(ctx, bundle); err != nil {
		t.Fatal(err)
	}
	if err := e.Catalog.DeleteProduct(ctx, blank); err != nil {
		t.Fatal(err)
	}
	deleted, _ := e.Catalog.LoadDeletedProduct(ctx, bundle.ID)
	_, err = e.Catalog.RestoreProduct(ctx, deleted)
	field(t, err, "components[0].product_id", "not_found")
}

func TestBulkAndPurge(t *testing.T) {
	e := testenv.New(t)
	c := clothing(t, e)
	a, _ := e.Catalog.CreateProduct(ctx, catalog.ProductInput{SKU: "A", Name: "A", Kind: catalog.KindService, VATRateBP: 2000, Active: true})
	b, _ := e.Catalog.CreateProduct(ctx, catalog.ProductInput{SKU: "B", Name: "B", Kind: catalog.KindService, VATRateBP: 2000, Active: true})
	missing := ids.New()
	res := e.Catalog.BulkProducts(ctx, catalog.BulkInput{IDs: []string{a.ID, b.ID, missing}, Action: catalog.BulkDeactivate})
	if !res[0].OK || !res[1].OK || res[2].OK || res[2].Code != "product_not_found" {
		t.Fatalf("deactivate: %+v", res)
	}
	if p, _ := e.Catalog.LoadProduct(ctx, a.ID); p.Active {
		t.Fatal("not deactivated")
	}
	res = e.Catalog.BulkProducts(ctx, catalog.BulkInput{IDs: []string{a.ID}, Action: catalog.BulkSetCategory, CategoryID: c.ID})
	if !res[0].OK {
		t.Fatalf("set category: %+v", res)
	}
	if res = e.Catalog.BulkProducts(ctx, catalog.BulkInput{IDs: []string{a.ID}, Action: catalog.BulkActivate}); !res[0].OK {
		t.Fatalf("activate: %+v", res)
	}
	res = e.Catalog.BulkProducts(ctx, catalog.BulkInput{IDs: []string{a.ID, b.ID}, Action: catalog.BulkDelete})
	if !res[0].OK || !res[1].OK {
		t.Fatalf("delete: %+v", res)
	}
	if res = e.Catalog.BulkProducts(ctx, catalog.BulkInput{IDs: []string{b.ID}, Action: catalog.BulkRestore}); !res[0].OK {
		t.Fatalf("restore: %+v", res)
	}
	if !(catalog.BulkInput{Action: catalog.BulkRestore}).Destructive() || (catalog.BulkInput{Action: catalog.BulkActivate}).Destructive() {
		t.Fatal("destructive actions")
	}

	if n, err := e.Catalog.PurgeDue(context.Background()); err != nil || n != 0 {
		t.Fatalf("early purge: %d %v", n, err)
	}
	e.Clock.Advance(testenv.PurgeDelay + 1)
	n, err := e.Catalog.PurgeDue(context.Background())
	if err != nil || n != 1 {
		t.Fatalf("purge: %d %v", n, err)
	}
	if _, err := e.Catalog.LoadDeletedProduct(ctx, a.ID); problem.From(err).Status != 404 {
		t.Fatal("purged product still stored")
	}
	if len(e.Audits(t, "sales.product.purge")) != 1 {
		t.Fatal("purge not audited")
	}
}

func TestAssets(t *testing.T) {
	e := testenv.New(t)
	p, err := e.Catalog.CreateProduct(ctx, catalog.ProductInput{SKU: "DOS", Name: "Dos", Kind: catalog.KindDesign, VATRateBP: 2000})
	if err != nil {
		t.Fatal(err)
	}
	file := ids.New()
	a, err := e.Catalog.CreateAsset(ctx, p, catalog.AssetInput{FileID: file, Name: "dos.dst", Role: catalog.RoleDesign})
	if err != nil || a.Scope != catalog.ScopeOrder || a.OwnerID != p.ID {
		t.Fatalf("create: %+v %v", a, err)
	}
	recs := e.Audits(t, "sales.asset.create")
	if len(recs) != 1 {
		t.Fatalf("audit: %+v", recs)
	}
	_, err = e.Catalog.CreateAsset(ctx, p, catalog.AssetInput{FileID: "x", Name: "x", Role: catalog.RoleDesign})
	field(t, err, "file_id", "format")
	if a, err = e.Catalog.UpdateAsset(ctx, p, a, catalog.AssetInput{Name: "Dos v2", Role: catalog.RoleDesign, Scope: catalog.ScopeUnit}); err != nil ||
		a.Scope != catalog.ScopeUnit || a.FileID != file {
		t.Fatalf("update: %+v %v", a, err)
	}
	other, _ := e.Catalog.CreateProduct(ctx, catalog.ProductInput{SKU: "O", Name: "O", Kind: catalog.KindDesign, VATRateBP: 2000})
	_, err = e.Catalog.LoadAsset(ctx, other, a.ID)
	code(t, err, "asset_not_found")
	if list, err := e.Catalog.ListAssets(ctx, p, "", 10); err != nil || len(list) != 1 {
		t.Fatalf("list: %v %v", list, err)
	}
	if err := e.Catalog.DeleteAsset(ctx, a); err != nil {
		t.Fatal(err)
	}
	if list, _ := e.Catalog.ListAssets(ctx, p, "", 10); len(list) != 0 {
		t.Fatal("deleted asset listed")
	}
}

package catalog_test

import (
	"testing"

	"go.mongodb.org/mongo-driver/v2/bson"

	"github.com/Atelier-Epita/intranet/pkg/ids"
	"github.com/Atelier-Epita/intranet/services/sales/internal/catalog"
	"github.com/Atelier-Epita/intranet/services/sales/internal/testenv"
)

func TestPricesFollowTheCategories(t *testing.T) {
	e := testenv.New(t)
	percent := func(bp int64) catalog.Defaults {
		return catalog.Defaults{Pricing: catalog.PriceRule{Mode: catalog.PricePercent, Value: bp}, CostVATRateBP: new(2000)}
	}
	root := category(t, e, catalog.CategoryInput{Name: "Textile", Defaults: percent(5000), Attributes: catalog.Schema{
		{Key: "size", Label: "Taille", Type: catalog.AttrEnum, Options: []string{"L", "XXXL"}, Variant: true}}})
	sub := category(t, e, catalog.CategoryInput{Name: "Sweats", ParentID: root.ID})
	in := catalog.ProductInput{SKU: "SWEAT", Name: "Sweat", Kind: catalog.KindGood, VATRateBP: 2000, CategoryID: sub.ID, Active: true,
		Pricing: catalog.PriceRule{Mode: catalog.PriceInherit}, CostCents: new(int64(978)), CostVATRateBP: 2000,
		SupplierURL: "https://shop.example/sweat", VariantAxes: []string{"size"},
		AttributeOptions: map[string][]string{"size": {"L", "XXXL", "5XL"}, "gone": {"x"}},
		Variants: []catalog.Variant{
			{SKU: "SWEAT-L", Values: map[string]string{"size": "L"}, Active: true},
			{SKU: "SWEAT-5XL", Values: map[string]string{"size": "5XL"}, CostCents: new(int64(1007)), Active: true},
		}}
	p := product(t, e, in)
	if p.PriceCents != 1761 || p.Variants[1].PriceCents != 1812 || len(p.AttributeOptions) != 1 {
		t.Fatalf("created: %+v", p)
	}
	// The rule of the closest category applies at once to the existing products.
	sub, err := e.Catalog.UpdateCategory(ctx, sub, catalog.CategoryInput{Name: "Sweats", ParentID: root.ID, Defaults: percent(10000)})
	if err != nil {
		t.Fatal(err)
	}
	if p, err = e.Catalog.LoadProduct(ctx, p.ID); err != nil || p.PriceCents != 2348 || p.Variants[1].PriceCents != 2416 {
		t.Fatalf("after the category: %+v %v", p, err)
	}
	if ps, err := e.Catalog.ListProducts(ctx, catalog.ProductFilter{Query: "5xl"}, nil, 10); err != nil || len(ps) != 1 || ps[0].PriceCents != 2348 {
		t.Fatalf("listed: %+v %v", ps, err)
	}
	out, err := e.Catalog.Arrange(ctx, catalog.ArrangeInput{Products: []catalog.ProductMove{{ID: p.ID, Version: p.Version, CategoryID: root.ID}}})
	if err != nil || out.Products[0].PriceCents != 1761 {
		t.Fatalf("moved: %+v %v", out, err)
	}
	in.SKU, in.CategoryID, in.Variants, in.VariantAxes, in.SupplierURL = "OTHER", "", nil, nil, "javascript:alert(1)"
	_, err = e.Catalog.CreateProduct(ctx, in)
	field(t, err, "pricing.mode", "no_category_pricing")
	field(t, err, "supplier_url", "url")

	a, err := e.Catalog.CreateAsset(ctx, p, catalog.AssetInput{FileID: ids.New(), Name: "5XL", Role: catalog.RoleReference, Values: map[string]string{"size": "5XL"}})
	if err != nil || a.Values["size"] != "5XL" {
		t.Fatalf("asset: %+v %v", a, err)
	}
	if a, err = e.Catalog.UpdateAsset(ctx, p, a, catalog.AssetInput{Name: "Dos", Role: catalog.RoleReference}); err != nil || len(a.Values) != 1 {
		t.Fatalf("variants of the asset lost: %+v %v", a, err)
	}
	if a, err = e.Catalog.UpdateAsset(ctx, p, a, catalog.AssetInput{Name: "Dos", Role: catalog.RoleReference, Values: map[string]string{}}); err != nil || len(a.Values) != 0 {
		t.Fatalf("variants of the asset kept: %+v %v", a, err)
	}
}

func TestMigratePriceDeltas(t *testing.T) {
	e := testenv.New(t)
	p := product(t, e, poloInput(clothing(t, e).ID))
	former := bson.A{
		bson.M{"sku": "POLO-S", "values": bson.M{"size": "S"}, "price_delta_cents": int64(0), "active": true},
		bson.M{"sku": "POLO-L", "values": bson.M{"size": "L"}, "price_delta_cents": int64(200), "active": true},
	}
	if _, err := e.Store.Products.UpdateOne(ctx, bson.M{"_id": p.ID}, bson.M{"$set": bson.M{"variants": former}, "$unset": bson.M{"pricing": ""}}); err != nil {
		t.Fatal(err)
	}
	if n, err := e.Catalog.MigratePriceDeltas(ctx); err != nil || n != 1 {
		t.Fatalf("migrated %d: %v", n, err)
	}
	p, err := e.Catalog.LoadProduct(ctx, p.ID)
	if err != nil || p.Pricing.Mode != catalog.PriceFixed || p.Variants[0].PriceCents != 1200 || p.Variants[0].Pricing.Mode != catalog.PriceInherit ||
		p.Variants[1].PriceCents != 1400 || p.Variants[1].Values["size"] != "L" {
		t.Fatalf("prices changed: %+v %v", p, err)
	}
	if n, err := e.Catalog.MigratePriceDeltas(ctx); err != nil || n != 0 {
		t.Fatalf("migrated twice %d: %v", n, err)
	}
}

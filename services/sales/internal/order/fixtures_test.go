package order_test

import (
	"testing"

	"github.com/Atelier-Epita/intranet/pkg/ids"
	"github.com/Atelier-Epita/intranet/pkg/problem"
	"github.com/Atelier-Epita/intranet/pkg/testkit"
	"github.com/Atelier-Epita/intranet/services/sales/internal/catalog"
	"github.com/Atelier-Epita/intranet/services/sales/internal/order"
	"github.com/Atelier-Epita/intranet/services/sales/internal/promotion"
	"github.com/Atelier-Epita/intranet/services/sales/internal/testenv"
)

var ctx = testkit.As(testenv.Seller)

// shop holds the catalogue every order test sells from.
type shop struct {
	*testenv.Env
	Category catalog.Category
	// Polo has the variants POLO-M (12 €) and POLO-L (14 €); Embroidery is a service (8 €);
	// Pack bundles one POLO-M and one embroidery (30 €).
	Polo, Embroidery, Pack catalog.Product
}

func newShop(t *testing.T) *shop {
	t.Helper()
	e := testenv.New(t)
	s := &shop{Env: e}
	var err error
	s.Category, err = e.Catalog.CreateCategory(ctx, catalog.CategoryInput{Name: "Vêtements", Attributes: catalog.Schema{
		{Key: "size", Label: "Taille", Type: catalog.AttrEnum, Required: true, Options: []string{"S", "M", "L"}},
		{Key: "colour", Label: "Couleur", Type: catalog.AttrText},
		{Key: "organic", Label: "Bio", Type: catalog.AttrBool},
	}})
	if err != nil {
		t.Fatal(err)
	}
	s.Polo = s.product(t, catalog.ProductInput{SKU: "POLO", Name: "Polo vierge", Kind: catalog.KindGood, Unit: "pièce", PriceCents: 1200,
		VATRateBP: 2000, Active: true, CategoryID: s.Category.ID, VariantAxes: []string{"size"}, Variants: []catalog.Variant{
			{SKU: "POLO-M", Values: map[string]string{"size": "M"}, Active: true},
			{SKU: "POLO-L", Values: map[string]string{"size": "L"}, Pricing: catalog.PriceRule{Mode: catalog.PriceFixed, Value: 1400}, Active: true, InventoryItemID: ids.New()},
			{SKU: "POLO-S", Values: map[string]string{"size": "S"}, Active: false},
		}})
	s.Embroidery = s.product(t, catalog.ProductInput{SKU: "BRODERIE", Name: "Broderie", Kind: catalog.KindService, PriceCents: 800, VATRateBP: 2000, Active: true})
	s.Pack = s.product(t, catalog.ProductInput{SKU: "PACK", Name: "Pack club", Kind: catalog.KindGood, PriceCents: 3000, VATRateBP: 2000, Active: true,
		Components: []catalog.Component{{ProductID: s.Polo.ID, VariantSKU: "POLO-M", Quantity: 1}, {ProductID: s.Embroidery.ID, Quantity: 2}}})
	return s
}

func (s *shop) product(t *testing.T, in catalog.ProductInput) catalog.Product {
	t.Helper()
	p, err := s.Catalog.CreateProduct(ctx, in)
	if err != nil {
		t.Fatal(err)
	}
	return p
}

func ptr[T any](v T) *T { return &v }

// poloLine sells qty polos of a variant.
func (s *shop) poloLine(sku string, qty int64) order.LineInput {
	return order.LineInput{ProductID: s.Polo.ID, VariantSKU: sku, Quantity: qty}
}

func (s *shop) input(lines ...order.LineInput) order.Input {
	return order.Input{SiteID: "paris", CustomerID: testenv.Customer, Subject: "Tenues du club", Lines: lines}
}

// create stores a draft order.
func (s *shop) create(t *testing.T, in order.Input) order.Order {
	t.Helper()
	o, err := s.Orders.Prepare(ctx, in)
	if err == nil {
		o, err = s.Orders.Create(ctx, o)
	}
	if err != nil {
		t.Fatalf("create: %v", err)
	}
	return o
}

// confirmed stores and confirms an order.
func (s *shop) confirmed(t *testing.T, in order.Input) order.Order {
	t.Helper()
	o, err := s.Orders.ChangeStatus(ctx, s.create(t, in), order.StatusConfirmed)
	if err != nil {
		t.Fatal(err)
	}
	return o
}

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

// promo stores a promotion and returns its code-less reference.
func (s *shop) promo(t *testing.T, in promotion.Input) promotion.Promotion {
	t.Helper()
	if in.Name == "" {
		in.Name = "Promo"
	}
	in.Active = true
	p, err := s.Promotions.Create(ctx, in)
	if err != nil {
		t.Fatal(err)
	}
	return p
}

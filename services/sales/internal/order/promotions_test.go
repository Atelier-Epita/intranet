package order_test

import (
	"testing"

	"github.com/Atelier-Epita/intranet/services/sales/internal/catalog"
	"github.com/Atelier-Epita/intranet/services/sales/internal/order"
	"github.com/Atelier-Epita/intranet/services/sales/internal/promotion"
)

func TestPromotionsAreAppliedAndAudited(t *testing.T) {
	s := newShop(t)
	ten := s.promo(t, promotion.Input{Name: "Rentrée", Code: "RENTREE", Kind: promotion.KindPercent, Value: 1000, Scope: promotion.ScopeOrder})
	in := s.input(s.poloLine("POLO-M", 10), order.LineInput{ProductID: s.Embroidery.ID, Quantity: 1})
	in.Promotions = []order.PromotionInput{{Code: " rentree "}}
	o := s.create(t, in)
	if len(o.Promotions) != 1 || o.Promotions[0].PromotionID != ten.ID || o.Promotions[0].Cents != 1280 || o.Totals.GoodsCents != 12800 ||
		o.Totals.DiscountCents != 1280 || o.Totals.NetCents != 11520 || o.Lines[0].DiscountCents != 1200 || o.Lines[1].DiscountCents != 80 {
		t.Fatalf("promotion %+v totals %+v lines %+v", o.Promotions, o.Totals, o.Lines)
	}
	if got := s.Audits(t, "sales.promotion.apply"); len(got) != 1 {
		t.Fatalf("applications audited: %d", len(got))
	}
	in.Promotions = []order.PromotionInput{{PromotionID: ten.ID}}
	o, err := s.Orders.Update(ctx, o, in)
	if err != nil || len(o.Promotions) != 1 || len(s.Audits(t, "sales.promotion.apply")) != 1 {
		t.Fatalf("keeping the promotion is not a new application: %v", err)
	}

	in.Lines[0].Quantity = 20
	o, err = s.Orders.Update(ctx, o, in)
	if err != nil || o.Totals.DiscountCents != 2480 {
		t.Fatalf("repriced on the new quantities: %v %+v", err, o.Totals)
	}
	in.Promotions = nil
	if o, err = s.Orders.Update(ctx, o, in); err != nil || o.Totals.DiscountCents != 0 || o.Lines[0].DiscountCents != 0 {
		t.Fatalf("promotion removed: %v %+v", err, o.Totals)
	}
}

func TestPromotionSnapshotSurvivesEditsAndDeletion(t *testing.T) {
	s := newShop(t)
	p := s.promo(t, promotion.Input{Name: "Flash", Kind: promotion.KindFixed, Value: 500, Scope: promotion.ScopeOrder})
	in := s.input(s.poloLine("POLO-M", 2))
	in.Promotions = []order.PromotionInput{{PromotionID: p.ID}}
	o := s.create(t, in)
	if o.Totals.DiscountCents != 500 {
		t.Fatalf("fixed discount %+v", o.Totals)
	}
	if err := s.Promotions.Delete(ctx, p); err != nil {
		t.Fatal(err)
	}
	in.Subject = "Nouveau sujet"
	o, err := s.Orders.Update(ctx, o, in)
	if err != nil || len(o.Promotions) != 1 || o.Totals.DiscountCents != 500 {
		t.Fatalf("a deleted promotion stays on the orders using it: %v %+v", err, o.Promotions)
	}
	other := s.create(t, s.input(s.poloLine("POLO-M", 2)))
	in.Promotions = []order.PromotionInput{{PromotionID: p.ID}}
	field(t, mustFail(s.Orders.Update(ctx, other, in)), "promotions[0]", "inactive")
}

func TestPromotionRules(t *testing.T) {
	s := newShop(t)
	ended := s.promo(t, promotion.Input{Name: "Fini", Kind: promotion.KindPercent, Value: 500, Scope: promotion.ScopeOrder, EndsOn: "2026-12-01"})
	future := s.promo(t, promotion.Input{Name: "Bientôt", Kind: promotion.KindPercent, Value: 500, Scope: promotion.ScopeOrder, StartsOn: "2027-01-01"})
	off := s.promo(t, promotion.Input{Name: "Off", Kind: promotion.KindPercent, Value: 500, Scope: promotion.ScopeOrder})
	deactivated := promotion.Input{Name: "Off", Kind: promotion.KindPercent, Value: 500, Scope: promotion.ScopeOrder}
	if _, err := s.Promotions.Update(ctx, off, deactivated); err != nil {
		t.Fatal(err)
	}
	big := s.promo(t, promotion.Input{Name: "Gros", Kind: promotion.KindPercent, Value: 500, Scope: promotion.ScopeOrder, MinOrderCents: 100_000,
		Stacking: promotion.Cumulative})
	small := s.promo(t, promotion.Input{Name: "Petit", Kind: promotion.KindPercent, Value: 500, Scope: promotion.ScopeOrder, Stacking: promotion.Cumulative})
	excl := s.promo(t, promotion.Input{Name: "Seul", Kind: promotion.KindPercent, Value: 500, Scope: promotion.ScopeOrder})

	apply := func(refs ...order.PromotionInput) error {
		in := s.input(s.poloLine("POLO-M", 2))
		in.Promotions = refs
		return mustFail(s.Orders.Prepare(ctx, in))
	}
	field(t, apply(order.PromotionInput{PromotionID: ended.ID}), "promotions[0]", "expired")
	field(t, apply(order.PromotionInput{PromotionID: future.ID}), "promotions[0]", "not_started")
	field(t, apply(order.PromotionInput{PromotionID: off.ID}), "promotions[0]", "inactive")
	field(t, apply(order.PromotionInput{PromotionID: big.ID}), "promotions[0]", "min_order")
	field(t, apply(order.PromotionInput{PromotionID: small.ID}, order.PromotionInput{PromotionID: excl.ID}), "promotions[1]", "exclusive")
	field(t, apply(order.PromotionInput{PromotionID: small.ID}, order.PromotionInput{PromotionID: small.ID}), "promotions[1]", "duplicate")
	field(t, apply(order.PromotionInput{PromotionID: "nope"}), "promotions[0].promotion_id", "invalid")
	if err := apply(order.PromotionInput{PromotionID: small.ID}); err != nil {
		t.Fatalf("cumulative alone: %v", err)
	}
}

func TestLineScopedAndProductPromotions(t *testing.T) {
	s := newShop(t)
	line := s.promo(t, promotion.Input{Name: "Sur la ligne", Kind: promotion.KindPercent, Value: 5000, Scope: promotion.ScopeLine, Stacking: promotion.Cumulative})
	product := s.promo(t, promotion.Input{Name: "Sur les polos", Kind: promotion.KindFixed, Value: 1000, Scope: promotion.ScopeProduct,
		ProductIDs: []string{s.Polo.ID}, Stacking: promotion.Cumulative})
	category := s.promo(t, promotion.Input{Name: "Textile", Kind: promotion.KindPercent, Value: 1000, Scope: promotion.ScopeCategory,
		CategoryIDs: []string{s.Category.ID}, Stacking: promotion.Cumulative})
	in := s.input(s.poloLine("POLO-M", 10), order.LineInput{ProductID: s.Embroidery.ID, Quantity: 1}, s.poloLine("POLO-L", 1))
	in.Promotions = []order.PromotionInput{{PromotionID: line.ID, Lines: []int{1}}}
	o := s.create(t, in)
	if o.Totals.DiscountCents != 400 || o.Lines[1].DiscountCents != 400 || o.Lines[0].DiscountCents != 0 || len(o.Promotions[0].LineIDs) != 1 {
		t.Fatalf("line scope %+v", o.Totals)
	}
	in.Promotions = []order.PromotionInput{{PromotionID: line.ID}}
	field(t, mustFail(s.Orders.Prepare(ctx, in)), "promotions[0].line_ids", "required")
	in.Promotions = []order.PromotionInput{{PromotionID: line.ID, Lines: []int{9}}}
	field(t, mustFail(s.Orders.Prepare(ctx, in)), "promotions[0].lines", "invalid")

	in.Promotions = []order.PromotionInput{{PromotionID: product.ID}, {PromotionID: category.ID}}
	o = s.create(t, in)
	// 10 € over 12 000 + 1 400 cents of polos, then 10 % of what is left of them.
	if o.Lines[1].DiscountCents != 0 || o.Promotions[0].Cents != 1000 || o.Promotions[1].Cents != 1240 || o.Totals.DiscountCents != 2240 {
		t.Fatalf("product then category %+v totals %+v", o.Promotions, o.Totals)
	}
	if lines := len(o.Promotions[0].Allocations); lines != 2 {
		t.Fatalf("allocations %+v", o.Promotions[0].Allocations)
	}
}

func TestCategoryPromotionCoversDescendants(t *testing.T) {
	s := newTree(t)
	p := s.promo(t, promotion.Input{Name: "Broderies", Kind: promotion.KindPercent, Value: 1000, Scope: promotion.ScopeCategory,
		CategoryIDs: []string{s.Embroideries.ID}})
	discounts := func(o order.Order, want ...int64) {
		t.Helper()
		var total int64
		for i, w := range want {
			total += w
			if o.Lines[i].DiscountCents != w {
				t.Fatalf("line %d discount %d, want %d", i, o.Lines[i].DiscountCents, w)
			}
		}
		if len(o.Lines) != len(want) || o.Totals.DiscountCents != total {
			t.Fatalf("%d lines, discount %d, want %d", len(o.Lines), o.Totals.DiscountCents, total)
		}
	}
	// The sweatshirt and the thread are outside; the quote is in the category, the back in its child.
	in := s.input(s.sweats(2))
	in.Promotions = []order.PromotionInput{{PromotionID: p.ID}}
	discounts(s.create(t, in), 0, 160, 0, 240)

	in.Lines = []order.LineInput{{ProductID: s.Quote.ID, Quantity: 1, Personalization: text("text", "Carpe")}}
	o := s.confirmed(t, in)
	discounts(o, 80)

	// The promotion changes afterwards, and a new subcategory gets a product.
	upd := promotion.Input{Name: "Fils", Kind: promotion.KindPercent, Value: 5000, Scope: promotion.ScopeCategory,
		CategoryIDs: []string{s.Threads.ID}, Active: true}
	if _, err := s.Promotions.Update(ctx, p, upd); err != nil {
		t.Fatal(err)
	}
	deep, err := s.Catalog.CreateCategory(ctx, catalog.CategoryInput{Name: "Grand dos", ParentID: s.Backs.ID})
	if err != nil {
		t.Fatal(err)
	}
	large := s.product(t, catalog.ProductInput{SKU: "LARGE", Name: "Grand dos", Kind: catalog.KindService, PriceCents: 3000, VATRateBP: 2000,
		Active: true, CategoryID: deep.ID})
	// The product already sold moves to a subcategory: its line stays covered.
	moved := s.Quote.Input()
	moved.CategoryID = s.Backs.ID
	if _, err = s.Catalog.UpdateProduct(ctx, s.Quote, moved); err != nil {
		t.Fatal(err)
	}
	in.Lines[0].ID, in.Reason = o.Lines[0].ID, "Ajout"
	in.Lines = append(in.Lines, order.LineInput{ProductID: large.ID, Quantity: 1}, order.LineInput{ProductID: s.Thread.ID, Quantity: 1})
	if o, err = s.Orders.Update(ctx, o, in); err != nil {
		t.Fatal(err)
	}
	discounts(o, 80, 300, 0)
	if ids := o.Promotions[0].CategoryIDs; len(ids) != 1 || ids[0] != s.Embroideries.ID {
		t.Fatalf("snapshot changed: %v", ids)
	}
}

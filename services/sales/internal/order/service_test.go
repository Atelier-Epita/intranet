package order_test

import (
	"testing"
	"time"

	"github.com/Atelier-Epita/intranet/pkg/ids"
	"github.com/Atelier-Epita/intranet/pkg/problem"
	"github.com/Atelier-Epita/intranet/services/sales/internal/order"
	"github.com/Atelier-Epita/intranet/services/sales/internal/testenv"
)

func TestCreatePricesLinesFromTheCatalogue(t *testing.T) {
	s := newShop(t)
	in := s.input(s.poloLine("polo-m", 10), s.poloLine("POLO-L", 2),
		order.LineInput{Description: "Livraison", Quantity: 1, UnitPriceCents: ptr(int64(500)), VATRateBP: ptr(2000), Sourcing: order.SourcingServiceOnly})
	in.Lines[0].Attributes = map[string]string{"colour": " bleu "}
	o := s.create(t, in)
	if o.Number != "C-PARIS-2026-0001" || o.Status != order.StatusDraft || o.Version != 1 || o.CreatedBy != testenv.Seller || len(o.Lines) != 3 {
		t.Fatalf("order %+v", o)
	}
	m, l, free := o.Lines[0], o.Lines[1], o.Lines[2]
	if m.UnitPriceCents != 1200 || m.NetCents != 12000 || m.SKU != "POLO-M" || m.VariantSKU != "POLO-M" || m.Description != "Polo vierge" ||
		m.Unit != "pièce" || m.Sourcing != order.SourcingResold || m.CategoryID != s.Category.ID ||
		m.Attributes["size"] != "M" || m.Attributes["colour"] != "bleu" || m.Details != "Taille : M · Couleur : bleu" {
		t.Fatalf("variant M line %+v", m)
	}
	if l.UnitPriceCents != 1400 || l.InventoryItemID == "" || free.ProductID != "" || free.NetCents != 500 || free.Sourcing != order.SourcingServiceOnly {
		t.Fatalf("lines %+v %+v", l, free)
	}
	if o.Totals.GoodsCents != 12000+2800+500 || o.Totals.GrossCents != 15300*12/10 || len(o.Promotions) != 0 || len(o.Documents) != 0 {
		t.Fatalf("totals %+v", o.Totals)
	}
	if len(s.Audits(t, "sales.order.create")) != 1 || len(s.Published(t, "sales.order.v1", "sales.order.created")) != 1 {
		t.Fatal("create not audited or published")
	}
	if next := s.create(t, in); next.Number != "C-PARIS-2026-0002" {
		t.Errorf("second number %s", next.Number)
	}
	in.SiteID = "lyon"
	if other := s.create(t, in); other.Number != "C-LYON-2026-0001" {
		t.Errorf("numbers are per site: %s", other.Number)
	}
	s.Clock.Advance(30 * 24 * time.Hour)
	in.SiteID = "paris"
	if y := s.create(t, in); y.Number != "C-PARIS-2027-0001" {
		t.Errorf("numbers restart every year: %s", y.Number)
	}
	got, err := s.Orders.Load(ctx, o.ID)
	if err != nil || got.Totals.GrossCents != o.Totals.GrossCents || got.Number != o.Number {
		t.Fatalf("load %v", err)
	}
	if _, err := s.Orders.Load(ctx, "bad"); err == nil {
		t.Fatal("bad id loaded")
	}
}

func TestCreateValidation(t *testing.T) {
	s := newShop(t)
	cases := map[string]func(*order.Input){
		"site_id":                      func(in *order.Input) { in.SiteID = "Paris!" },
		"customer_id":                  func(in *order.Input) { in.CustomerID = ids.New() },
		"delivery_date":                func(in *order.Input) { in.DeliveryDate = "demain" },
		"subject":                      func(in *order.Input) { in.Subject = string(make([]rune, order.MaxSubject+1)) },
		"lines[0].variant_sku":         func(in *order.Input) { in.Lines[0].VariantSKU = "" },
		"lines[0].product_id":          func(in *order.Input) { in.Lines[0].ProductID = ids.New() },
		"lines[0].quantity":            func(in *order.Input) { in.Lines[0].Quantity = 0 },
		"lines[0].attributes.nope":     func(in *order.Input) { in.Lines[0].Attributes = map[string]string{"nope": "x"} },
		"lines[0].attributes.colour":   func(in *order.Input) { in.Lines[0].Attributes = map[string]string{"colour": string(make([]rune, 600))} },
		"lines[0].discount_bp":         func(in *order.Input) { in.Lines[0].DiscountBP = 10_001 },
		"lines[0].id":                  func(in *order.Input) { in.Lines[0].ID = ids.New() },
		"lines[0].unit_price_cents":    func(in *order.Input) { in.Lines[0].UnitPriceCents = ptr(int64(-1)) },
		"lines[0].vat_rate_bp":         func(in *order.Input) { in.Lines[0].VATRateBP = ptr(1900) },
		"lines[0].sourcing":            func(in *order.Input) { in.Lines[0].Sourcing = "stolen" },
		"lines[1].description":         func(in *order.Input) { in.Lines = append(in.Lines, order.LineInput{Quantity: 1}) },
		"lines[1].variant_sku":         func(in *order.Input) { in.Lines = append(in.Lines, s.poloLine("POLO-XL", 1)) },
		"lines[1].product_id#inactive": func(in *order.Input) { in.Lines = append(in.Lines, s.poloLine("POLO-S", 1)) },
		"promotions[0]":                func(in *order.Input) { in.Promotions = []order.PromotionInput{{Code: "NOPE"}} },
	}
	for key, mutate := range cases {
		in := s.input(s.poloLine("POLO-M", 1))
		mutate(&in)
		_, err := s.Orders.Prepare(ctx, in)
		want := key
		if key == "lines[1].product_id#inactive" {
			want = "lines[1].variant_sku"
		}
		if err == nil || problem.From(err).Fields[want] == "" {
			t.Errorf("%s: %v", key, err)
		}
	}
	tooMany := s.input()
	for range order.MaxLines + 1 {
		tooMany.Lines = append(tooMany.Lines, s.poloLine("POLO-M", 1))
	}
	field(t, mustFail(s.Orders.Prepare(ctx, tooMany)), "lines", "count")
}

func TestBundleIsExpandedIntoComponentLines(t *testing.T) {
	s := newShop(t)
	o := s.create(t, s.input(order.LineInput{ProductID: s.Pack.ID, Quantity: 3}))
	if len(o.Lines) != 3 {
		t.Fatalf("lines %+v", o.Lines)
	}
	head, polo, brod := o.Lines[0], o.Lines[1], o.Lines[2]
	if head.Component() || head.NetCents != 9000 || !polo.Component() || polo.ParentLineID != head.ID || polo.PerParent != 1 ||
		polo.Quantity != 3 || polo.UnitPriceCents != 0 || polo.NetCents != 0 || polo.VariantSKU != "POLO-M" ||
		brod.Quantity != 6 || brod.PerParent != 2 || brod.Sourcing != order.SourcingServiceOnly || polo.Sourcing != order.SourcingResold {
		t.Fatalf("expansion %+v", o.Lines)
	}
	if o.Totals.GoodsCents != 9000 {
		t.Fatalf("components are part of the bundle price: %+v", o.Totals)
	}
	in := s.input(order.LineInput{ID: head.ID, ProductID: s.Pack.ID, Quantity: 4})
	o, err := s.Orders.Update(ctx, o, in)
	if err != nil || len(o.Lines) != 3 || o.Lines[0].ID != head.ID || o.Lines[1].ID != polo.ID || o.Lines[2].ID != brod.ID ||
		o.Lines[1].Quantity != 4 || o.Lines[2].Quantity != 8 {
		t.Fatalf("update keeps the IDs of lines and components: %+v %v", o.Lines, err)
	}
	cs := s.input(order.LineInput{ProductID: s.Pack.ID, Quantity: 2, Sourcing: order.SourcingCustomerSupplied})
	c := s.create(t, cs)
	if c.Lines[0].NetCents != 0 || c.Lines[0].UnitPriceCents != 0 || c.Lines[1].Sourcing != order.SourcingCustomerSupplied {
		t.Fatalf("customer-supplied bundle %+v", c.Lines)
	}
}

func TestCustomerSuppliedLinesAreNotPriced(t *testing.T) {
	s := newShop(t)
	line := s.poloLine("POLO-M", 5)
	line.Sourcing, line.DiscountBP = order.SourcingCustomerSupplied, 2000
	o := s.create(t, s.input(line))
	if l := o.Lines[0]; l.UnitPriceCents != 0 || l.DiscountBP != 0 || l.NetCents != 0 || o.Totals.GrossCents != 0 {
		t.Fatalf("line %+v totals %+v", l, o.Totals)
	}
	got, err := s.Orders.Receive(ctx, o, o.Lines[0].ID, order.ReceiptInput{ReceivedQuantity: 3, Notes: " 2 polos tachés ", FileIDs: []string{"01JFILE00000000000000000AA"}})
	if err == nil {
		t.Fatalf("invalid file id accepted: %+v", got.Lines[0])
	}
	got, err = s.Orders.Receive(ctx, o, o.Lines[0].ID, order.ReceiptInput{ReceivedQuantity: 3, Notes: " 2 polos tachés ", FileIDs: []string{s.Files.Add("tache.jpg", "image/jpeg")}})
	if err != nil || got.Lines[0].ReceivedQuantity != 3 || got.Lines[0].ReceiptNotes != "2 polos tachés" || got.Version != 2 {
		t.Fatalf("receive %v %+v", err, got.Lines[0])
	}
	field(t, mustFail(s.Orders.Receive(ctx, got, got.Lines[0].ID, order.ReceiptInput{FileIDs: []string{testenv.Customer}})), "file_ids", "not_found")
	field(t, mustFail(s.Orders.Receive(ctx, got, got.Lines[0].ID, order.ReceiptInput{ReceivedQuantity: 6})), "received_quantity", "range")
	code(t, mustFail(s.Orders.Receive(ctx, got, "nope", order.ReceiptInput{})), "line_not_found")
	resold := s.create(t, s.input(s.poloLine("POLO-M", 1)))
	code(t, mustFail(s.Orders.Receive(ctx, resold, resold.Lines[0].ID, order.ReceiptInput{})), "line_not_customer_supplied")
	again, err := s.Orders.Update(ctx, got, s.input(order.LineInput{ID: got.Lines[0].ID, ProductID: s.Polo.ID, VariantSKU: "POLO-M", Quantity: 5, Sourcing: order.SourcingCustomerSupplied}))
	if err != nil || again.Lines[0].ReceivedQuantity != 3 {
		t.Fatalf("receipt kept by an update: %v %+v", err, again.Lines[0])
	}
}

package order_test

import (
	"testing"

	"github.com/Atelier-Epita/intranet/pkg/ids"
	"github.com/Atelier-Epita/intranet/pkg/problem"
	"github.com/Atelier-Epita/intranet/services/sales/internal/catalog"
	"github.com/Atelier-Epita/intranet/services/sales/internal/order"
	"github.com/Atelier-Epita/intranet/services/sales/internal/pricing"
	"github.com/Atelier-Epita/intranet/services/sales/internal/promotion"
)

// tree is a shop whose sweatshirts accept embroideries, which accept threads.
type tree struct {
	*shop
	Embroideries, Threads, Backs, Sweats catalog.Category
	// Sweat costs 20 €; Quote (8 €, a text) and Back (12 €, an image) are embroideries; Thread 1 €.
	Sweat, Quote, Back, Thread catalog.Product
}

func newTree(t *testing.T) *tree {
	t.Helper()
	s := &tree{shop: newShop(t)}
	cat := func(in catalog.CategoryInput) catalog.Category {
		c, err := s.Catalog.CreateCategory(ctx, in)
		if err != nil {
			t.Fatal(err)
		}
		return c
	}
	s.Threads = cat(catalog.CategoryInput{Name: "Fils", OptionGroups: nil})
	s.Embroideries = cat(catalog.CategoryInput{Name: "Broderies", OptionGroups: []catalog.OptionGroup{{CategoryID: s.Threads.ID, Max: 1}},
		Defaults: catalog.Defaults{Sourcing: catalog.SourcingServiceOnly}})
	s.Backs = cat(catalog.CategoryInput{Name: "Dos", ParentID: s.Embroideries.ID})
	s.Sweats = cat(catalog.CategoryInput{Name: "Sweats", OptionGroups: []catalog.OptionGroup{{CategoryID: s.Embroideries.ID, Required: true, Max: 2}}})
	mk := func(sku, category, kind string, price int64, fields ...catalog.Field) catalog.Product {
		return s.product(t, catalog.ProductInput{SKU: sku, Name: sku, Kind: kind, PriceCents: price, VATRateBP: 2000, Active: true, CategoryID: category, Fields: fields})
	}
	s.Sweat = mk("SWEAT", s.Sweats.ID, catalog.KindGood, 2000)
	s.Quote = mk("QUOTE", s.Embroideries.ID, catalog.KindGood, 800, catalog.Field{Key: "text", Label: "Citation", Type: catalog.FieldText, Required: true, MaxLength: 10})
	s.Back = mk("BACK", s.Backs.ID, catalog.KindService, 1200, catalog.Field{Key: "design", Label: "Visuel", Type: catalog.FieldImage, MaxFiles: 2},
		catalog.Field{Key: "stl", Label: "Modèle", Type: catalog.FieldFile})
	s.Thread = mk("THREAD", s.Threads.ID, catalog.KindGood, 100)
	return s
}

func text(key, value string) []order.PersonalizationInput {
	return []order.PersonalizationInput{{Key: key, Text: value}}
}

func files(key string, list ...string) []order.PersonalizationInput {
	return []order.PersonalizationInput{{Key: key, FileIDs: list}}
}

// sweats sells qty sweatshirts, each with a quote (two metres of thread) and a back.
func (s *tree) sweats(qty int64) order.LineInput {
	return order.LineInput{ProductID: s.Sweat.ID, Quantity: qty, Options: []order.LineInput{
		{ProductID: s.Quote.ID, Quantity: 1, Personalization: text("text", " Carpe "), Options: []order.LineInput{{ProductID: s.Thread.ID, Quantity: 2}}},
		{ProductID: s.Back.ID, Quantity: 1},
	}}
}

// keep returns the input of the stored lines of a sweats order.
func (s *tree) keep(o order.Order, qty int64) order.LineInput {
	in := s.sweats(qty)
	in.ID, in.Options[0].ID, in.Options[0].Options[0].ID, in.Options[1].ID = o.Lines[0].ID, o.Lines[1].ID, o.Lines[2].ID, o.Lines[3].ID
	return in
}

func TestOptionsBecomeLines(t *testing.T) {
	s := newTree(t)
	o := s.create(t, s.input(s.sweats(3), order.LineInput{ProductID: s.Pack.ID, Quantity: 1}))
	if len(o.Lines) != 7 {
		t.Fatalf("lines %+v", o.Lines)
	}
	sweat, quote, thread, back, pack, part := o.Lines[0], o.Lines[1], o.Lines[2], o.Lines[3], o.Lines[4], o.Lines[5]
	if quote.Kind != order.KindOption || quote.ParentLineID != sweat.ID || quote.Quantity != 3 || quote.PerParent != 1 || quote.NetCents != 2400 ||
		quote.Sourcing != order.SourcingServiceOnly || !quote.Option() || quote.Component() {
		t.Fatalf("quote %+v", quote)
	}
	if thread.ParentLineID != quote.ID || thread.Quantity != 6 || thread.PerParent != 2 || thread.NetCents != 600 || back.ParentLineID != sweat.ID {
		t.Fatalf("thread %+v back %+v", thread, back)
	}
	if pack.Kind != "" || part.Kind != order.KindComponent || !part.Component() || part.Option() {
		t.Fatalf("bundle %+v %+v", pack, part)
	}
	if p := quote.Personalization; len(p) != 1 || p[0].Text != "Carpe" || p[0].Label != "Citation" || p[0].Type != "text" {
		t.Fatalf("personalisation %+v", p)
	}
	if want := int64(6000 + 2400 + 600 + 3600 + 3000); o.Totals.NetCents != want {
		t.Fatalf("total %d, want %d", o.Totals.NetCents, want)
	}
	// Quantities follow the parent on every edit, and the lines keep their IDs.
	got, err := s.Orders.Update(ctx, o, s.input(s.keep(o, 5)))
	if err != nil || got.Lines[2].ID != thread.ID || got.Lines[2].Quantity != 10 || got.Lines[3].Quantity != 5 {
		t.Fatalf("amended %v %+v", err, got.Lines)
	}
	if !(order.Line{ParentLineID: "x"}).Component() {
		t.Fatal("lines stored before the options are components")
	}
}

func TestOptionErrors(t *testing.T) {
	s := newTree(t)
	free := order.LineInput{Description: "x", Quantity: 1, UnitPriceCents: ptr(int64(1)), VATRateBP: ptr(2000)}
	sweat := func(options ...order.LineInput) order.LineInput {
		return order.LineInput{ProductID: s.Sweat.ID, Quantity: 1000, Options: options}
	}
	quote := func(options ...order.LineInput) order.LineInput {
		return order.LineInput{ProductID: s.Quote.ID, Quantity: 1, Options: options}
	}
	noOption := order.LineInput{ProductID: s.Embroidery.ID, Quantity: 1}
	unknown := quote()
	unknown.Personalization = text("nope", "x")
	many := quote()
	many.Quantity = 1001
	free2 := free
	free2.Options = []order.LineInput{quote()}
	for name, c := range map[string]struct {
		line        order.LineInput
		key, reason string
	}{
		"not accepted":     {sweat(noOption), "lines[0].options[0].product_id", "not_accepted"},
		"below a service":  {free2, "lines[0].options[0].product_id", "not_accepted"},
		"free option":      {sweat(free), "lines[0].options[0].product_id", "required"},
		"too many":         {sweat(quote(), quote(), quote()), "lines[0].options", "max"},
		"nested maximum":   {sweat(quote(order.LineInput{ProductID: s.Thread.ID, Quantity: 1}, order.LineInput{ProductID: s.Thread.ID, Quantity: 1})), "lines[0].options[0].options", "max"},
		"total quantity":   {sweat(many), "lines[0].options[0].quantity", "quantity_range"},
		"zero":             {sweat(order.LineInput{ProductID: s.Quote.ID}), "lines[0].options[0].quantity", "quantity_range"},
		"unknown field":    {sweat(unknown), "lines[0].options[0].personalization.nope", "unknown"},
		"unknown line":     {sweat(order.LineInput{ID: ids.New(), ProductID: s.Quote.ID, Quantity: 1}), "lines[0].options[0].id", "not_found"},
		"unknown product":  {sweat(order.LineInput{ProductID: ids.New(), Quantity: 1}), "lines[0].options[0].product_id", "not_found"},
		"component volume": {order.LineInput{ProductID: s.Pack.ID, Quantity: 600_000}, "lines[0].quantity", "quantity_range"},
	} {
		if got := problem.From(mustFail(s.Orders.Prepare(ctx, s.input(c.line)))).Fields[c.key]; got != c.reason {
			t.Errorf("%s: %s = %q, want %q", name, c.key, got, c.reason)
		}
	}
	big := sweat(make([]order.LineInput, order.MaxLines)...)
	field(t, mustFail(s.Orders.Prepare(ctx, s.input(big))), "lines", "count")
}

func TestBundlesAndDepth(t *testing.T) {
	s := newTree(t)
	kit := s.product(t, catalog.ProductInput{SKU: "KIT", Name: "Kit", Kind: catalog.KindGood, PriceCents: 500, VATRateBP: 2000, Active: true, CategoryID: s.Embroideries.ID,
		Components: []catalog.Component{{ProductID: s.Thread.ID, Quantity: 3}}})
	// A category accepting itself allows endless nesting: the depth stops it.
	in := catalog.CategoryInput{Name: "Broderies", OptionGroups: []catalog.OptionGroup{{CategoryID: s.Embroideries.ID}}}
	if _, err := s.Catalog.UpdateCategory(ctx, s.Embroideries, in); err != nil {
		t.Fatal(err)
	}
	line := order.LineInput{ProductID: s.Sweat.ID, Quantity: 2, Options: []order.LineInput{{ProductID: kit.ID, Quantity: 2}}}
	o := s.create(t, s.input(line))
	if l := o.Lines[2]; l.Kind != order.KindComponent || l.ParentLineID != o.Lines[1].ID || l.Quantity != 12 {
		t.Fatalf("component of an option %+v", l)
	}
	line.Options[0].Options = []order.LineInput{{ProductID: s.Quote.ID, Quantity: 1}}
	field(t, mustFail(s.Orders.Prepare(ctx, s.input(line))), "lines[0].options[0].options", "bundle_option")
	nest := func(last string, levels int) order.LineInput {
		l := order.LineInput{ProductID: last, Quantity: 1}
		for range levels - 1 {
			l = order.LineInput{ProductID: s.Quote.ID, Quantity: 1, Options: []order.LineInput{l}}
		}
		return order.LineInput{ProductID: s.Sweat.ID, Quantity: 1, Options: []order.LineInput{l}}
	}
	if err := mustFail(s.Orders.Prepare(ctx, s.input(nest(s.Quote.ID, 4)))); err != nil {
		t.Fatalf("four levels: %v", err)
	}
	const three = "lines[0].options[0].options[0].options[0]"
	field(t, mustFail(s.Orders.Prepare(ctx, s.input(nest(s.Quote.ID, 5)))), three+".options[0].options", "depth")
	field(t, mustFail(s.Orders.Prepare(ctx, s.input(nest(kit.ID, 4)))), three+".options[0].product_id", "depth")

	// A bundle accepts options too, listed after its components.
	pack := s.product(t, catalog.ProductInput{SKU: "PACK2", Name: "Pack", Kind: catalog.KindGood, PriceCents: 5000, VATRateBP: 2000, Active: true, CategoryID: s.Sweats.ID,
		Components: []catalog.Component{{ProductID: s.Thread.ID, Quantity: 1}}})
	line = order.LineInput{ProductID: pack.ID, Quantity: 2, Options: []order.LineInput{{ProductID: s.Quote.ID, Quantity: 1}}}
	o = s.create(t, s.input(line))
	if !o.Lines[1].Component() || !o.Lines[2].Option() || o.Totals.NetCents != 2*(5000+800) {
		t.Fatalf("bundle with an option %+v", o.Lines)
	}
	// Editing keeps the component, which cannot be edited itself.
	line.ID, line.Options[0].ID = o.Lines[0].ID, o.Lines[2].ID
	got, err := s.Orders.Update(ctx, o, s.input(line))
	if err != nil || got.Lines[1].ID != o.Lines[1].ID {
		t.Fatalf("component kept: %v", err)
	}
	line.ID = o.Lines[1].ID
	field(t, mustFail(s.Orders.Update(ctx, o, s.input(line))), "lines[0].id", "not_found")
	line.ID = o.Lines[0].ID
	field(t, mustFail(s.Orders.Update(ctx, o, s.input(line, line))), "lines[1].id", "duplicate")
}

func TestRequiredAtConfirmation(t *testing.T) {
	s := newTree(t)
	line := order.LineInput{ProductID: s.Sweat.ID, Quantity: 1}
	o := s.create(t, s.input(s.poloLine("POLO-M", 1), line))
	field(t, mustFail(s.Orders.ChangeStatus(ctx, o, order.StatusConfirmed)), "lines[1].options", "required")
	line.Options = []order.LineInput{{ProductID: s.Back.ID, Quantity: 1}, {ProductID: s.Quote.ID, Quantity: 1}}
	o = s.create(t, s.input(line))
	field(t, mustFail(s.Orders.ChangeStatus(ctx, o, order.StatusConfirmed)), "lines[0].options[1].personalization.text", "required")
	line.Options[1].Personalization = text("text", "Carpe")
	s.confirmed(t, s.input(line))
}

func TestPersonalizationFiles(t *testing.T) {
	s := newTree(t)
	logo, model := s.Files.Add("logo.png", "image/png"), s.Files.Add("a.stl", "model/stl")
	with := func(ps []order.PersonalizationInput) order.Input {
		return s.input(order.LineInput{ProductID: s.Sweat.ID, Quantity: 1, Options: []order.LineInput{{ProductID: s.Back.ID, Quantity: 1, Personalization: ps}}})
	}
	const key = "lines[0].options[0].personalization."
	for name, c := range map[string]struct {
		in          []order.PersonalizationInput
		key, reason string
	}{
		"unreadable":     {files("design", ids.New()), "design", "not_found"},
		"not an ID":      {files("design", "x"), "design", "invalid"},
		"not an image":   {files("design", model), "design", "type"},
		"too many files": {files("design", logo, logo, logo), "design", "count"},
		"text on a file": {text("design", "x"), "design", "invalid"},
		"twice":          {append(files("design", logo), files("design", logo)...), "design", "duplicate"},
	} {
		if got := problem.From(mustFail(s.Orders.Prepare(ctx, with(c.in)))).Fields[key+c.key]; got != c.reason {
			t.Errorf("%s: %q, want %q", name, got, c.reason)
		}
	}
	quote := s.input(order.LineInput{ProductID: s.Quote.ID, Quantity: 1, Personalization: text("text", "beaucoup trop long")})
	field(t, mustFail(s.Orders.Prepare(ctx, quote)), "lines[0].personalization.text", "max")
	quote.Lines[0].Personalization = files("text", logo)
	field(t, mustFail(s.Orders.Prepare(ctx, quote)), "lines[0].personalization.text", "invalid")
	quote.Lines[0].Personalization = make([]order.PersonalizationInput, 40)
	field(t, mustFail(s.Orders.Prepare(ctx, quote)), "lines[0].personalization", "count")
	quote.Lines[0].Personalization, quote.Lines[0].FileIDs = nil, []string{ids.New()}
	field(t, mustFail(s.Orders.Prepare(ctx, quote)), "lines[0].file_ids", "not_found")

	in := with(append(files("design", logo), files("stl", model)...))
	in.Lines[0].FileIDs = []string{logo}
	reads := s.Files.Reads
	o := s.create(t, in)
	if s.Files.Reads != reads+2 {
		t.Fatalf("each file is read once: %d", s.Files.Reads-reads)
	}
	p := o.Lines[1].Personalization
	if want := (order.File{ID: logo, Name: "logo.png", ContentType: "image/png", SHA256: "sha-logo.png"}); len(p) != 2 || p[0].Files[0] != want {
		t.Fatalf("snapshot %+v", p)
	}

	// Files and fields already on the order stay without being checked again.
	s.Files.Remove(logo)
	s.Files.Remove(model)
	upd := catalog.ProductInput{SKU: "BACK", Name: "BACK", Kind: catalog.KindService, PriceCents: 1200, VATRateBP: 2000, Active: true, CategoryID: s.Backs.ID}
	if _, err := s.Catalog.UpdateProduct(ctx, s.Back, upd); err != nil {
		t.Fatal(err)
	}
	in.Lines[0].ID, in.Lines[0].Options[0].ID = o.Lines[0].ID, o.Lines[1].ID
	got, err := s.Orders.Update(ctx, o, in)
	if err != nil || len(got.Lines[1].Personalization) != 2 || got.Lines[1].Personalization[0].Files[0].Name != "logo.png" {
		t.Fatalf("kept %v %+v", err, got.Lines[1])
	}
	in.Lines[0].Options[0].ID = ""
	field(t, mustFail(s.Orders.Update(ctx, o, in)), key+"design", "unknown")
	s.Files.Fail = problem.Unavailable("files unavailable")
	in.Lines[0].FileIDs = []string{ids.New()}
	code(t, mustFail(s.Orders.Update(ctx, o, in)), "unavailable")
}

func TestOptionsLeavingTheCatalogue(t *testing.T) {
	s := newTree(t)
	o := s.create(t, s.input(s.sweats(1)))
	if _, err := s.Catalog.UpdateCategory(ctx, s.Sweats, catalog.CategoryInput{Name: "Sweats"}); err != nil {
		t.Fatal(err)
	}
	if _, err := s.Orders.Update(ctx, o, s.input(s.keep(o, 2))); err != nil {
		t.Fatalf("an option no longer accepted stays on its line: %v", err)
	}
	field(t, mustFail(s.Orders.Prepare(ctx, s.input(s.sweats(1)))), "lines[0].options[0].product_id", "not_accepted")
	// Not when the parent becomes another product.
	in := s.keep(o, 1)
	in.ProductID, in.VariantSKU = s.Polo.ID, "POLO-M"
	field(t, mustFail(s.Orders.Update(ctx, o, s.input(in))), "lines[0].options[0].product_id", "not_accepted")
}

func TestPromotionsOnOptions(t *testing.T) {
	s := newTree(t)
	line := s.promo(t, promotion.Input{Name: "Ligne", Kind: promotion.KindPercent, Value: 5000, Scope: promotion.ScopeLine, Stacking: promotion.Cumulative})
	all := s.promo(t, promotion.Input{Name: "Tout", Kind: promotion.KindPercent, Value: 1000, Scope: promotion.ScopeOrder, Stacking: promotion.Cumulative})
	in := s.input(s.sweats(1))
	in.Promotions = []order.PromotionInput{{PromotionID: line.ID, OptionLines: []string{"0.0", "0.0.0"}}}
	o := s.create(t, in)
	if o.Lines[0].DiscountCents != 0 || o.Lines[1].DiscountCents != 400 || o.Lines[2].DiscountCents != 100 || o.Totals.DiscountCents != 500 {
		t.Fatalf("discounts %+v", o.Lines)
	}
	in.Promotions[0].OptionLines = []string{"0.9"}
	field(t, mustFail(s.Orders.Prepare(ctx, in)), "promotions[0].option_lines", "invalid")
	in.Promotions = []order.PromotionInput{{PromotionID: all.ID}}
	if o = s.create(t, in); o.Totals.DiscountCents != 420 || o.Lines[3].DiscountCents != 120 {
		t.Fatalf("order promotion %+v", o.Totals)
	}
}

func TestInvoicedOptionsAreProtected(t *testing.T) {
	s := newTree(t)
	o := s.confirmed(t, s.input(s.sweats(4)))
	o, err := s.Orders.GenerateInvoice(ctx, o, order.InvoiceRequest{Mode: order.ModeDelivery, Lines: []order.DocLine{{LineID: o.Lines[0].ID, Quantity: 2}}})
	if err != nil {
		t.Fatal(err)
	}
	lines := s.Finance.LastInvoice().Lines
	if len(lines) != 4 || lines[1].ParentID != o.Lines[0].ID || lines[1].OrderLineID != o.Lines[1].ID || lines[1].ProductID != s.Quote.ID ||
		lines[1].Quantity != 2000 || lines[2].ParentID != o.Lines[1].ID || lines[2].Quantity != 4000 || len(lines[1].Personalization) != 1 {
		t.Fatalf("finance lines %+v", lines)
	}
	edit := func(change func(*order.LineInput)) error {
		in := s.input(s.keep(o, 4))
		in.Reason = "test"
		change(&in.Lines[0])
		return mustFail(s.Orders.Update(ctx, o, in))
	}
	field(t, edit(func(l *order.LineInput) { l.Options = l.Options[:1] }), "lines", "invoiced_removed")
	field(t, edit(func(l *order.LineInput) { l.Quantity = 1 }), "lines[0].options[0].options[0].quantity", "below_invoiced")
	field(t, edit(func(l *order.LineInput) { l.Options[0].ProductID = s.Back.ID; l.Options[0].Personalization = nil }), "lines[0].options[0].product_id", "invoiced")
	field(t, edit(func(l *order.LineInput) { l.Options[0].Options, l.Options[1].Options = nil, l.Options[0].Options }), "lines[0].options[1].options[0].id", "invoiced")
	if err := edit(func(l *order.LineInput) { l.Quantity = 2 }); err != nil {
		t.Fatalf("down to what is invoiced: %v", err)
	}
}

func TestOrderFitsInFinance(t *testing.T) {
	// The adjustments are at most a discount per promotion, a rounding and a deposit, per VAT rate.
	if n := order.MaxLines + (order.MaxPromotions+2)*len(pricing.Rates); n > 500 {
		t.Fatalf("%d finance lines", n)
	}
	s := newTree(t)
	in := s.input()
	image := s.Files.Add("same.png", "image/png")
	for range order.MaxOrderFiles/2 + 1 {
		in.Lines = append(in.Lines, order.LineInput{ProductID: s.Back.ID, Quantity: 1,
			Personalization: files("design", s.Files.Add("a.png", "image/png"), s.Files.Add("b.png", "image/png"))})
	}
	field(t, mustFail(s.Orders.Prepare(ctx, in)), "lines[100].personalization.design", "files_max")
	in.Lines[100].Personalization, in.Lines[99].Personalization = files("design", image), files("design", image)
	if err := mustFail(s.Orders.Prepare(ctx, in)); err != nil {
		t.Fatalf("199 distinct files: %v", err)
	}
}

func TestFinanceRefusalNamesTheOrderLines(t *testing.T) {
	s := newTree(t)
	o := s.confirmed(t, s.input(s.poloLine("POLO-M", 1), s.sweats(2)))
	refuse := func() {
		p := problem.Validation(map[string]string{"lines[2].personalization.text": "not_readable", "lines[99].unit": "max", "subject": "max"})
		s.Finance.Fail = p.WithCode("files_not_readable")
	}
	check := func(err error) {
		t.Helper()
		code(t, err, "files_not_readable")
		field(t, err, "lines[1].options[0].personalization.text", "not_readable")
		field(t, err, "lines", "max")
		field(t, err, "subject", "max")
	}
	refuse()
	check(mustFail(s.Orders.GenerateQuote(ctx, o)))
	refuse()
	check(mustFail(s.Orders.GenerateInvoice(ctx, o, order.InvoiceRequest{Mode: order.ModeFull})))
	got, err := s.Orders.Load(ctx, o.ID)
	if err != nil || len(got.Documents) != 0 || got.Lines[2].InvoicedQuantity != 0 {
		t.Fatalf("quantities not released: %v %+v", err, got.Lines)
	}
}

package order_test

import (
	"testing"

	"github.com/Atelier-Epita/intranet/services/sales/internal/catalog"
	"github.com/Atelier-Epita/intranet/services/sales/internal/order"
)

func TestAmendmentsMustBeComplete(t *testing.T) {
	s := newTree(t)
	o := s.confirmed(t, s.input(s.sweats(1)))
	amend := func(change func(*order.Input)) error {
		in := s.input(s.keep(o, 1))
		in.Reason = "test"
		change(&in)
		return mustFail(s.Orders.Update(ctx, o, in))
	}
	field(t, amend(func(in *order.Input) { in.Lines[0].Options[0].Personalization = nil }), "lines[0].options[0].personalization.text", "required")
	field(t, amend(func(in *order.Input) { in.Lines[0].Options = nil }), "lines[0].options", "required")
	field(t, amend(func(in *order.Input) {
		in.Lines = append(in.Lines, order.LineInput{ProductID: s.Sweat.ID, Quantity: 1})
	}), "lines[1].options", "required")

	// A field required later concerns the lines touched from then on.
	upd := s.Back.Input()
	upd.Fields = []catalog.Field{{Key: "colour", Label: "Couleur", Type: catalog.FieldText, Required: true}}
	if _, err := s.Catalog.UpdateProduct(ctx, s.Back, upd); err != nil {
		t.Fatal(err)
	}
	field(t, amend(func(in *order.Input) {
		in.Lines[0].Options = append(in.Lines[0].Options[:1:1], order.LineInput{ProductID: s.Back.ID, Quantity: 1})
	}), "lines[0].options[1].personalization.colour", "required")
	err := amend(func(in *order.Input) {
		in.Lines[0].Quantity = 3
		in.Lines[0].Options[0].Personalization = text("text", "Autre")
	})
	if err != nil {
		t.Fatalf("the untouched line blocks: %v", err)
	}
	// A draft may stay incomplete.
	draft := s.create(t, s.input(s.sweats(1)))
	if _, err := s.Orders.Update(ctx, draft, s.input(order.LineInput{ProductID: s.Sweat.ID, Quantity: 1})); err != nil {
		t.Fatal(err)
	}
}

func TestRequiredGroupsWhereNoOptionFits(t *testing.T) {
	s := newTree(t)
	// Every embroidery needs a thread.
	in := catalog.CategoryInput{Name: "Broderies", OptionGroups: []catalog.OptionGroup{{CategoryID: s.Threads.ID, Required: true}, {CategoryID: s.Embroideries.ID}}}
	if _, err := s.Catalog.UpdateCategory(ctx, s.Embroideries, in); err != nil {
		t.Fatal(err)
	}
	kit := s.product(t, catalog.ProductInput{SKU: "KIT", Name: "Kit", Kind: catalog.KindGood, PriceCents: 500, VATRateBP: 2000, Active: true,
		CategoryID: s.Embroideries.ID, Components: []catalog.Component{{ProductID: s.Thread.ID, Quantity: 3}}})
	s.confirmed(t, s.input(order.LineInput{ProductID: s.Sweat.ID, Quantity: 1, Options: []order.LineInput{{ProductID: kit.ID, Quantity: 1}}}))

	thread := order.LineInput{ProductID: s.Thread.ID, Quantity: 1}
	line := order.LineInput{ProductID: s.Back.ID, Quantity: 1}
	for range 3 {
		line = order.LineInput{ProductID: s.Back.ID, Quantity: 1, Options: []order.LineInput{thread, line}}
	}
	s.confirmed(t, s.input(order.LineInput{ProductID: s.Sweat.ID, Quantity: 1, Options: []order.LineInput{line}}))

	// Elsewhere the group stays required, on a bundle sold on its own too.
	o := s.create(t, s.input(order.LineInput{ProductID: kit.ID, Quantity: 1}))
	field(t, mustFail(s.Orders.ChangeStatus(ctx, o, order.StatusConfirmed)), "lines[0].options", "required")
}

func TestPlanOfMeasuredOptions(t *testing.T) {
	s := newTree(t)
	in := s.sweats(3)
	quote, thread := &in.Options[0], &in.Options[0].Options[0]
	thread.Quantity, thread.Unit = 5000, "cm"
	lines := func(in order.LineInput) []order.PlanLine {
		t.Helper()
		p, err := s.Orders.Plan(ctx, s.create(t, s.input(in)))
		if err != nil {
			t.Fatal(err)
		}
		return p.Lines
	}
	check := func(l order.PlanLine, name string, quantity, per int64) {
		t.Helper()
		if l.Name != name || l.Quantity != quantity || l.PerParent != per || !l.Producible {
			t.Errorf("%+v, want %s %d %d", l, name, quantity, per)
		}
	}
	quote.Quantity, quote.Unit = 2, "Pièces"
	ls := lines(in)
	check(ls[1], "QUOTE", 6, 2)
	check(ls[2], "THREAD (5000 cm)", 6, 1)
	check(ls[3], "BACK", 3, 1)

	// What is below a measured option follows it.
	quote.Quantity, quote.Unit, thread.Quantity, thread.Unit = 400, "points", 3, ""
	ls = lines(in)
	check(ls[1], "QUOTE (400 points)", 3, 1)
	check(ls[2], "THREAD (1200)", 3, 1)

	// Root lines are planned as ordered.
	check(lines(order.LineInput{ProductID: s.Thread.ID, Quantity: 700, Unit: "cm"})[0], "THREAD", 700, 0)
}

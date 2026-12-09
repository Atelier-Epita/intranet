package production_test

import (
	"strings"
	"testing"

	"github.com/Atelier-Epita/intranet/services/sales/internal/production"
)

func TestLabel(t *testing.T) {
	s := newShop(t)
	in := s.input(3, 0)
	in.Lines[0].Attributes = map[string]string{"size": "M", "colour": "marine"}
	o, err := s.Production.CreateProject(ctx, s.confirmed(t, in))
	if err != nil {
		t.Fatal(err)
	}
	v := s.units(t, o)[1]
	svg, template, err := s.Production.Label(ctx, v.Item, "")
	if err != nil || template != "medium" || !strings.Contains(string(svg), v.Code) || !strings.Contains(string(svg), "Hoodie 2/3") {
		t.Fatalf("label %q %v: %s", template, err, svg)
	}
	large, template, err := s.Production.Label(ctx, v.Item, "large")
	if err != nil || template != "large" || !strings.Contains(string(large), "C-PARIS-2026-0001") || !strings.Contains(string(large), "marine · M") {
		t.Fatalf("large label %q %v: %s", template, err, large)
	}
	_, _, err = s.Production.Label(ctx, v.Item, "huge")
	field(t, err, "template", "oneof")
	if got := s.Production.QRURL(v.Code); got != "https://intranet.test/q/"+v.Code {
		t.Fatalf("QR URL %s", got)
	}
	g := groupOf(t, s, "Carton de 3", s.units(t, o)...)
	if svg, _, err = s.Production.Label(ctx, g, "small"); err != nil || strings.Contains(string(svg), "1/") {
		t.Fatalf("group label: %v %s", err, svg)
	}
}

func TestPrint(t *testing.T) {
	s := newShop(t)
	o := s.produced(t, 3, 0)
	u := s.units(t, o)
	groupOf(t, s, "Carton", u[0], u[1])

	// By default only what is not inside a group is labelled: the group and the loose unit.
	n, err := s.Production.Print(ctx, o.ID, production.PrintInput{Copies: 2, Template: "small"})
	if err != nil || n != 2 {
		t.Fatalf("print: %d %v", n, err)
	}
	evs := s.Published(t, "sales.label.v1", "sales.label.print_requested")
	if len(evs) != 2 || len(s.Audits(t, "sales.item.print_label")) != 2 {
		t.Fatalf("%d events", len(evs))
	}
	var d production.PrintData
	if err := evs[0].Decode(&d); err != nil || d.Template != "small" || d.Copies != 2 || d.SiteID != "paris" || !strings.HasPrefix(d.ShortCode, "P-") ||
		d.QRURL != "https://intranet.test/q/"+d.ShortCode || d.PrinterID != "" {
		t.Fatalf("payload %+v %v", d, err)
	}

	// Children can still be labelled on demand, on a chosen printer.
	printer := "01JCQSTM0R0000000000000009"
	n, err = s.Production.Print(ctx, o.ID, production.PrintInput{ItemIDs: []string{u[0].ID}, PrinterID: printer})
	if err != nil || n != 1 {
		t.Fatalf("print child: %d %v", n, err)
	}
	var last production.PrintData
	for _, ev := range s.Published(t, "sales.label.v1", "sales.label.print_requested") {
		var d production.PrintData
		if err := ev.Decode(&d); err != nil {
			t.Fatal(err)
		}
		if d.ItemID == u[0].ID {
			last = d
		}
	}
	if last.Template != "medium" || last.Copies != 1 || last.PrinterID != printer || last.ShortCode != u[0].Code {
		t.Fatalf("child payload %+v", last)
	}

	field(t, mustFail(s.Production.Print(ctx, o.ID, production.PrintInput{Template: "huge"})), "template", "oneof")
	field(t, mustFail(s.Production.Print(ctx, o.ID, production.PrintInput{ItemIDs: []string{"nope"}})), "item_ids", "invalid")
	field(t, mustFail(s.Production.Print(ctx, o.ID, production.PrintInput{PrinterID: "nope"})), "printer_id", "invalid")
	code(t, mustFail(s.Production.Print(ctx, o.ID, production.PrintInput{ItemIDs: []string{"01JCQSTM0R0000000000000001"}})), "item_not_found")
	other := s.produced(t, 1, 0)
	code(t, mustFail(s.Production.Print(ctx, o.ID, production.PrintInput{ItemIDs: []string{s.units(t, other)[0].ID}})), "item_not_found")
	empty := s.confirmed(t, s.input(1, 0))
	code(t, mustFail(s.Production.Print(ctx, empty.ID, production.PrintInput{})), "item_not_found")
}

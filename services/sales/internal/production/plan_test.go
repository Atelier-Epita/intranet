package production_test

import (
	"fmt"
	"testing"
	"time"

	"github.com/Atelier-Epita/intranet/pkg/problem"
	"github.com/Atelier-Epita/intranet/services/sales/internal/catalog"
	"github.com/Atelier-Epita/intranet/services/sales/internal/order"
	"github.com/Atelier-Epita/intranet/services/sales/internal/production"
)

var now = time.Date(2026, 12, 9, 10, 0, 0, 0, time.UTC)

type gen struct{ n int }

func (g *gen) id() string   { g.n++; return fmt.Sprintf("ID%03d", g.n) }
func (g *gen) code() string { g.n++; return fmt.Sprintf("P-%08d", g.n) }

var (
	hoodie = catalog.Product{ID: "hoodie", Kind: catalog.KindGood, Tasks: []catalog.TaskTemplate{
		{Name: "Digitaliser le dos", Mode: catalog.TaskPerOrder, Description: "Dessin commun"},
		{Name: "Broder", Mode: catalog.TaskPerUnit}, {Name: "Emballer", Mode: catalog.TaskPerUnit},
	}}
	plain   = catalog.Product{ID: "plain", Kind: catalog.KindGood}
	service = catalog.Product{ID: "service", Kind: catalog.KindService}
	design  = catalog.Product{ID: "design", Kind: catalog.KindDesign, Tasks: []catalog.TaskTemplate{{Name: "Dessiner", Mode: catalog.TaskPerOrder}}}
	pack    = catalog.Product{ID: "pack", Kind: catalog.KindGood}
)

func products() map[string]catalog.Product {
	out := map[string]catalog.Product{}
	for _, p := range []catalog.Product{hoodie, plain, service, design, pack} {
		out[p.ID] = p
	}
	return out
}

func build(t *testing.T, o order.Order, have production.Existing) production.Plan {
	t.Helper()
	g := &gen{}
	p, err := production.Build(o, "proj", products(), have, g.id, g.code, "user", now)
	if err != nil {
		t.Fatalf("build: %v", err)
	}
	return p
}

func none() production.Existing {
	return production.Existing{Units: map[string]int{}, OrderTasks: map[string]bool{}}
}

func TestBuildItemsAndTasks(t *testing.T) {
	o := order.Order{ID: "order", SiteID: "paris", Lines: []order.Line{
		{ID: "l1", ProductID: "hoodie", SKU: "HOODIE-M", Description: "Hoodie M", Quantity: 3, Attributes: map[string]string{"size": "M"}},
		{ID: "l2", ProductID: "hoodie", SKU: "HOODIE-L", Description: "Hoodie L", Quantity: 1, Attributes: map[string]string{"size": "L"}},
		{ID: "l3", ProductID: "service", Description: "Broderie", Quantity: 4},
		{ID: "l4", Description: "Livraison", Quantity: 1},
		{ID: "l5", ProductID: "plain", Description: "Sac", Quantity: 2},
		{ID: "l6", ProductID: "design", Description: "Logo", Quantity: 1},
		{ID: "l7", ProductID: "unknown", Description: "Ghost", Quantity: 1},
	}}
	p := build(t, o, none())
	// 3 + 1 hoodies, 2 plain bags and 1 design: services, free and unknown lines give nothing.
	if len(p.Items) != 7 {
		t.Fatalf("%d items", len(p.Items))
	}
	codes := map[string]bool{}
	for _, it := range p.Items {
		if it.Kind != production.KindUnit || it.Status != production.ItemTodo || it.ProjectID != "proj" || it.OrderID != "order" ||
			it.SiteID != "paris" || it.CreatedBy != "user" || it.Version != 1 || !it.CreatedAt.Equal(now) || codes[it.Code] {
			t.Fatalf("item %+v", it)
		}
		codes[it.Code] = true
	}
	first := p.Items[0]
	if first.LineID != "l1" || first.Index != 1 || first.Count != 3 || first.Name != "Hoodie M" || first.SKU != "HOODIE-M" ||
		first.Attributes["size"] != "M" || p.Items[2].Index != 3 || p.Items[3].LineID != "l2" || p.Items[3].Count != 1 {
		t.Fatalf("ranks %+v / %+v", first, p.Items[3])
	}
	first.Attributes["size"] = "changed"
	if o.Lines[0].Attributes["size"] != "M" {
		t.Fatal("attributes are shared with the order line")
	}
	// Per unit: 2 tasks for each of the 4 hoodies. Per order: one "Digitaliser" (both hoodie lines)
	// and one "Dessiner".
	perItem, perOrder := map[string]int{}, map[string]production.Task{}
	for _, task := range p.Tasks {
		if task.ItemID == "" {
			perOrder[task.Name] = task
		} else {
			perItem[task.ItemID]++
		}
		if task.Status != production.TaskTodo || task.OrderID != "order" || task.ProjectID != "proj" || task.Version != 1 || task.AssetIDs == nil {
			t.Fatalf("task %+v", task)
		}
	}
	if len(p.Tasks) != 4*2+2 || len(perOrder) != 2 || len(perItem) != 4 {
		t.Fatalf("%d tasks, per order %v, per item %v", len(p.Tasks), perOrder, perItem)
	}
	if d := perOrder["Digitaliser le dos"]; d.LineID != "l1" || d.Mode != catalog.TaskPerOrder || d.Text != "Dessin commun" || d.Position != 0 {
		t.Fatalf("order task %+v", d)
	}
	for _, task := range p.Tasks {
		if task.Name == "Emballer" && task.Position != 2 || task.Name == "Broder" && task.Position != 1 {
			t.Fatalf("position %+v", task)
		}
	}
}

func TestBuildSkipsBundleHeaders(t *testing.T) {
	o := order.Order{ID: "order", SiteID: "paris", Lines: []order.Line{
		{ID: "b", ProductID: "pack", Description: "Pack", Quantity: 2},
		{ID: "b1", ParentLineID: "b", PerParent: 1, ProductID: "hoodie", Description: "Hoodie", Quantity: 2},
		{ID: "b2", ParentLineID: "b", PerParent: 2, ProductID: "service", Description: "Broderie", Quantity: 4},
	}}
	p := build(t, o, none())
	if len(p.Items) != 2 || p.Items[0].LineID != "b1" {
		t.Fatalf("bundle items %+v", p.Items)
	}
}

func TestBuildOnlyAddsWhatIsMissing(t *testing.T) {
	o := order.Order{ID: "order", SiteID: "paris", Lines: []order.Line{{ID: "l1", ProductID: "hoodie", Description: "Hoodie", Quantity: 5}}}
	have := production.Existing{Units: map[string]int{"l1": 3}, OrderTasks: map[string]bool{production.OrderTaskKey("hoodie", "Digitaliser le dos"): true}, Total: 3}
	p := build(t, o, have)
	if len(p.Items) != 2 || p.Items[0].Index != 4 || p.Items[1].Index != 5 || p.Items[0].Count != 5 || len(p.Tasks) != 4 {
		t.Fatalf("missing units %+v / %d tasks", p.Items, len(p.Tasks))
	}
	for _, task := range p.Tasks {
		if task.ItemID == "" {
			t.Fatalf("order task created again: %+v", task)
		}
	}
	// The quantity went down: nothing to create, the surplus is reported.
	o.Lines[0].Quantity = 2
	p = build(t, o, have)
	if len(p.Items) != 0 || len(p.Tasks) != 0 || p.Surplus["l1"] != 1 {
		t.Fatalf("surplus %+v", p)
	}
	// Same quantity: nothing at all.
	o.Lines[0].Quantity = 3
	if p = build(t, o, have); len(p.Items) != 0 || len(p.Tasks) != 0 || len(p.Surplus) != 0 {
		t.Fatalf("unchanged %+v", p)
	}
}

func TestBuildLimits(t *testing.T) {
	g := &gen{}
	big := order.Order{ID: "order", Lines: []order.Line{{ID: "l1", ProductID: "plain", Quantity: production.MaxUnitsPerLine + 1}}}
	_, err := production.Build(big, "p", products(), none(), g.id, g.code, "u", now)
	if problem.From(err).Fields["lines"] != "too_many_units" {
		t.Fatalf("quantity limit: %v", err)
	}
	many := order.Order{ID: "order"}
	for i := range 6 {
		many.Lines = append(many.Lines, order.Line{ID: fmt.Sprintf("l%d", i), ProductID: "plain", Quantity: production.MaxUnitsPerLine})
	}
	_, err = production.Build(many, "p", products(), none(), g.id, g.code, "u", now)
	if problem.From(err).Fields["lines"] != "too_many_items" {
		t.Fatalf("order limit: %v", err)
	}
}

func TestProducible(t *testing.T) {
	o := order.Order{Lines: []order.Line{{ID: "h"}, {ID: "c", ParentLineID: "h"}}}
	for _, c := range []struct {
		name  string
		line  order.Line
		p     catalog.Product
		known bool
		want  bool
	}{
		{"good", order.Line{ID: "x", ProductID: "plain"}, plain, true, true},
		{"service without tasks", order.Line{ID: "x", ProductID: "service"}, service, true, false},
		{"design with tasks", order.Line{ID: "x", ProductID: "design"}, design, true, true},
		{"free line", order.Line{ID: "x"}, plain, true, false},
		{"unknown product", order.Line{ID: "x", ProductID: "gone"}, plain, false, false},
		{"bundle header", order.Line{ID: "h", ProductID: "plain"}, plain, true, false},
		{"bundle component", order.Line{ID: "c", ProductID: "plain", ParentLineID: "h"}, plain, true, true},
	} {
		if got := production.Producible(o, c.line, c.p, c.known); got != c.want {
			t.Errorf("%s: got %v", c.name, got)
		}
	}
}

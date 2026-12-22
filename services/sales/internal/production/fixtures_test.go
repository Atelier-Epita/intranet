package production_test

import (
	"fmt"
	"sync"
	"testing"

	"github.com/Atelier-Epita/intranet/pkg/authzclient"
	"github.com/Atelier-Epita/intranet/pkg/problem"
	"github.com/Atelier-Epita/intranet/pkg/testkit"
	"github.com/Atelier-Epita/intranet/services/sales/internal/catalog"
	"github.com/Atelier-Epita/intranet/services/sales/internal/order"
	"github.com/Atelier-Epita/intranet/services/sales/internal/production"
	"github.com/Atelier-Epita/intranet/services/sales/internal/testenv"
)

var ctx = testkit.As(testenv.Seller)

// everything is the scope of an administrator.
var everything = authzclient.Scope{All: true}

// shop sells hoodies (a per-order task and two per-unit tasks), embroidery (a service without
// tasks) and bags (a good without tasks).
type shop struct {
	*testenv.Env
	Hoodie, Embroidery, Bag catalog.Product
	codes                   *sequence
}

// sequence generates item codes: the scripted ones first, then P-00000001, P-00000002...
type sequence struct {
	mu     sync.Mutex
	script []string
	n      int
}

func (s *sequence) next() string {
	s.mu.Lock()
	defer s.mu.Unlock()
	if len(s.script) > 0 {
		c := s.script[0]
		s.script = s.script[1:]
		return c
	}
	s.n++
	return fmt.Sprintf("P-%08d", s.n)
}

func newShop(t *testing.T) *shop {
	t.Helper()
	s := &shop{Env: testenv.New(t), codes: &sequence{}}
	s.Production.Codes = s.codes.next
	cat, err := s.Catalog.CreateCategory(ctx, catalog.CategoryInput{Name: "Vêtements", Attributes: catalog.Schema{
		{Key: "size", Label: "Taille", Type: catalog.AttrEnum, Options: []string{"S", "M", "L"}},
		{Key: "colour", Label: "Couleur", Type: catalog.AttrText},
	}})
	if err != nil {
		t.Fatal(err)
	}
	s.Hoodie = s.product(t, catalog.ProductInput{SKU: "HOODIE", Name: "Hoodie", Kind: catalog.KindGood, Unit: "pièce", PriceCents: 3000,
		VATRateBP: 2000, Active: true, CategoryID: cat.ID, Tasks: []catalog.TaskTemplate{
			{Name: "Digitaliser le dos", Mode: catalog.TaskPerOrder, Description: "Dessin commun à toute la commande"},
			{Name: "Broder", Mode: catalog.TaskPerUnit}, {Name: "Emballer", Mode: catalog.TaskPerUnit},
		}})
	s.Embroidery = s.product(t, catalog.ProductInput{SKU: "BRODERIE", Name: "Broderie", Kind: catalog.KindService, PriceCents: 800, VATRateBP: 2000, Active: true})
	s.Bag = s.product(t, catalog.ProductInput{SKU: "SAC", Name: "Sac", Kind: catalog.KindGood, Unit: "pièce", PriceCents: 500, VATRateBP: 2000, Active: true})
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

// input sells qty hoodies, one embroidery and, when bags > 0, bags.
func (s *shop) input(qty, bags int64) order.Input {
	lines := []order.LineInput{{ProductID: s.Hoodie.ID, Quantity: qty}, {ProductID: s.Embroidery.ID, Quantity: 1}}
	if bags > 0 {
		lines = append(lines, order.LineInput{ProductID: s.Bag.ID, Quantity: bags})
	}
	return order.Input{SiteID: "paris", CustomerID: testenv.Customer, Subject: "Club", Lines: lines}
}

// confirmed stores and confirms an order.
func (s *shop) confirmed(t *testing.T, in order.Input) order.Order {
	t.Helper()
	o, err := s.Orders.Prepare(ctx, in)
	if err == nil {
		o, err = s.Orders.Create(ctx, o)
	}
	if err == nil {
		o, err = s.Orders.ChangeStatus(ctx, o, order.StatusConfirmed)
	}
	if err != nil {
		t.Fatalf("order: %v", err)
	}
	return o
}

// produced confirms an order of qty hoodies and creates its project.
func (s *shop) produced(t *testing.T, qty, bags int64) order.Order {
	t.Helper()
	o, err := s.Production.CreateProject(ctx, s.confirmed(t, s.input(qty, bags)))
	if err != nil {
		t.Fatalf("project: %v", err)
	}
	return o
}

// items lists every item of an order, groups included.
func (s *shop) items(t *testing.T, o order.Order) []production.View {
	t.Helper()
	vs, err := s.Production.Items(ctx, production.ItemFilter{Scope: everything, OrderID: o.ID}, "", 1000)
	if err != nil {
		t.Fatal(err)
	}
	return vs
}

// units lists the unit items of an order.
func (s *shop) units(t *testing.T, o order.Order) []production.View {
	t.Helper()
	var out []production.View
	for _, v := range s.items(t, o) {
		if v.Kind == production.KindUnit {
			out = append(out, v)
		}
	}
	return out
}

// task returns the task of an item with a name.
func task(t *testing.T, v production.View, name string) production.Task {
	t.Helper()
	for _, x := range v.Tasks {
		if x.Name == name {
			return x
		}
	}
	t.Fatalf("item %s has no task %q (%+v)", v.Code, name, v.Tasks)
	return production.Task{}
}

func (s *shop) item(t *testing.T, id string) production.Item {
	t.Helper()
	it, err := s.Production.Item(ctx, id)
	if err != nil {
		t.Fatal(err)
	}
	return it
}

func (s *shop) set(t *testing.T, tk production.Task, status string) []production.Task {
	t.Helper()
	out, err := s.Production.SetStatus(ctx, tk, status, false)
	if err != nil {
		t.Fatalf("set %s: %v", status, err)
	}
	return out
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

func idsOf(vs []production.View) []string {
	out := make([]string, len(vs))
	for i, v := range vs {
		out[i] = v.ID
	}
	return out
}

// children lists the children of a group with their tasks.
func (s *shop) children(t *testing.T, g production.Item) []production.View {
	t.Helper()
	vs, err := s.Production.Items(ctx, production.ItemFilter{Scope: everything, ParentID: g.ID}, "", 1000)
	if err != nil {
		t.Fatal(err)
	}
	return vs
}

// taskOf returns the current task of an item with a name.
func (s *shop) taskOf(t *testing.T, it production.Item, name string) production.Task {
	t.Helper()
	v, err := s.Production.Detail(ctx, it)
	if err != nil {
		t.Fatal(err)
	}
	return task(t, v, name)
}

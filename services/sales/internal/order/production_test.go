package order_test

import (
	"testing"
	"time"

	"github.com/Atelier-Epita/intranet/pkg/ids"
	"github.com/Atelier-Epita/intranet/pkg/problem"
	"github.com/Atelier-Epita/intranet/services/sales/internal/catalog"
	"github.com/Atelier-Epita/intranet/services/sales/internal/order"
)

func TestPlan(t *testing.T) {
	s := newTree(t)
	work := s.product(t, catalog.ProductInput{SKU: "SRV", Name: "Montage", Kind: catalog.KindService, VATRateBP: 2000, Active: true,
		Tasks: []catalog.TaskTemplate{{Name: "Monter", Mode: catalog.TaskPerOrder, Description: "À deux"}}})
	o := s.create(t, s.input(s.sweats(2), order.LineInput{ProductID: s.Pack.ID, Quantity: 1}, order.LineInput{ProductID: work.ID, Quantity: 1},
		order.LineInput{ProductID: s.Embroidery.ID, Quantity: 1}, order.LineInput{Description: "Frais", Quantity: 1, UnitPriceCents: ptr(int64(5)), VATRateBP: ptr(2000)}))
	if err := s.Catalog.DeleteProduct(ctx, work); err != nil {
		t.Fatal(err)
	}
	p, err := s.Orders.Plan(ctx, o)
	if err != nil || p.OrderID != o.ID || p.Number != o.Number || p.SiteID != "paris" || p.Subject != o.Subject || len(p.Lines) != len(o.Lines) {
		t.Fatalf("plan %+v %v", p, err)
	}
	want := []struct {
		kind       string
		producible bool
	}{{"item", true}, {"option", true}, {"option", true}, {"option", true}, // the back is a service without task, still an option to do
		{"item", false}, {"component", true}, {"component", false}, // a pack is made of its parts
		{"item", true}, {"item", false}, {"item", false}}
	for i, w := range want {
		if l := p.Lines[i]; l.Kind != w.kind || l.Producible != w.producible || l.LineID != o.Lines[i].ID || l.Attributes == nil || l.Tasks == nil {
			t.Errorf("line %d %+v, want %+v", i, l, w)
		}
	}
	if q := p.Lines[1]; q.ParentLineID != o.Lines[0].ID || q.PerParent != 1 || q.Quantity != 2 || q.Personalization[0].Text != "Carpe" {
		t.Errorf("option %+v", q)
	}
	if ts := p.Lines[7].Tasks; len(ts) != 1 || ts[0] != (order.PlanTask{Name: "Monter", Mode: catalog.TaskPerOrder, Description: "À deux"}) {
		t.Errorf("tasks of a deleted product %+v", ts)
	}
}

func TestCreateProject(t *testing.T) {
	s := newTree(t)
	draft := s.create(t, s.input(s.sweats(1)))
	code(t, mustFail(s.Orders.CreateProject(ctx, draft, "")), "order_not_confirmed")
	o := s.confirmed(t, s.input(s.sweats(1)))
	field(t, mustFail(s.Orders.CreateProject(ctx, o, "x")), "preset_id", "invalid")

	s.Projects.Fail = problem.Unavailable("down")
	code(t, mustFail(s.Orders.CreateProject(ctx, o, "")), "unavailable")
	s.Projects.FailSync = problem.Conflict("project_rejected", "too_many_units")
	code(t, mustFail(s.Orders.CreateProject(ctx, o, "")), "project_rejected")
	if len(s.Projects.IDs) != 1 || len(s.Projects.Deleted) != 1 || s.Projects.Deleted[0] != s.Projects.IDs[0] {
		t.Fatalf("a failed project is removed: %v %v", s.Projects.IDs, s.Projects.Deleted)
	}

	// The production is announced before the order knows its project: the plan already answers.
	s.Projects.OnSync = func(project string) {
		stored, err := s.Orders.Load(ctx, o.ID)
		if err != nil || stored.ProjectID != "" {
			t.Errorf("order during the sync %+v %v", stored, err)
		}
		e := order.ProductionEvent{ProjectID: project, OrderID: o.ID, Items: 4, At: s.Clock.Now()}
		if err := s.Orders.SyncProduction(ctx, e); err != nil {
			t.Error(err)
		}
		if stored, _ = s.Orders.Load(ctx, o.ID); stored.Mirror() != nil {
			t.Error("the production shows without a project")
		}
	}
	preset := ids.New()
	got, err := s.Orders.CreateProject(ctx, o, preset)
	if err != nil || got.Status != order.StatusInProduction || got.ProjectID != s.Projects.IDs[1] || got.Mirror() == nil || got.Mirror().Items != 4 {
		t.Fatalf("project %+v %v", got, err)
	}
	if in := s.Projects.Created[1]; in.PresetID != preset || in.OrderID != o.ID || in.Name != "Commande "+o.Number+" — Tenues du club" {
		t.Fatalf("input %+v", in)
	}
	if len(s.Published(t, "sales.order.v1", "sales.order.project_created")) != 1 || len(s.Audits(t, "sales.order.create_project")) != 1 {
		t.Fatal("event or audit")
	}
	code(t, mustFail(s.Orders.CreateProject(ctx, got, "")), "project_exists")
	// A concurrent creation, seen when storing, removes its own project.
	s.Projects.OnSync = nil
	code(t, mustFail(s.Orders.CreateProject(ctx, o, "")), "project_exists")
	if len(s.Projects.Deleted) != 2 {
		t.Fatalf("deleted %v", s.Projects.Deleted)
	}
}

func TestProductionMirror(t *testing.T) {
	s := newTree(t)
	o, err := s.Orders.CreateProject(ctx, s.confirmed(t, s.input(s.sweats(1))), "")
	if err != nil {
		t.Fatal(err)
	}
	start := s.Clock.Now()
	send := func(at time.Duration, done int, change ...func(*order.ProductionEvent)) order.Order {
		t.Helper()
		e := order.ProductionEvent{ProjectID: o.ProjectID, OrderID: o.ID, Items: 4, Done: done, Percent: done * 25, Waiting: 1, Failed: 2,
			Lines: map[string]order.LineProgress{o.Lines[0].ID: {Items: 4, Done: done}}, At: start.Add(at)}
		for _, f := range change {
			f(&e)
		}
		if err := s.Orders.SyncProduction(ctx, e); err != nil {
			t.Fatal(err)
		}
		got, err := s.Orders.Load(ctx, o.ID)
		if err != nil {
			t.Fatal(err)
		}
		return got
	}
	got := send(time.Second, 2)
	if m := got.Mirror(); got.Status != order.StatusInProduction || m.Done != 2 || m.Percent != 50 || m.Waiting != 1 || m.Failed != 2 || m.Lines[o.Lines[0].ID].Done != 2 {
		t.Fatalf("mirror %+v", m)
	}
	if got = send(3*time.Second, 4); got.Status != order.StatusReady {
		t.Fatalf("complete: %s", got.Status)
	}
	// Older events, other projects and other orders change nothing.
	version := got.Version
	send(2*time.Second, 1)
	send(9*time.Second, 1, func(e *order.ProductionEvent) { e.ProjectID = ids.New() })
	send(9*time.Second, 1, func(e *order.ProductionEvent) { e.OrderID = ids.New() })
	if got = send(9*time.Second, 1, func(e *order.ProductionEvent) { e.OrderID = "x" }); got.Version != version || got.Status != order.StatusReady {
		t.Fatalf("ignored events: %+v", got)
	}
	if got = send(4*time.Second, 3); got.Status != order.StatusInProduction {
		t.Fatalf("dropped: %s", got.Status)
	}
	if n := len(s.Published(t, "sales.order.v1", "sales.order.status_changed")); n != 2 {
		t.Fatalf("status events %d", n)
	}
	if n := len(s.Audits(t, "sales.order.sync_production")); n != 3 {
		t.Fatalf("audit records %d", n)
	}
	// Within the same instant, the sequence of the project decides.
	numbered := func(n int64) func(*order.ProductionEvent) { return func(e *order.ProductionEvent) { e.Sequence = n } }
	send(4*time.Second, 2, numbered(8))
	if got = send(4*time.Second, 1, numbered(7)); got.Mirror().Done != 2 {
		t.Fatalf("lower sequence applied: %+v", got.Mirror())
	}
	// Every item done is not enough while a failed one is not replaced or a task is left.
	blocked := func(e *order.ProductionEvent) { e.Blocked = 1 }
	tasks := func(e *order.ProductionEvent) { e.OpenTasks = 2 }
	for i, c := range []struct {
		change []func(*order.ProductionEvent)
		want   string
	}{{[]func(*order.ProductionEvent){blocked}, order.StatusInProduction}, {[]func(*order.ProductionEvent){tasks}, order.StatusInProduction},
		{nil, order.StatusReady}, {[]func(*order.ProductionEvent){tasks}, order.StatusInProduction}, {nil, order.StatusReady},
		{[]func(*order.ProductionEvent){blocked}, order.StatusInProduction}} {
		got = send(4*time.Second, 4, append(c.change, numbered(int64(10+i)))...)
		if got.Status != c.want {
			t.Fatalf("step %d: %s, want %s (%+v)", i, got.Status, c.want, got.Mirror())
		}
	}
	if got.Mirror().Blocked != 1 {
		t.Fatalf("mirror %+v", got.Mirror())
	}
	// An order set ready by hand stays so, and a delivered one is never touched.
	if got, err = s.Orders.ChangeStatus(ctx, got, order.StatusReady); err != nil {
		t.Fatal(err)
	}
	if got = send(5*time.Second, 2); got.Status != order.StatusReady {
		t.Fatalf("ready by hand: %s", got.Status)
	}
	send(6*time.Second, 4)
	if got, err = s.Orders.Load(ctx, o.ID); err == nil {
		got, err = s.Orders.ChangeStatus(ctx, got, order.StatusDelivered)
	}
	if err != nil {
		t.Fatal(err)
	}
	if got = send(7*time.Second, 1); got.Status != order.StatusDelivered || got.Mirror().Done != 1 {
		t.Fatalf("delivered: %+v", got)
	}
	// The progress is not part of the revisions.
	in := s.input(s.keep(got, 1))
	in.Reason = "x"
	if got, err = s.Orders.Update(ctx, got, in); err != nil || got.Mirror() == nil {
		t.Fatalf("amended %v", err)
	}
	if rs, err := s.Orders.Revisions(ctx, got); err != nil || rs[0].Order.Production != nil {
		t.Fatalf("revision %+v %v", rs, err)
	}
}

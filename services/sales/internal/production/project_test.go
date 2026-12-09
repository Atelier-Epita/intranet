package production_test

import (
	"testing"

	"github.com/Atelier-Epita/intranet/pkg/problem"
	"github.com/Atelier-Epita/intranet/services/sales/internal/order"
	"github.com/Atelier-Epita/intranet/services/sales/internal/production"
)

func TestCreateProject(t *testing.T) {
	s := newShop(t)
	o := s.confirmed(t, s.input(3, 2))
	got, err := s.Production.CreateProject(ctx, o)
	if err != nil {
		t.Fatal(err)
	}
	if len(s.Projects.Created) != 1 || got.ProjectID != s.Projects.IDs[0] || got.Status != order.StatusInProduction {
		t.Fatalf("order %+v, projects %+v", got, s.Projects.Created)
	}
	in := s.Projects.Created[0]
	if in.Name != "Commande C-PARIS-2026-0001 — Club" || in.SiteID != "paris" || in.OrderID != o.ID || in.CustomerID != o.CustomerID {
		t.Fatalf("project input %+v", in)
	}
	stored, err := s.Orders.Load(ctx, o.ID)
	if err != nil || stored.ProjectID != got.ProjectID || stored.Status != order.StatusInProduction || stored.Version != o.Version+1 {
		t.Fatalf("stored order %+v %v", stored, err)
	}

	// 3 hoodies and 2 bags: the embroidery service gives no item.
	units := s.units(t, got)
	if len(units) != 5 {
		t.Fatalf("%d items", len(units))
	}
	perOrder := 0
	for _, v := range units[:3] {
		if len(v.Tasks) != 2 || v.Tasks[0].Name != "Broder" || v.Tasks[1].Name != "Emballer" || v.ProjectID != got.ProjectID || v.Status != production.ItemTodo {
			t.Fatalf("hoodie %+v", v)
		}
	}
	for _, v := range units[3:] {
		if len(v.Tasks) != 0 {
			t.Fatalf("bag has tasks: %+v", v)
		}
	}
	orderTasks, err := s.Production.Tasks(ctx, production.TaskFilter{Scope: everything, OrderID: o.ID, OrderLevel: true}, "", 10)
	if err != nil {
		t.Fatal(err)
	}
	for _, x := range orderTasks {
		if x.Name == "Digitaliser le dos" && x.Text == "Dessin commun à toute la commande" && x.ItemID == "" {
			perOrder++
		}
	}
	if len(orderTasks) != 1 || perOrder != 1 {
		t.Fatalf("order tasks %+v", orderTasks)
	}

	if len(s.Published(t, "sales.item.v1", "sales.item.created")) != 1 || len(s.Published(t, "sales.order.v1", "sales.order.project_created")) != 1 ||
		len(s.Audits(t, "sales.order.create_project")) != 1 {
		t.Fatal("events or audit missing")
	}
	h, err := s.Production.History(ctx, units[0].Item)
	if err != nil || len(h) != 1 || h[0].Action != production.ActCreated || h[0].Actor != "00000000-0000-4000-8000-0000000000a1" || h[0].Detail["code"] != units[0].Code {
		t.Fatalf("history %+v %v", h, err)
	}

	code(t, mustFail(s.Production.CreateProject(ctx, stored)), "project_exists")
}

func mustFail[T any](_ T, err error) error { return err }

func TestCreateProjectRefusals(t *testing.T) {
	s := newShop(t)
	draft, err := s.Orders.Prepare(ctx, s.input(1, 0))
	if err == nil {
		draft, err = s.Orders.Create(ctx, draft)
	}
	if err != nil {
		t.Fatal(err)
	}
	code(t, mustFail(s.Production.CreateProject(ctx, draft)), "order_not_confirmed")

	o := s.confirmed(t, s.input(1, 0))
	s.Projects.Fail = problem.Forbidden("projects permission required")
	code(t, mustFail(s.Production.CreateProject(ctx, o)), "forbidden")
	if len(s.units(t, o)) != 0 {
		t.Fatal("items stored although the project was refused")
	}
	if got, _ := s.Orders.Load(ctx, o.ID); got.ProjectID != "" || got.Status != order.StatusConfirmed {
		t.Fatalf("order changed: %+v", got)
	}

	huge := s.confirmed(t, s.input(production.MaxUnitsPerLine+1, 0))
	field(t, mustFail(s.Production.CreateProject(ctx, huge)), "lines", "too_many_units")
	if len(s.Projects.Created) != 0 {
		t.Fatal("a project was created for an order that cannot be produced")
	}
}

func TestCreateProjectRemovesTheProjectOnFailure(t *testing.T) {
	s := newShop(t)
	// The same code for every unit collides with itself on every attempt.
	s.Production.Codes = func() string { return "P-00000001" }
	o := s.confirmed(t, s.input(2, 0))
	err := mustFail(s.Production.CreateProject(ctx, o))
	code(t, err, "item_exists")
	if len(s.Projects.IDs) != 1 || len(s.Projects.Deleted) != 1 || s.Projects.Deleted[0] != s.Projects.IDs[0] {
		t.Fatalf("project not removed: created %v deleted %v", s.Projects.IDs, s.Projects.Deleted)
	}
	if got, _ := s.Orders.Load(ctx, o.ID); got.ProjectID != "" {
		t.Fatal("order linked to a removed project")
	}
}

func TestCreateProjectRetriesCodeCollisions(t *testing.T) {
	s := newShop(t)
	s.produced(t, 1, 0)
	taken := s.units(t, s.mustOrder(t))[0].Code
	// Dry run: three codes; first attempt: the taken code twice; second attempt: fresh codes.
	s.codes.script = []string{"P-AAAAAAA1", "P-AAAAAAA2", taken, "P-AAAAAAA3", "P-AAAAAAA4", "P-AAAAAAA5", "P-AAAAAAA6"}
	o, err := s.Production.CreateProject(ctx, s.confirmed(t, s.input(2, 0)))
	if err != nil || o.ProjectID == "" || len(s.Projects.Deleted) != 0 {
		t.Fatalf("retry failed: %v %+v", err, s.Projects.Deleted)
	}
	if n := len(s.units(t, o)); n != 2 {
		t.Fatalf("%d items after the retry", n)
	}
}

func (s *shop) mustOrder(t *testing.T) order.Order {
	t.Helper()
	list, err := s.Orders.List(ctx, order.Filter{Scope: everything}, "", 10)
	if err != nil || len(list) == 0 {
		t.Fatalf("orders %v %v", list, err)
	}
	return list[0]
}

func TestSync(t *testing.T) {
	s := newShop(t)
	o := s.produced(t, 3, 0)
	code(t, mustFail(s.Production.Sync(ctx, s.confirmed(t, s.input(1, 0)))), "no_project")

	amend := func(o order.Order, qty int64) order.Order {
		t.Helper()
		in := s.input(qty, 0)
		in.Lines[0].ID, in.Lines[1].ID, in.Reason = o.Lines[0].ID, o.Lines[1].ID, "changement de quantité"
		got, err := s.Orders.Update(ctx, o, in)
		if err != nil {
			t.Fatalf("amend: %v", err)
		}
		return got
	}

	// More hoodies: the two new units get items and their per-unit tasks only.
	o = amend(o, 5)
	res, err := s.Production.Sync(ctx, o)
	if err != nil || res != (production.Synced{Created: 2, Tasks: 4}) {
		t.Fatalf("sync up: %+v %v", res, err)
	}
	units := s.units(t, o)
	if len(units) != 5 || units[4].Index != 5 || units[4].Count != 5 || len(units[4].Tasks) != 2 {
		t.Fatalf("units after sync: %d", len(units))
	}
	if res, err = s.Production.Sync(ctx, o); err != nil || res != (production.Synced{}) {
		t.Fatalf("second sync must change nothing: %+v %v", res, err)
	}
	if len(s.Published(t, "sales.item.v1", "sales.item.synced")) != 1 || len(s.Audits(t, "sales.order.sync_items")) != 1 {
		t.Fatal("sync events or audit")
	}

	// Fewer hoodies: the last unit already started stays, an untouched one is cancelled.
	s.set(t, task(t, units[4], "Broder"), production.TaskInProgress)
	o = amend(o, 3)
	res, err = s.Production.Sync(ctx, o)
	if err != nil || res != (production.Synced{Cancelled: 1, Kept: 1}) {
		t.Fatalf("sync down: %+v %v", res, err)
	}
	if got := s.item(t, units[3].ID); got.Status != production.ItemCancelled {
		t.Fatalf("untouched surplus unit: %s", got.Status)
	}
	if got := s.item(t, units[4].ID); got.Status != production.ItemInProgress {
		t.Fatalf("started surplus unit: %s", got.Status)
	}
	// A cancelled item takes no more work.
	code(t, mustFail(s.Production.SetStatus(ctx, task(t, units[3], "Broder"), production.TaskInProgress, false)), "item_inactive")

	closed, err := s.Orders.ChangeStatus(ctx, o, order.StatusCancelled)
	if err != nil {
		t.Fatal(err)
	}
	code(t, mustFail(s.Production.Sync(ctx, closed)), "order_locked")
}

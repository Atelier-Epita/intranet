package production_test

import (
	"slices"
	"testing"

	"github.com/Atelier-Epita/intranet/pkg/authzclient"
	"github.com/Atelier-Epita/intranet/services/sales/internal/production"
)

func TestItemsFilters(t *testing.T) {
	s := newShop(t)
	o := s.produced(t, 3, 1)
	other := s.produced(t, 1, 0)
	u := s.units(t, o)
	g := groupOf(t, s, "Carton", u[0], u[1])
	list := func(f production.ItemFilter, limit int, after string) []production.View {
		t.Helper()
		f.Scope = everything
		vs, err := s.Production.Items(ctx, f, after, limit)
		if err != nil {
			t.Fatal(err)
		}
		return vs
	}
	if n := len(list(production.ItemFilter{OrderID: o.ID}, 100, "")); n != 5 { // 4 units and the group
		t.Fatalf("order items: %d", n)
	}
	if n := len(list(production.ItemFilter{ProjectID: other.ProjectID}, 100, "")); n != 1 {
		t.Fatalf("project items: %d", n)
	}
	if n := len(list(production.ItemFilter{OrderID: o.ID, Kind: production.KindGroup}, 100, "")); n != 1 {
		t.Fatalf("groups: %d", n)
	}
	if roots := list(production.ItemFilter{OrderID: o.ID, Roots: true}, 100, ""); len(roots) != 3 { // 2 loose units and the group
		t.Fatalf("roots: %d", len(roots))
	}
	if kids := list(production.ItemFilter{ParentID: g.ID}, 100, ""); len(kids) != 2 {
		t.Fatalf("children: %d", len(kids))
	}
	if n := len(list(production.ItemFilter{LineID: u[0].LineID}, 100, "")); n != 4 { // 3 hoodies and the group of the line
		t.Fatalf("line items: %d", n)
	}
	s.set(t, task(t, u[2], "Broder"), production.TaskInProgress)
	if got := list(production.ItemFilter{OrderID: o.ID, Status: production.ItemInProgress}, 100, ""); len(got) != 1 || got[0].ID != u[2].ID {
		t.Fatalf("in progress: %+v", got)
	}
	// Pages follow the ID order.
	first := list(production.ItemFilter{OrderID: o.ID}, 2, "")
	second := list(production.ItemFilter{OrderID: o.ID}, 2, first[1].ID)
	if len(first) != 2 || len(second) != 2 || first[1].ID >= second[0].ID || !slices.IsSorted(idsOf(append(first, second...))) {
		t.Fatalf("paging: %v %v", idsOf(first), idsOf(second))
	}
}

func TestItemsScope(t *testing.T) {
	s := newShop(t)
	o := s.produced(t, 2, 0)
	other := s.produced(t, 1, 0)
	count := func(sc authzclient.Scope) int {
		t.Helper()
		vs, err := s.Production.Items(ctx, production.ItemFilter{Scope: sc}, "", 100)
		if err != nil {
			t.Fatal(err)
		}
		return len(vs)
	}
	one := s.units(t, other)[0].ID
	for name, c := range map[string]struct {
		scope authzclient.Scope
		want  int
	}{
		"everything": {everything, 3},
		"site":       {authzclient.Scope{Sites: []string{"paris"}}, 3},
		"other site": {authzclient.Scope{Sites: []string{"lyon"}}, 0},
		"project":    {authzclient.Scope{Projects: []string{o.ProjectID}}, 2},
		"item":       {authzclient.Scope{IDs: []string{one}}, 1},
		"nothing":    {authzclient.Scope{}, 0},
	} {
		if got := count(c.scope); got != c.want {
			t.Errorf("%s: %d items, want %d", name, got, c.want)
		}
	}
	tasks, err := s.Production.Tasks(ctx, production.TaskFilter{Scope: authzclient.Scope{Projects: []string{o.ProjectID}}}, "", 100)
	if err != nil || len(tasks) != 5 { // 2 hoodies × 2 tasks and the order task
		t.Fatalf("scoped tasks: %d %v", len(tasks), err)
	}
	if tasks, _ = s.Production.Tasks(ctx, production.TaskFilter{Scope: authzclient.Scope{}}, "", 100); len(tasks) != 0 {
		t.Fatal("empty scope returned tasks")
	}
}

func TestTasksFilters(t *testing.T) {
	s := newShop(t)
	o := s.produced(t, 2, 0)
	u := s.units(t, o)
	a := worker
	if _, err := s.Production.Update(ctx, task(t, u[0], "Broder"), production.TaskPatch{AssigneeID: &a}); err != nil {
		t.Fatal(err)
	}
	s.set(t, task(t, u[1], "Emballer"), production.TaskDone)
	list := func(f production.TaskFilter) []production.Task {
		t.Helper()
		f.Scope = everything
		ts, err := s.Production.Tasks(ctx, f, "", 100)
		if err != nil {
			t.Fatal(err)
		}
		return ts
	}
	for name, c := range map[string]struct {
		f    production.TaskFilter
		want int
	}{
		"order":     {production.TaskFilter{OrderID: o.ID}, 5},
		"item":      {production.TaskFilter{ItemID: u[0].ID}, 2},
		"assignee":  {production.TaskFilter{Assignee: worker}, 1},
		"done":      {production.TaskFilter{Status: production.TaskDone}, 1},
		"todo":      {production.TaskFilter{OrderID: o.ID, Status: production.TaskTodo}, 4},
		"per order": {production.TaskFilter{OrderID: o.ID, OrderLevel: true}, 1},
	} {
		if got := len(list(c.f)); got != c.want {
			t.Errorf("%s: %d tasks, want %d", name, got, c.want)
		}
	}
}

func TestScanning(t *testing.T) {
	s := newShop(t)
	o := s.produced(t, 1, 0)
	v := s.units(t, o)[0]
	for _, typed := range []string{v.Code, " " + v.Code + " ", "p-" + v.Code[2:]} {
		got, err := s.Production.Scanned(ctx, typed)
		if err != nil || got.ID != v.ID || len(got.Tasks) != 2 || len(got.Children) != 0 {
			t.Fatalf("scan %q: %+v %v", typed, got, err)
		}
	}
	for _, bad := range []string{"", "A-7K3QZ0MD", "P-ZZZZZZZZ", "nope"} {
		code(t, mustFail(s.Production.Scanned(ctx, bad)), "item_not_found")
	}
	code(t, mustFail(s.Production.Item(ctx, "nope")), "item_not_found")
	code(t, mustFail(s.Production.Task(ctx, "nope")), "task_not_found")
}

func TestProgress(t *testing.T) {
	s := newShop(t)
	o := s.produced(t, 3, 1)
	p, err := s.Production.Progress(ctx, production.ItemFilter{Scope: everything, OrderID: o.ID})
	if err != nil || p.Items != 4 || p.Done != 0 || p.Percent != 0 || p.TasksTotal != 7 || p.Tasks["todo"] != 7 {
		t.Fatalf("initial progress %+v %v", p, err)
	}
	h := s.units(t, o)[0]
	s.set(t, task(t, h, "Broder"), production.TaskDone)
	s.set(t, task(t, h, "Emballer"), production.TaskDone)
	bag := s.units(t, o)[3]
	done := production.ItemDone
	if _, err := s.Production.UpdateItem(ctx, bag.Item, production.ItemPatch{Status: &done}); err != nil {
		t.Fatal(err)
	}
	p, err = s.Production.Progress(ctx, production.ItemFilter{Scope: everything, ProjectID: o.ProjectID})
	if err != nil || p.Items != 4 || p.Done != 2 || p.Percent != 50 || p.Tasks["done"] != 2 || p.Tasks["todo"] != 5 {
		t.Fatalf("progress %+v %v", p, err)
	}
	p, err = s.Production.Progress(ctx, production.ItemFilter{Scope: authzclient.Scope{Sites: []string{"lyon"}}, OrderID: o.ID})
	if err != nil || p.Items != 0 || p.TasksTotal != 0 {
		t.Fatalf("out of scope %+v %v", p, err)
	}
}

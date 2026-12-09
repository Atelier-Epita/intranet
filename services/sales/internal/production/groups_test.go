package production_test

import (
	"testing"

	"github.com/Atelier-Epita/intranet/pkg/ids"
	"github.com/Atelier-Epita/intranet/pkg/problem"
	"github.com/Atelier-Epita/intranet/services/sales/internal/production"
)

func groupOf(t *testing.T, s *shop, name string, vs ...production.View) production.Item {
	t.Helper()
	list := make([]string, len(vs))
	for i, v := range vs {
		list[i] = v.ID
	}
	g, err := s.Production.Group(ctx, vs[0].OrderID, production.GroupInput{Name: name, ItemIDs: list})
	if err != nil {
		t.Fatalf("group: %v", err)
	}
	return g
}

func TestGroupAndCascade(t *testing.T) {
	s := newShop(t)
	o := s.produced(t, 3, 1)
	hoodies := s.units(t, o)[:3]
	g := groupOf(t, s, "  Carton 1 ", hoodies...)
	if g.Kind != production.KindGroup || g.Name != "Carton 1" || g.Code == "" || g.ProjectID != o.ProjectID || g.LineID != hoodies[0].LineID ||
		g.ProductID != s.Hoodie.ID || g.Status != production.ItemTodo || g.ParentID != "" {
		t.Fatalf("group %+v", g)
	}
	for _, h := range hoodies {
		if got := s.item(t, h.ID); got.ParentID != g.ID {
			t.Fatalf("child %s has parent %q", h.Code, got.ParentID)
		}
	}
	if len(s.Published(t, "sales.item.v1", "sales.item.grouped")) != 1 || len(s.Audits(t, "sales.item.group")) != 1 {
		t.Fatal("events or audit")
	}

	// Scanning the group lists its children with their tasks.
	scanned, err := s.Production.Scanned(ctx, g.Code)
	if err != nil || len(scanned.Children) != 3 || len(scanned.Children[0].Tasks) != 2 || scanned.ID != g.ID {
		t.Fatalf("scan %+v %v", scanned, err)
	}

	// A task of the group acts on the same-named task of every child with cascade...
	pack, err := s.Production.AddTask(ctx, g, production.TaskInput{Name: "Emballer"})
	if err != nil {
		t.Fatal(err)
	}
	changed, err := s.Production.SetStatus(ctx, pack, production.TaskDone, true)
	if err != nil || len(changed) != 4 {
		t.Fatalf("cascade: %d tasks %v", len(changed), err)
	}
	for _, h := range s.children(t, g) {
		if task(t, h, "Emballer").Status != production.TaskDone || task(t, h, "Broder").Status != production.TaskTodo || h.Status != production.ItemInProgress {
			t.Fatalf("child after cascade %+v", h)
		}
	}
	// ...and only on the group without it.
	broder, err := s.Production.AddTask(ctx, s.item(t, g.ID), production.TaskInput{Name: "Broder"})
	if err != nil {
		t.Fatal(err)
	}
	if changed, err = s.Production.SetStatus(ctx, broder, production.TaskDone, false); err != nil || len(changed) != 1 {
		t.Fatalf("no cascade: %d %v", len(changed), err)
	}
	for _, h := range s.children(t, g) {
		if task(t, h, "Broder").Status != production.TaskTodo {
			t.Fatal("a task changed without cascade")
		}
	}
	// The group is done once its own tasks and every child are.
	for _, h := range s.children(t, g) {
		s.set(t, task(t, h, "Broder"), production.TaskDone)
	}
	if got := s.item(t, g.ID); got.Status != production.ItemDone {
		t.Fatalf("group %s", got.Status)
	}
	// A reopened child reopens the group.
	s.set(t, task(t, s.children(t, g)[0], "Broder"), production.TaskTodo)
	if got := s.item(t, g.ID); got.Status != production.ItemInProgress {
		t.Fatalf("group after reopening: %s", got.Status)
	}
	// Cascading a status the children already have changes nothing.
	again, err := s.Production.SetStatus(ctx, s.taskOf(t, g, "Emballer"), production.TaskDone, true)
	if err != nil || len(again) != 0 {
		t.Fatalf("idempotent cascade: %d %v", len(again), err)
	}
}

func TestGroupRefusals(t *testing.T) {
	s := newShop(t)
	o := s.produced(t, 3, 0)
	other := s.produced(t, 1, 0)
	u, ou := s.units(t, o), s.units(t, other)
	g := groupOf(t, s, "Carton", u[0], u[1])

	for name, list := range map[string][]string{
		"already grouped":  {u[0].ID, u[2].ID},
		"a group":          {g.ID},
		"another order":    {u[2].ID, ou[0].ID},
		"unknown":          {u[2].ID, ids.New()},
		"duplicates":       {u[2].ID, u[2].ID},
		"not an ID":        {"nope"},
		"nothing to group": {},
	} {
		_, err := s.Production.Group(ctx, o.ID, production.GroupInput{Name: "Autre", ItemIDs: list})
		if got := problem.From(err).Fields["item_ids"]; got != "invalid" {
			t.Errorf("%s: %v", name, err)
		}
	}
	_, err := s.Production.Group(ctx, o.ID, production.GroupInput{Name: " ", ItemIDs: []string{u[2].ID}})
	field(t, err, "name", "required")

	// An order without project has nothing to group.
	unproduced := s.confirmed(t, s.input(1, 0))
	_, err = s.Production.Group(ctx, unproduced.ID, production.GroupInput{Name: "x", ItemIDs: []string{u[2].ID}})
	code(t, err, "no_project")
}

func TestUngroup(t *testing.T) {
	s := newShop(t)
	o := s.produced(t, 3, 0)
	u := s.units(t, o)
	g := groupOf(t, s, "Carton", u[0], u[1], u[2])
	pack, err := s.Production.AddTask(ctx, g, production.TaskInput{Name: "Emballer le carton"})
	if err != nil {
		t.Fatal(err)
	}

	// Detaching a child keeps the group and recomputes it.
	if err := s.Production.Ungroup(ctx, s.item(t, u[0].ID)); err != nil {
		t.Fatal(err)
	}
	if s.item(t, u[0].ID).ParentID != "" || len(s.children(t, g)) != 2 {
		t.Fatal("child still grouped")
	}
	code(t, s.Production.Ungroup(ctx, s.item(t, u[0].ID)), "not_grouped")

	// Disbanding removes the group and its tasks, keeps the children and the history.
	if err := s.Production.Ungroup(ctx, s.item(t, g.ID)); err != nil {
		t.Fatal(err)
	}
	code(t, mustFail(s.Production.Item(ctx, g.ID)), "item_not_found")
	code(t, mustFail(s.Production.Task(ctx, pack.ID)), "task_not_found")
	for _, v := range s.units(t, o) {
		if v.ParentID != "" || v.Status == production.ItemCancelled {
			t.Fatalf("child after disband %+v", v)
		}
	}
	h, err := s.Production.History(ctx, g)
	if err != nil || h[0].Action != production.ActCancelled || h[0].Detail["reason"] != "disbanded" {
		t.Fatalf("group history %+v %v", h, err)
	}
	if len(s.Published(t, "sales.item.v1", "sales.item.ungrouped")) != 2 || len(s.Audits(t, "sales.item.ungroup")) != 2 {
		t.Fatal("events or audit")
	}
}

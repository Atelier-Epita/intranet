package maintenance_test

import (
	"testing"
	"time"

	"github.com/Atelier-Epita/intranet/pkg/authzclient"
	"github.com/Atelier-Epita/intranet/pkg/problem"
	"github.com/Atelier-Epita/intranet/services/inventory/internal/item"
	"github.com/Atelier-Epita/intranet/services/inventory/internal/maintenance"
	"github.com/Atelier-Epita/intranet/services/inventory/internal/testenv"
)

func ptr[T any](v T) *T { return &v }

func newItem(t *testing.T, e *testenv.Env) item.Item {
	t.Helper()
	it, err := e.Items.Create(testenv.Ctx(), item.Input{Fields: item.Fields{Kind: item.KindMachine, Name: "Laser", SiteID: "paris", ProjectID: "p1"}})
	if err != nil {
		t.Fatal(err)
	}
	return it
}

func TestValidate(t *testing.T) {
	bad := []maintenance.Input{{}, {ItemID: "i", Title: "t"}, {ItemID: "i", Title: "t", EveryDays: -1},
		{ItemID: "i", Title: " ", EveryDays: 1}, {ItemID: "i", Title: "t", EveryUses: 1, AssigneeID: string(make([]byte, 65))}}
	for i, in := range bad {
		if in.Validate() == nil {
			t.Errorf("input %d accepted", i)
		}
	}
}

func TestPlansByDays(t *testing.T) {
	e := testenv.New(t)
	ctx := testenv.Ctx()
	it := newItem(t, e)
	pl, err := e.Maintenance.Create(ctx, maintenance.Input{ItemID: it.ID, Title: " Nettoyer la lentille ", EveryDays: 7, AssigneeID: "u2"})
	if err != nil || pl.Title != "Nettoyer la lentille" || pl.ProjectID != "p1" || !pl.NextDueAt.Equal(e.Clock.Now().AddDate(0, 0, 7)) {
		t.Fatalf("create %+v %v", pl, err)
	}
	if _, err := e.Maintenance.Create(ctx, maintenance.Input{ItemID: "missing", Title: "x", EveryDays: 1}); problem.From(err).Fields["item_id"] != "not_found" {
		t.Fatal(err)
	}
	if n, err := e.Maintenance.Generate(ctx); err != nil || n != 0 {
		t.Fatalf("early generate %d %v", n, err)
	}
	e.Clock.Add(8 * 24 * time.Hour)
	if n, err := e.Maintenance.Generate(ctx); err != nil || n != 1 {
		t.Fatalf("generate %d %v", n, err)
	}
	if n, _ := e.Maintenance.Generate(ctx); n != 0 {
		t.Fatal("task opened twice")
	}
	all := authzclient.Scope{All: true}
	tasks, err := e.Maintenance.Tasks(ctx, maintenance.Filter{Assignee: "u2", Scope: all}, "", 10)
	if err != nil || len(tasks) != 1 || tasks[0].Reason != maintenance.ReasonDays || tasks[0].Title != pl.Title {
		t.Fatalf("tasks %+v %v", tasks, err)
	}
	if more, _ := e.Maintenance.Tasks(ctx, maintenance.Filter{Scope: all}, tasks[0].ID, 10); len(more) != 0 {
		t.Fatal("cursor ignored")
	}
	if _, err := e.Maintenance.Complete(ctx, tasks[0].ID, string(make([]rune, 4001))); err == nil {
		t.Fatal("long notes accepted")
	}
	done, err := e.Maintenance.Complete(ctx, tasks[0].ID, "ok")
	if err != nil || done.OpenTask != nil || !done.NextDueAt.Equal(e.Clock.Now().AddDate(0, 0, 7)) {
		t.Fatalf("complete %+v %v", done, err)
	}
	if _, err := e.Maintenance.Complete(ctx, tasks[0].ID, ""); problem.From(err).Code != "task_not_found" {
		t.Fatal(err)
	}
	upd, err := e.Maintenance.Update(ctx, pl.ID, maintenance.Patch{Title: ptr("Lentille"), Description: ptr("d"),
		EveryDays: ptr(0), EveryUses: ptr(3), AssigneeID: ptr(""), Active: ptr(true)})
	if err != nil || upd.NextDueAt != nil || upd.EveryUses != 3 {
		t.Fatalf("update %+v %v", upd, err)
	}
	if _, err := e.Maintenance.Update(ctx, pl.ID, maintenance.Patch{EveryUses: ptr(0)}); err == nil {
		t.Fatal("plan without schedule accepted")
	}
	ps, err := e.Maintenance.List(ctx, maintenance.Filter{Site: "paris", ItemID: it.ID, Scope: authzclient.Scope{Projects: []string{"p1"}}}, "", 10)
	if err != nil || len(ps) != 1 {
		t.Fatalf("list %d %v", len(ps), err)
	}
	if err := e.Maintenance.Delete(ctx, pl.ID); err != nil {
		t.Fatal(err)
	}
	if _, err := e.Maintenance.Load(ctx, pl.ID); problem.From(err).Code != "plan_not_found" {
		t.Fatal(err)
	}
	if err := e.Maintenance.Delete(ctx, pl.ID); err == nil {
		t.Fatal("deleted twice")
	}
	if _, err := e.Maintenance.Update(ctx, pl.ID, maintenance.Patch{}); err == nil {
		t.Fatal("deleted plan updated")
	}
	want := []string{maintenance.EventPlanCreated, maintenance.EventTaskDue, maintenance.EventTaskCompleted,
		maintenance.EventPlanUpdated, maintenance.EventPlanDeleted}
	if got := e.EventTypes(t, "inventory.maintenance.v1"); len(got) != len(want) || got[1] != want[1] || got[4] != want[4] {
		t.Fatalf("events %v", got)
	}
}

func TestPlansByUses(t *testing.T) {
	e := testenv.New(t)
	ctx := testenv.Ctx()
	it := newItem(t, e)
	start := e.Clock.Now().Add(-time.Hour)
	pl, err := e.Maintenance.Create(ctx, maintenance.Input{ItemID: it.ID, Title: "Graisser", EveryUses: 2, StartAt: &start})
	if err != nil || pl.NextDueAt != nil {
		t.Fatalf("create %+v %v", pl, err)
	}
	for i, sheet := range []string{"s1", "s2"} {
		if n, _ := e.Maintenance.Generate(ctx); n != 0 {
			t.Fatalf("generate after %d uses", i)
		}
		if err := e.Items.CheckOut(ctx, it.ID, sheet); err != nil {
			t.Fatal(err)
		}
		if err := e.Items.Return(ctx, it.ID, sheet); err != nil {
			t.Fatal(err)
		}
	}
	if n, err := e.Maintenance.Generate(ctx); err != nil || n != 1 {
		t.Fatalf("generate %d %v", n, err)
	}
	got, err := e.Maintenance.Load(ctx, pl.ID)
	if err != nil || got.OpenTask == nil || got.OpenTask.Reason != maintenance.ReasonUses {
		t.Fatalf("task %+v %v", got.OpenTask, err)
	}
	owner, err := e.Maintenance.PlanOfTask(ctx, got.OpenTask.ID)
	if err != nil || owner.ID != pl.ID {
		t.Fatal(err)
	}
	done, err := e.Maintenance.Complete(ctx, got.OpenTask.ID, "")
	if err != nil || done.LastDoneUses != 2 {
		t.Fatalf("complete %+v %v", done, err)
	}
}

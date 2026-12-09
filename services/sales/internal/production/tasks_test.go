package production_test

import (
	"strings"
	"testing"

	"github.com/Atelier-Epita/intranet/services/sales/internal/order"
	"github.com/Atelier-Epita/intranet/services/sales/internal/production"
)

const worker = "00000000-0000-4000-8000-0000000000b2"

func TestTaskStatusDrivesTheItem(t *testing.T) {
	s := newShop(t)
	o := s.produced(t, 2, 0)
	v := s.units(t, o)[0]
	broder, emballer := task(t, v, "Broder"), task(t, v, "Emballer")

	changed := s.set(t, broder, production.TaskInProgress)
	if len(changed) != 1 || changed[0].Status != production.TaskInProgress || changed[0].StartedAt == nil || changed[0].DoneAt != nil {
		t.Fatalf("started: %+v", changed)
	}
	if got := s.item(t, v.ID); got.Status != production.ItemInProgress {
		t.Fatalf("item %s", got.Status)
	}
	broder = s.set(t, changed[0], production.TaskDone)[0]
	if broder.DoneAt == nil || broder.StartedAt == nil {
		t.Fatalf("done: %+v", broder)
	}
	if got := s.item(t, v.ID); got.Status != production.ItemInProgress {
		t.Fatalf("one task left: %s", got.Status)
	}
	s.set(t, emballer, production.TaskSkipped)
	if got := s.item(t, v.ID); got.Status != production.ItemDone {
		t.Fatalf("all done or skipped: %s", got.Status)
	}
	// Reopening a task reopens the item.
	reopened := s.set(t, task(t, s.units(t, o)[0], "Broder"), production.TaskTodo)[0]
	if reopened.DoneAt != nil || s.item(t, v.ID).Status != production.ItemInProgress {
		t.Fatalf("reopened: %+v", reopened)
	}
	// Setting the status it already has changes nothing.
	if out := s.set(t, reopened, production.TaskTodo); len(out) != 0 {
		t.Fatalf("no-op returned %+v", out)
	}

	if len(s.Published(t, "sales.task.v1", "sales.task.status_changed")) != 4 || len(s.Audits(t, "sales.task.update_status")) != 4 {
		t.Fatal("events or audit")
	}
	h, err := s.Production.History(ctx, v.Item)
	if err != nil || len(h) != 5 || h[0].Action != production.ActTaskStatus || h[0].Detail["to"] != "todo" || h[0].Detail["from"] != "done" ||
		h[len(h)-1].Action != production.ActCreated {
		t.Fatalf("history %+v %v", h, err)
	}

	code(t, mustFail(s.Production.SetStatus(ctx, broder, production.TaskFailed, false)), "use_failure_report")
	field(t, mustFail(s.Production.SetStatus(ctx, broder, "nope", false)), "status", "oneof")
}

func TestOrderLevelTaskHasNoItem(t *testing.T) {
	s := newShop(t)
	o := s.produced(t, 2, 0)
	tasks, err := s.Production.Tasks(ctx, production.TaskFilter{Scope: everything, OrderID: o.ID, OrderLevel: true}, "", 10)
	if err != nil || len(tasks) != 1 {
		t.Fatalf("%v %+v", err, tasks)
	}
	done := s.set(t, tasks[0], production.TaskDone)
	if len(done) != 1 || done[0].ItemID != "" {
		t.Fatalf("%+v", done)
	}
	for _, v := range s.units(t, o) {
		if v.Status != production.ItemTodo {
			t.Fatalf("an order task changed item %s to %s", v.Code, v.Status)
		}
	}
	if len(s.Published(t, "sales.task.v1", "sales.task.status_changed")) != 1 {
		t.Fatal("event")
	}
}

func TestClosedOrdersTakeNoMoreWork(t *testing.T) {
	s := newShop(t)
	o := s.produced(t, 1, 0)
	v := s.units(t, o)[0]
	if _, err := s.Orders.ChangeStatus(ctx, o, order.StatusCancelled); err != nil {
		t.Fatal(err)
	}
	code(t, mustFail(s.Production.SetStatus(ctx, task(t, v, "Broder"), production.TaskDone, false)), "order_locked")
	a := worker
	code(t, mustFail(s.Production.Update(ctx, task(t, v, "Broder"), production.TaskPatch{AssigneeID: &a})), "order_locked")
	code(t, mustFail(s.Production.AddTask(ctx, v.Item, production.TaskInput{Name: "Plus"})), "order_locked")
}

func TestUpdateTask(t *testing.T) {
	s := newShop(t)
	o := s.produced(t, 1, 0)
	broder := task(t, s.units(t, o)[0], "Broder")
	text, assets, bad := "Texte du devis : « Léa »", []string{"01JCQSTM0R0000000000000001"}, "x"
	got, err := s.Production.Update(ctx, broder, production.TaskPatch{AssigneeID: ptr(worker), Text: &text, AssetIDs: &assets})
	if err != nil || got.AssigneeID != worker || got.Text != text || len(got.AssetIDs) != 1 || got.Version != broder.Version+1 {
		t.Fatalf("update %+v %v", got, err)
	}
	// Nil fields are kept; an empty assignee unassigns.
	got, err = s.Production.Update(ctx, got, production.TaskPatch{AssigneeID: ptr("")})
	if err != nil || got.AssigneeID != "" || got.Text != text || len(got.AssetIDs) != 1 {
		t.Fatalf("unassign %+v %v", got, err)
	}
	field(t, mustFail(s.Production.Update(ctx, got, production.TaskPatch{AssigneeID: &bad})), "assignee_id", "invalid")
	field(t, mustFail(s.Production.Update(ctx, got, production.TaskPatch{AssetIDs: &[]string{"nope"}})), "asset_ids", "invalid")
	long := strings.Repeat("é", production.MaxText+1)
	field(t, mustFail(s.Production.Update(ctx, got, production.TaskPatch{Text: &long})), "text", "max")
	// A stale copy is refused.
	code(t, mustFail(s.Production.Update(ctx, broder, production.TaskPatch{Text: &text})), "concurrent_modification")
	if len(s.Published(t, "sales.task.v1", "sales.task.updated")) != 2 || len(s.Audits(t, "sales.task.update")) != 2 {
		t.Fatal("events or audit")
	}
}

func ptr[T any](v T) *T { return &v }

func TestAddTask(t *testing.T) {
	s := newShop(t)
	o := s.produced(t, 1, 1)
	hoodie, bag := s.units(t, o)[0], s.units(t, o)[1]
	s.set(t, task(t, hoodie, "Broder"), production.TaskDone)
	s.set(t, task(t, hoodie, "Emballer"), production.TaskDone)
	if s.item(t, hoodie.ID).Status != production.ItemDone {
		t.Fatal("hoodie not done")
	}
	added, err := s.Production.AddTask(ctx, hoodie.Item, production.TaskInput{Name: "  Reprise du col ", Text: "à la main", AssigneeID: worker})
	if err != nil || added.Name != "Reprise du col" || added.Position != 3 || added.AssigneeID != worker || added.Status != production.TaskTodo ||
		added.ItemID != hoodie.ID || added.ProjectID != o.ProjectID {
		t.Fatalf("added %+v %v", added, err)
	}
	if s.item(t, hoodie.ID).Status != production.ItemInProgress {
		t.Fatal("a new task must reopen a done item")
	}
	// An item without template tasks can get its first one.
	if _, err := s.Production.AddTask(ctx, bag.Item, production.TaskInput{Name: "Étiqueter"}); err != nil {
		t.Fatal(err)
	}
	field(t, mustFail(s.Production.AddTask(ctx, bag.Item, production.TaskInput{Name: "  "})), "name", "required")
	field(t, mustFail(s.Production.AddTask(ctx, bag.Item, production.TaskInput{Name: "x", AssigneeID: "nope"})), "assignee_id", "invalid")
	if len(s.Published(t, "sales.task.v1", "sales.task.created")) != 2 || len(s.Audits(t, "sales.task.create")) != 2 {
		t.Fatal("events or audit")
	}
}

func TestUpdateItem(t *testing.T) {
	s := newShop(t)
	o := s.produced(t, 1, 1)
	hoodie, bag := s.units(t, o)[0], s.units(t, o)[1]
	notes := "  Broder en doré "
	got, err := s.Production.UpdateItem(ctx, hoodie.Item, production.ItemPatch{Notes: &notes})
	if err != nil || got.Notes != "Broder en doré" {
		t.Fatalf("notes %+v %v", got, err)
	}
	// An item without tasks is marked done by hand; one with tasks follows its tasks.
	done := production.ItemDone
	got, err = s.Production.UpdateItem(ctx, bag.Item, production.ItemPatch{Status: &done})
	if err != nil || got.Status != production.ItemDone {
		t.Fatalf("bag %+v %v", got, err)
	}
	todo := production.ItemTodo
	if got, err = s.Production.UpdateItem(ctx, got, production.ItemPatch{Status: &todo}); err != nil || got.Status != production.ItemTodo {
		t.Fatalf("bag back %+v %v", got, err)
	}
	code(t, mustFail(s.Production.UpdateItem(ctx, bag.Item, production.ItemPatch{Status: &done})), "concurrent_modification")
	fresh := s.item(t, hoodie.ID)
	code(t, mustFail(s.Production.UpdateItem(ctx, fresh, production.ItemPatch{Status: &done})), "item_has_tasks")
	bagNow := s.item(t, bag.ID)
	odd := "in_progress"
	field(t, mustFail(s.Production.UpdateItem(ctx, bagNow, production.ItemPatch{Status: &odd})), "status", "oneof")
	long := strings.Repeat("a", production.MaxText+1)
	field(t, mustFail(s.Production.UpdateItem(ctx, fresh, production.ItemPatch{Notes: &long})), "notes", "max")
	if len(s.Published(t, "sales.item.v1", "sales.item.updated")) != 3 || len(s.Audits(t, "sales.item.update")) != 3 {
		t.Fatal("events or audit")
	}
	h, _ := s.Production.History(ctx, bag.Item)
	if len(h) != 3 || h[0].Action != production.ActStatus || h[0].Detail["status"] != "todo" {
		t.Fatalf("history %+v", h)
	}
}

package production_test

import (
	"errors"
	"testing"

	"github.com/Atelier-Epita/intranet/services/sales/internal/order"
	"github.com/Atelier-Epita/intranet/services/sales/internal/production"
)

func TestReportFailureOpensAReplacement(t *testing.T) {
	s := newShop(t)
	o := s.produced(t, 3, 0)
	hoodies := s.units(t, o)
	victim := hoodies[1]
	embroider := task(t, victim, "Broder")
	s.set(t, embroider, production.TaskInProgress)

	f, err := s.Production.ReportFailure(ctx, s.item(t, victim.ID), production.FailureInput{Reason: " Aiguille cassée ", TaskID: embroider.ID})
	if err != nil {
		t.Fatal(err)
	}
	rep := f.Replacement
	if f.Item.Status != production.ItemFailed || f.Item.FailureReason != "Aiguille cassée" || rep == nil || rep.ReplacesID != victim.ID ||
		rep.LineID != victim.LineID || rep.Index != 2 || rep.Count != 3 || rep.Code == victim.Code || rep.Status != production.ItemTodo ||
		rep.Attributes == nil || f.NeedID != "" || f.NeedFailed {
		t.Fatalf("failure %+v %+v", f.Item, rep)
	}
	if got := s.taskOf(t, s.item(t, victim.ID), "Broder"); got.Status != production.TaskFailed {
		t.Fatalf("failed task %+v", got)
	}
	// The replacement has fresh tasks, the failed item keeps its own.
	v, err := s.Production.Detail(ctx, *rep)
	if err != nil || len(v.Tasks) != 2 || task(t, v, "Broder").Status != production.TaskTodo || task(t, v, "Emballer").AssigneeID != "" {
		t.Fatalf("replacement tasks %+v %v", v.Tasks, err)
	}
	if len(s.Published(t, "sales.item.v1", "sales.item.failed")) != 1 || len(s.Audits(t, "sales.item.report_failure")) != 1 {
		t.Fatal("events or audit")
	}
	hist, err := s.Production.History(ctx, s.item(t, victim.ID))
	if err != nil {
		t.Fatal(err)
	}
	var seen bool
	for _, e := range hist {
		seen = seen || (e.Action == production.ActFailed && e.Detail["reason"] == "Aiguille cassée")
	}
	if !seen {
		t.Fatalf("history %+v", hist)
	}

	// Progress ignores the failed unit and counts the replacement; a sync adds nothing.
	p, err := s.Production.Progress(ctx, production.ItemFilter{Scope: everything, OrderID: o.ID})
	if err != nil || p.Items != 3 {
		t.Fatalf("progress %+v %v", p, err)
	}
	res, err := s.Production.Sync(ctx, o)
	if err != nil || res.Created != 0 || res.Cancelled != 0 {
		t.Fatalf("sync %+v %v", res, err)
	}
	// A failed item accepts no more work or failure.
	_, err = s.Production.SetStatus(ctx, embroider, production.TaskDone, false)
	code(t, err, "item_inactive")
	_, err = s.Production.ReportFailure(ctx, s.item(t, victim.ID), production.FailureInput{Reason: "x"})
	code(t, err, "item_inactive")
}

func TestReportFailureInAGroupKeepsTheBatch(t *testing.T) {
	s := newShop(t)
	o := s.produced(t, 2, 0)
	hoodies := s.units(t, o)
	g := groupOf(t, s, "Carton", hoodies...)
	no := false

	f, err := s.Production.ReportFailure(ctx, s.item(t, hoodies[0].ID), production.FailureInput{Reason: "Tache", Replace: &no})
	if err != nil || f.Replacement != nil {
		t.Fatalf("failure %+v %v", f, err)
	}
	// Without replacement the batch is made of the remaining unit; with one it welcomes the replacement.
	f, err = s.Production.ReportFailure(ctx, s.item(t, hoodies[1].ID), production.FailureInput{Reason: "Trou"})
	if err != nil || f.Replacement == nil || f.Replacement.ParentID != g.ID {
		t.Fatalf("replacement %+v %v", f.Replacement, err)
	}
	live := 0
	for _, k := range s.children(t, g) {
		if k.Live() {
			live++
		}
	}
	if live != 1 {
		t.Fatalf("%d live children", live)
	}
}

func TestReportFailureErrors(t *testing.T) {
	s := newShop(t)
	o := s.produced(t, 2, 0)
	hoodies := s.units(t, o)
	it := s.item(t, hoodies[0].ID)
	_, err := s.Production.ReportFailure(ctx, it, production.FailureInput{Reason: "  "})
	field(t, err, "reason", "required")
	_, err = s.Production.ReportFailure(ctx, it, production.FailureInput{Reason: "x", TaskID: "bad"})
	field(t, err, "task_id", "invalid")
	other := task(t, hoodies[1], "Broder")
	_, err = s.Production.ReportFailure(ctx, it, production.FailureInput{Reason: "x", TaskID: other.ID})
	field(t, err, "task_id", "invalid")
	g := groupOf(t, s, "Carton", hoodies[0])
	_, err = s.Production.ReportFailure(ctx, g, production.FailureInput{Reason: "x"})
	field(t, err, "item_id", "unit_required")

	if _, err := s.Orders.ChangeStatus(ctx, o, order.StatusCancelled); err != nil {
		t.Fatal(err)
	}
	_, err = s.Production.ReportFailure(ctx, s.item(t, hoodies[1].ID), production.FailureInput{Reason: "x"})
	code(t, err, "order_locked")
}

func TestReportFailureRebuyCreatesANeed(t *testing.T) {
	s := newShop(t)
	o := s.produced(t, 2, 0)
	hoodie := s.units(t, o)[1]

	f, err := s.Production.ReportFailure(ctx, s.item(t, hoodie.ID), production.FailureInput{Reason: "Brûlé", Rebuy: true})
	if err != nil || f.NeedID == "" || f.NeedFailed || len(s.Projects.Needs) != 1 {
		t.Fatalf("rebuy %+v %v", f, err)
	}
	n := s.Projects.Needs[0]
	if n.ProjectID != o.ProjectID || n.Kind != "product" || n.Quantity != 1 || n.Description != "Pièce de remplacement : Hoodie 2/2" {
		t.Fatalf("need %+v", n)
	}

	// A failing projects service does not undo the failure.
	s.Projects.FailNeed = errors.New("down")
	f, err = s.Production.ReportFailure(ctx, s.item(t, s.units(t, o)[0].ID), production.FailureInput{Reason: "Trou", Rebuy: true})
	if err != nil || !f.NeedFailed || f.NeedID != "" || f.Item.Status != production.ItemFailed || f.Replacement == nil {
		t.Fatalf("failing rebuy %+v %v", f, err)
	}
}

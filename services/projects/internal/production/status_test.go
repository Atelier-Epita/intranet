package production_test

import (
	"strings"
	"testing"

	"github.com/Atelier-Epita/intranet/pkg/ids"
	"github.com/Atelier-Epita/intranet/services/projects/internal/production"
	"github.com/Atelier-Epita/intranet/services/projects/internal/testenv"
)

func (s *sale) expect(id, own, overall string) {
	s.Helper()
	if v := s.view(id); v.Status != own || v.Overall != overall {
		s.Fatalf("status %s/%s, want %s/%s", v.Status, v.Overall, own, overall)
	}
}

func TestStatusFollowsTasksAndOptions(t *testing.T) {
	s := newSale(t, 1)
	s.sync()
	u := s.units()[0]
	set := func(task int, status string) {
		t.Helper()
		_, err := s.Production.SetStatus(s.ctx, u.Tasks[task], status, false)
		s.must(err)
	}
	// Waiting for the delivery, until work starts.
	s.status(production.StatusChange{Status: "waiting", WaitingReason: "delivery", WaitingNote: " Jeudi "}, u.ID)
	if v := s.view(u.ID); v.Status != "waiting" || v.WaitingReason != "delivery" || v.WaitingNote != "Jeudi" || s.summary().Waiting != 1 {
		t.Fatalf("waiting %+v", v.Item)
	}
	set(0, "in_progress")
	if v := s.view(u.ID); v.Status != "in_progress" || v.WaitingReason != "" || v.WaitingNote != "" {
		t.Fatalf("started %+v", v.Item)
	}
	set(0, "done")
	set(1, "skipped")
	s.expect(u.ID, "done", "in_progress")
	if o := s.overview(); o.Progress.Units != 1 || o.Progress.UnitsDone != 0 || o.Progress.Done != 1 || o.Progress.Percent != 25 || !o.Late {
		t.Fatalf("overview %+v", o)
	}
	if n := s.status(production.StatusChange{Status: "done", IncludeOptions: true}, u.ID); n != 3 {
		t.Fatalf("%d changed", n)
	}
	s.expect(u.ID, "done", "done")
	if sum := s.summary(); sum.Percent != 100 || sum.Lines[s.quote].Done != 2 {
		t.Fatalf("summary %+v", sum)
	}
	ts, err := s.Production.Tasks(s.ctx, production.TaskFilter{ProjectID: s.p.ID, OrderLevel: true}, "", 10)
	s.must(err)
	if !s.overview().Late {
		t.Fatal("not late with a task of the order left")
	}
	_, err = s.Production.SetStatus(s.ctx, ts[0], "done", false)
	s.must(err)
	if o := s.overview(); o.Late || o.Progress.UnitsDone != 1 {
		t.Fatalf("overview %+v", o)
	}
	s.status(production.StatusChange{Status: "todo"}, u.ID)
	s.expect(u.ID, "todo", "in_progress")
	s.status(production.StatusChange{Status: "in_progress"}, u.ID)
	v := s.view(u.ID)
	if v.Tasks[0].Status != "in_progress" || v.Tasks[1].Status != "todo" || v.Tasks[0].DoneAt != nil {
		t.Fatalf("tasks %+v", v.Tasks)
	}
	if n := s.status(production.StatusChange{Status: "in_progress"}, u.ID); n != 0 {
		t.Fatalf("%d changed again", n)
	}
	if evs, err := s.Production.History(s.ctx, u.Item); err != nil || len(evs) < 8 || evs[0].Actor != worker {
		t.Fatalf("history %+v %v", evs, err)
	}
}

func TestStatusOfLine(t *testing.T) {
	s := newSale(t, 3)
	s.sync()
	us := s.units()
	s.status(production.StatusChange{Status: "done"}, us[0].Options[0].ID)
	line := func(status string) int {
		t.Helper()
		n, err := s.Production.SetItemStatus(s.ctx, s.p, production.StatusInput{LineID: s.back, StatusChange: production.StatusChange{Status: status}})
		s.must(err)
		return n
	}
	if n := line("waiting"); n != 2 { // done items do not wait again
		t.Fatalf("%d waiting", n)
	}
	if v := s.view(us[1].Options[0].ID); v.WaitingReason != "other" {
		t.Fatalf("reason %q", v.WaitingReason)
	}
	if n := line("done"); n != 2 {
		t.Fatalf("%d done", n)
	}
	if o := s.overview(); o.Lines[1].Counts.Done != 3 || o.Lines[0].Counts.Todo != 3 || o.Lines[2].Counts.Total != 6 {
		t.Fatalf("lines %+v", o.Lines)
	}
}

func TestStatusRefusals(t *testing.T) {
	s := newSale(t, 1)
	u0 := ids.New()
	try := func(in production.StatusInput) error {
		_, err := s.Production.SetItemStatus(s.ctx, s.p, in)
		return err
	}
	s.refused(try(production.StatusInput{ItemIDs: []string{u0}, StatusChange: production.StatusChange{Status: "done"}}), "no_production")
	s.sync()
	u := s.units()[0]
	for _, c := range []struct {
		in   production.StatusInput
		code string
	}{
		{production.StatusInput{ItemIDs: []string{u0}, StatusChange: production.StatusChange{Status: "done"}}, "validation_failed"},
		{production.StatusInput{ItemIDs: []string{"x"}, StatusChange: production.StatusChange{Status: "done"}}, "validation_failed"},
		{production.StatusInput{StatusChange: production.StatusChange{Status: "done"}}, "validation_failed"},
		{production.StatusInput{ItemIDs: []string{u.ID}, StatusChange: production.StatusChange{Status: "failed"}}, "use_failure_report"},
		{production.StatusInput{ItemIDs: []string{u.ID}, StatusChange: production.StatusChange{Status: "cancelled"}}, "validation_failed"},
		{production.StatusInput{ItemIDs: []string{u.ID}, StatusChange: production.StatusChange{Status: "waiting", WaitingReason: "rain",
			WaitingNote: strings.Repeat("x", 501)}}, "validation_failed"},
	} {
		s.refused(try(c.in), c.code)
	}
	s.expect(u.ID, "todo", "todo")
}

func TestUpdateItem(t *testing.T) {
	s := newSale(t, 1)
	s.sync()
	o := s.units()[0].Options[0]
	notes, done, bad := " fil doré ", "done", "nope"
	it, err := s.Production.UpdateItem(s.ctx, o.Item, production.ItemPatch{Notes: &notes, Status: &done})
	if err != nil || it.Notes != "fil doré" || it.Status != "done" || it.Version != 2 {
		t.Fatalf("%+v %v", it, err)
	}
	if len(s.items(production.ItemFilter{Query: "doré"})) != 1 {
		t.Fatal("notes not searched")
	}
	_, err = s.Production.UpdateItem(s.ctx, o.Item, production.ItemPatch{Status: &bad})
	s.refused(err, "validation_failed")
	_, err = s.Production.ReportFailure(s.ctx, s.p, it, production.FailureInput{Reason: "Tache"})
	s.must(err)
	_, err = s.Production.UpdateItem(s.ctx, o.Item, production.ItemPatch{Notes: &notes})
	s.refused(err, "item_inactive")
}

func TestTasks(t *testing.T) {
	s := newSale(t, 2)
	s.sync()
	us := s.units()
	task := us[0].Tasks[0]
	who, text, assets := testenv.Member, " doucement ", []string{ids.New()}
	got, err := s.Production.Update(s.ctx, task, production.TaskPatch{AssigneeID: &who, Text: &text, AssetIDs: &assets})
	if err != nil || got.AssigneeID != who || got.Text != "doucement" || len(got.AssetIDs) != 1 {
		t.Fatalf("%+v %v", got, err)
	}
	if o := s.overview(); len(o.Workload) != 2 || o.Workload[1] != (production.Load{Assignee: who, Todo: 1}) || o.Progress.TasksTotal != 5 {
		t.Fatalf("workload %+v", o.Workload)
	}
	badUser, badAssets := "x", []string{"x"}
	_, err = s.Production.Update(s.ctx, task, production.TaskPatch{AssigneeID: &badUser, AssetIDs: &badAssets})
	s.refused(err, "validation_failed")
	for status, code := range map[string]string{"failed": "use_failure_report", "x": "validation_failed"} {
		_, err = s.Production.SetStatus(s.ctx, task, status, false)
		s.refused(err, code)
	}
	added, err := s.Production.AddTask(s.ctx, us[0].Item, production.TaskInput{Name: " Repasser "})
	if err != nil || added.Name != "Repasser" || added.Position != 2 {
		t.Fatalf("%+v %v", added, err)
	}
	for _, in := range []production.TaskInput{{Name: " "}, {Name: "x", AssigneeID: "x"}} {
		_, err = s.Production.AddTask(s.ctx, us[0].Item, in)
		s.refused(err, "validation_failed")
	}
	// Tasks of the whole order.
	ts, err := s.Production.Tasks(s.ctx, production.TaskFilter{ProjectID: s.p.ID, OrderLevel: true}, "", 10)
	s.must(err)
	changed, err := s.Production.SetStatus(s.ctx, ts[0], "done", false)
	if err != nil || len(changed) != 1 {
		t.Fatalf("%+v %v", changed, err)
	}
	if changed, err = s.Production.SetStatus(s.ctx, ts[0], "done", false); err != nil || len(changed) != 0 {
		t.Fatalf("again %+v %v", changed, err)
	}
}

func TestGroups(t *testing.T) {
	s := newSale(t, 3)
	s.sync()
	us := s.units()
	g, err := s.Production.Group(s.ctx, s.p, production.GroupInput{Name: "Carton", ItemIDs: []string{us[0].ID, us[1].ID}})
	s.must(err)
	if g.Kind != "group" || g.LineID != s.shirt || s.view(us[0].ID).ParentID != g.ID {
		t.Fatalf("group %+v", g)
	}
	for _, in := range []production.GroupInput{
		{Name: "x", ItemIDs: []string{us[0].ID}}, {Name: "x", ItemIDs: []string{us[2].Options[0].ID}}, {Name: " ", ItemIDs: []string{"x"}},
		{Name: "x", ItemIDs: []string{us[2].ID, us[2].ID}},
	} {
		_, err := s.Production.Group(s.ctx, s.p, in)
		s.refused(err, "validation_failed")
	}
	// A task of the group with the name of the ones of its units.
	press, err := s.Production.AddTask(s.ctx, g, production.TaskInput{Name: "presser"})
	s.must(err)
	changed, err := s.Production.SetStatus(s.ctx, press, "done", true)
	if err != nil || len(changed) != 3 {
		t.Fatalf("cascade %+v %v", changed, err)
	}
	s.expect(g.ID, "in_progress", "in_progress")
	s.expect(us[0].ID, "in_progress", "in_progress")
	s.status(production.StatusChange{Status: "done"}, g.ID)
	s.expect(g.ID, "done", "in_progress")
	s.status(production.StatusChange{Status: "done", IncludeOptions: true}, g.ID)
	s.expect(g.ID, "done", "done")
	s.status(production.StatusChange{Status: "waiting"}, us[2].ID)
	s.refused(s.Production.Ungroup(s.ctx, us[2].Item), "not_grouped")
	s.must(s.Production.Ungroup(s.ctx, us[0].Item))
	if v := s.view(g.ID); len(v.Children) != 1 {
		t.Fatalf("children %+v", v.Children)
	}
	s.must(s.Production.Ungroup(s.ctx, g))
	_, err = s.Production.Item(s.ctx, g.ID)
	s.refused(err, "item_not_found")
	_, err = s.Production.Task(s.ctx, press.ID)
	s.refused(err, "task_not_found")
	if s.view(us[1].ID).ParentID != "" {
		t.Fatal("still grouped")
	}
}

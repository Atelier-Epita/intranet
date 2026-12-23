package production_test

import (
	"slices"
	"strings"
	"testing"

	"github.com/Atelier-Epita/intranet/pkg/ids"
	"github.com/Atelier-Epita/intranet/services/projects/internal/production"
	"github.com/Atelier-Epita/intranet/services/projects/internal/work"
)

func (s *sale) fail(it production.Item, in production.FailureInput) production.Failure {
	s.Helper()
	in.Reason = "Tache d'huile"
	f, err := s.Production.ReportFailure(s.ctx, s.p, it, in)
	s.must(err)
	return f
}

func TestFailedUnitIsReplacedWithItsOptions(t *testing.T) {
	s := newSale(t, 2)
	s.sync()
	us := s.units()
	g, err := s.Production.Group(s.ctx, s.p, production.GroupInput{Name: "Carton", ItemIDs: []string{us[0].ID}})
	s.must(err)
	asset := ids.New()
	_, err = s.Production.Attach(s.ctx, s.p, production.DesignInput{AssetID: asset, Scope: "items", ItemIDs: []string{us[0].ID, us[0].Options[0].ID}})
	s.must(err)
	s.status(production.StatusChange{Status: "done", IncludeOptions: true}, us[0].ID)
	f := s.fail(us[0].Item, production.FailureInput{TaskID: us[0].Tasks[0].ID, Rebuy: true, CanBuy: true})
	if f.Item.Status != "failed" || f.Item.FailureReason == "" || f.NeedID == "" || f.NeedFailed {
		t.Fatalf("failure %+v", f)
	}
	rep := s.view(f.Replacement.ID)
	if rep.ReplacesID != us[0].ID || rep.Status != "todo" || rep.Index != 1 || rep.ParentID != g.ID || len(rep.Tasks) != 2 || rep.Tasks[0].Status != "todo" ||
		len(rep.Options) != 3 || rep.Options[0].Status != "todo" || !slices.Contains(rep.AssetIDs, asset) {
		t.Fatalf("replacement %+v", rep)
	}
	old := s.view(us[0].ID)
	if old.Tasks[0].Status != "failed" || old.Options[0].Status != "cancelled" {
		t.Fatalf("old %+v", old)
	}
	ds, err := s.Production.Designs(s.ctx, s.p.ID)
	if err != nil || len(ds[0].ItemIDs) != 4 {
		t.Fatalf("designs %+v %v", ds, err)
	}
	needs, err := s.Work.ListNeeds(s.ctx, s.p, work.NeedFilter{}, "", 10)
	if err != nil || len(needs) != 1 || !strings.Contains(needs[0].Description, "T-shirt 1/2 (M)") {
		t.Fatalf("needs %+v %v", needs, err)
	}
	if sum := s.summary(); sum.Failed != 1 || sum.Items != 8 {
		t.Fatalf("summary %+v", sum)
	}
	if o := s.overview(); o.Blocked != 0 || o.Progress.TasksTotal != 5 {
		t.Fatalf("overview %+v", o)
	}
	s.syncs(production.Synced{})
}

func TestFailedOption(t *testing.T) {
	s := newSale(t, 1)
	s.sync()
	u := s.units()[0]
	f := s.fail(u.Options[1].Item, production.FailureInput{Rebuy: true})
	if f.Replacement == nil || f.Replacement.HostID != u.ID || f.Replacement.Personalization[0].Text != "Carpe diem" || !f.NeedFailed {
		t.Fatalf("failure %+v", f)
	}
	s.expect(u.ID, "todo", "todo")
	no := false
	if f = s.fail(u.Options[0].Item, production.FailureInput{Replace: &no}); f.Replacement != nil {
		t.Fatalf("replaced %+v", f)
	}
	if o := s.overview(); o.Blocked != 1 || o.Progress.Items != 3 {
		t.Fatalf("overview %+v", o)
	}
	s.syncs(production.Synced{}) // the failed option is not made again
	// Its host fails: the new one has every option again but the one given up is copied too.
	f = s.fail(u.Item, production.FailureInput{})
	if v := s.view(f.Replacement.ID); len(v.Options) != 3 {
		t.Fatalf("options %+v", v.Options)
	}
	if o := s.overview(); o.Blocked != 0 {
		t.Fatalf("blocked %d", o.Blocked)
	}
	s.syncs(production.Synced{})
}

func TestFailureRefusals(t *testing.T) {
	s := newSale(t, 1)
	s.sync()
	u := s.units()[0]
	g, err := s.Production.Group(s.ctx, s.p, production.GroupInput{Name: "Carton", ItemIDs: []string{u.ID}})
	s.must(err)
	try := func(it production.Item, reason, task string) error {
		_, err := s.Production.ReportFailure(s.ctx, s.p, it, production.FailureInput{Reason: reason, TaskID: task})
		return err
	}
	s.refused(try(u.Item, " ", ""), "validation_failed")
	s.refused(try(u.Item, "x", "x"), "validation_failed")
	s.refused(try(u.Item, "x", ids.New()), "validation_failed")
	s.refused(try(g, "x", ""), "validation_failed")
	s.must(try(u.Item, "x", ""))
	s.refused(try(u.Item, "x", ""), "item_inactive")
	_, err = s.Production.SetStatus(s.ctx, u.Tasks[0], "done", false)
	s.refused(err, "item_inactive")
	_, err = s.Production.AddTask(s.ctx, u.Item, production.TaskInput{Name: "x"})
	s.refused(err, "item_inactive")
}

func TestDesigns(t *testing.T) {
	s := newSale(t, 2)
	s.sync()
	us := s.units()
	asset, other := ids.New(), ids.New()
	has := func(id, asset string) bool { return slices.Contains(s.view(id).AssetIDs, asset) }
	ds, err := s.Production.Attach(s.ctx, s.p, production.DesignInput{AssetID: asset, Scope: "line", LineID: s.back})
	if err != nil || len(ds) != 1 || !has(us[0].Options[0].ID, asset) || has(us[0].ID, asset) {
		t.Fatalf("line design %+v %v", ds, err)
	}
	d, err := s.Production.Design(s.ctx, s.p, ds[0].ID)
	s.must(err)
	d, err = s.Production.Rescope(s.ctx, d, production.DesignPatch{Scope: "order"})
	if err != nil || has(us[0].Options[0].ID, asset) || !has(us[1].ID, asset) {
		t.Fatalf("rescoped %+v %v", d, err)
	}
	// New units get the designs of the whole order.
	s.plan(2, 3)
	s.sync()
	if u := s.units()[2]; !slices.Contains(u.AssetIDs, asset) {
		t.Fatalf("new unit %+v", u.Item)
	}
	_, err = s.Production.Attach(s.ctx, s.p, production.DesignInput{Mapping: []production.MapEntry{{Code: us[0].Code, AssetID: other}}})
	if err != nil || !has(us[0].ID, other) || has(us[1].ID, other) {
		t.Fatalf("mapping %v", err)
	}
	s.must(s.Production.RemoveDesign(s.ctx, d))
	if has(us[1].ID, asset) || !has(us[0].ID, other) {
		t.Fatal("design left")
	}
	_, err = s.Production.Design(s.ctx, s.p, d.ID)
	s.refused(err, "design_not_found")
	_, err = s.Production.Design(s.ctx, s.p, "x")
	s.refused(err, "design_not_found")
	_, err = s.Production.Rescope(s.ctx, d, production.DesignPatch{Scope: "line"})
	s.refused(err, "validation_failed")
	for _, in := range []production.DesignInput{
		{}, {AssetID: asset, Scope: "line"}, {AssetID: asset, Scope: "items"}, {AssetID: asset, Scope: "line", LineID: ids.New()},
		{Mapping: []production.MapEntry{{Code: "nope", AssetID: asset}}},
	} {
		_, err := s.Production.Attach(s.ctx, s.p, in)
		s.refused(err, "validation_failed")
	}
}

func TestLabels(t *testing.T) {
	s := newSale(t, 2)
	s.sync()
	us := s.units()
	render := func(it production.Item, template string) string {
		t.Helper()
		svg, err := s.Production.Label(s.ctx, s.p, it, template)
		s.must(err)
		return string(svg)
	}
	svg := render(us[0].Item, "")
	for _, want := range []string{"T-shirt 1/2", "Grand dos", "Carpe diem", "C-1"} {
		if !strings.Contains(svg, want) {
			t.Errorf("label without %q", want)
		}
	}
	before := svg
	s.status(production.StatusChange{Status: "done"}, us[0].Options[0].ID)
	s.status(production.StatusChange{Status: "waiting"}, us[0].Options[1].ID)
	s.fail(us[0].Options[2].Item, production.FailureInput{Replace: new(bool)})
	if svg = render(us[0].Item, ""); svg == before {
		t.Error("the label does not show the states")
	}
	if svg = render(us[0].Options[0].Item, ""); strings.Contains(svg, "Carpe diem") {
		t.Error("option label shows the other options")
	}
	g, err := s.Production.Group(s.ctx, s.p, production.GroupInput{Name: "Carton", ItemIDs: []string{us[0].ID}})
	s.must(err)
	if svg = render(g, "checklist"); !strings.Contains(svg, "Carton") || !strings.Contains(svg, "T-shirt 1/2") {
		t.Error("group checklist without its units")
	}
	_, err = s.Production.Label(s.ctx, s.p, g, "nope")
	s.refused(err, "validation_failed")

	n, err := s.Production.Print(s.ctx, s.p, production.PrintInput{Copies: 2})
	if err != nil || n != 2 {
		t.Fatalf("printed %d %v", n, err)
	}
	evs := s.Published(t, "projects.label.v1", production.EventPrint)
	formats := map[string]string{}
	for _, ev := range evs {
		var d production.PrintData
		s.must(ev.Decode(&d))
		formats[d.ItemID] = d.Template
		if d.Copies != 2 || d.QRURL != "https://atelier.test/q/"+d.ShortCode {
			t.Errorf("print %+v", d)
		}
	}
	if len(evs) != 2 || formats[us[1].ID] != "checklist" || formats[g.ID] == "checklist" {
		t.Fatalf("formats %v", formats)
	}
	if len(s.Audits(t, "projects.item.print_label")) != 2 {
		t.Error("print not audited")
	}
	if n, err = s.Production.Print(s.ctx, s.p, production.PrintInput{ItemIDs: []string{us[0].Options[0].ID}}); err != nil || n != 1 {
		t.Fatalf("option printed %d %v", n, err)
	}
	for _, in := range []production.PrintInput{{Template: "nope"}, {ItemIDs: []string{"x"}, PrinterID: "x"}} {
		_, err = s.Production.Print(s.ctx, s.p, in)
		s.refused(err, "validation_failed")
	}
	_, err = s.Production.Print(s.ctx, s.p, production.PrintInput{ItemIDs: []string{ids.New()}})
	s.refused(err, "item_not_found")
}

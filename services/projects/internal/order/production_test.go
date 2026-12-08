package order_test

import (
	"net/http"
	"testing"
	"time"

	"github.com/Atelier-Epita/intranet/services/projects/internal/order"
	"github.com/Atelier-Epita/intranet/services/projects/internal/project"
	"github.com/Atelier-Epita/intranet/services/projects/internal/testenv"
)

func (f *fixture) garment(t *testing.T, id string) order.Garment {
	t.Helper()
	g, err := f.s.Garment(f.ctx, f.p, id)
	if err != nil {
		t.Fatal(err)
	}
	return g
}

func TestReservation(t *testing.T) {
	f := setup(t)
	items := f.add(t, f.input("Ada", "Hello"), f.input("Linus", ""))
	first, second := items[0].ID, items[1].ID
	me := order.Actor{UserID: testenv.Member}
	other := order.Actor{UserID: testenv.Stranger}

	closed := f.p
	closed.Status = project.StatusDraft
	_, err := f.s.Reserve(f.ctx, closed, first, me.UserID)
	wantStatus(t, err, http.StatusConflict)
	if _, err := f.s.Reserve(f.ctx, f.p, first, me.UserID); err != nil {
		t.Fatal(err)
	}
	// One garment per member, one member per garment.
	for _, c := range []struct{ item, user string }{{second, me.UserID}, {first, me.UserID}, {first, other.UserID}} {
		_, err := f.s.Reserve(f.ctx, f.p, c.item, c.user)
		wantStatus(t, err, http.StatusConflict)
	}
	g := f.garment(t, first)
	if g.ReservedBy != me.UserID || g.Status != order.ItemStarted || len(g.Markings) != 2 ||
		g.Markings[0].Operation.Label != "Logo" || g.Markings[1].Text != "Hello" || len(g.History) != 1 {
		t.Fatalf("reserved: %+v", g)
	}
	held, found, err := f.s.Reserved(f.ctx, me.UserID)
	if err != nil || !found || held.ID != first {
		t.Fatalf("held: %v %v %v", held.ID, found, err)
	}
	wantStatus(t, f.s.Release(f.ctx, f.p, first, other), http.StatusConflict)
	wantStatus(t, f.s.DeleteItem(f.ctx, f.p, first), http.StatusConflict)
	if err := f.s.Release(f.ctx, f.p, first, order.Actor{UserID: testenv.Owner, Manager: true}); err != nil {
		t.Fatal(err)
	}
	wantStatus(t, f.s.Release(f.ctx, f.p, first, me), http.StatusConflict)
	if g := f.garment(t, first); g.ReservedBy != "" || g.Status != order.ItemNotStarted {
		t.Fatalf("released: %+v", g.Item)
	}
}

func TestProgressLogAndStats(t *testing.T) {
	f := setup(t)
	items := f.add(t, f.input("Ada", "Hello"), f.input("Linus", "Yo"))
	me := order.Actor{UserID: testenv.Member}
	other := order.Actor{UserID: testenv.Stranger}
	act := func(who order.Actor, a order.Action) error {
		_, err := f.s.Act(f.ctx, f.p, a, who)
		return err
	}
	g := f.garment(t, items[0].ID)
	logo, quote := g.Markings[0].ID, g.Markings[1].ID
	done := func(id string) order.Action { return order.Action{Action: order.ActionDone, IDs: []string{id}} }

	wantStatus(t, act(me, order.Action{Action: "claim", IDs: []string{logo}}), http.StatusUnprocessableEntity)
	wantStatus(t, act(me, order.Action{Action: order.ActionFail, IDs: []string{logo}}), http.StatusUnprocessableEntity)
	wantStatus(t, act(me, order.Action{Action: order.ActionDone, IDs: []string{logo, quote}, Minutes: 5}), http.StatusUnprocessableEntity)
	wantStatus(t, act(me, done(logo)), http.StatusConflict) // not reserved
	if _, err := f.s.Reserve(f.ctx, f.p, items[0].ID, me.UserID); err != nil {
		t.Fatal(err)
	}
	wantStatus(t, act(other, done(logo)), http.StatusConflict)

	// Measured from the reservation, then from the previous step.
	f.env.Clock.Advance(26 * time.Minute)
	if err := act(me, done(logo)); err != nil {
		t.Fatal(err)
	}
	wantStatus(t, act(me, done(logo)), http.StatusConflict)
	wantStatus(t, act(other, order.Action{Action: order.ActionReopen, IDs: []string{logo}}), http.StatusConflict)
	f.env.Clock.Advance(4 * time.Minute)
	if err := act(me, order.Action{Action: order.ActionFail, IDs: []string{quote}, Reason: "Fil cassé"}); err != nil {
		t.Fatal(err)
	}
	// Nothing pending any more: the reservation ends.
	if g := f.garment(t, items[0].ID); g.ReservedBy != "" || g.Status != order.ItemFailed {
		t.Fatalf("after failure: %+v", g.Item)
	}
	if _, err := f.s.Reserve(f.ctx, f.p, items[0].ID, me.UserID); err != nil {
		t.Fatal(err)
	}
	// A declared time wins over the measured one.
	if err := act(me, order.Action{Action: order.ActionDone, IDs: []string{quote}, Minutes: 12, Comment: "Fil blanc"}); err != nil {
		t.Fatal(err)
	}

	stats, err := f.s.Stats(f.ctx, f.p)
	if err != nil {
		t.Fatal(err)
	}
	if stats.Done != 2 || stats.Remaining != 2 || stats.Failures != 1 || stats.SpentMinutes != 42 ||
		stats.PlannedMinutes != 30 || stats.ForecastMinutes != 38 || len(stats.Days) != 1 || stats.Days[0].Done != 2 {
		t.Fatalf("stats: %+v", stats)
	}
	if o := stats.Operations[0]; o.Average != 26 || o.Samples != 1 || o.Planned != 20 {
		t.Fatalf("logo: %+v", o)
	}
	techniques, err := f.s.Techniques(f.ctx, []string{f.p.ID})
	if err != nil || len(techniques) != 2 || techniques[0].Technique != "flex" || techniques[0].Average != 12 ||
		techniques[0].Planned != 10 || techniques[0].Failures != 1 {
		t.Fatalf("techniques: %+v %v", techniques, err)
	}

	// Reopening cancels the done entry.
	if err := act(me, order.Action{Action: order.ActionReopen, IDs: []string{logo}}); err != nil {
		t.Fatal(err)
	}
	if stats, err = f.s.Stats(f.ctx, f.p); err != nil || stats.Done != 1 || stats.Operations[0].Samples != 0 {
		t.Fatalf("after reopen: %+v %v", stats, err)
	}
	log, err := f.s.Log(f.ctx, f.p, "", 3)
	if err != nil || len(log) != 3 || log[0].Type != order.ActionReopen || log[1].Comment != "Fil blanc" {
		t.Fatalf("log: %+v %v", log, err)
	}
	rest, err := f.s.Log(f.ctx, f.p, log[2].ID, 50)
	if err != nil || len(rest) != 3 {
		t.Fatalf("log page: %d %v", len(rest), err)
	}
}

func TestAvailableGarments(t *testing.T) {
	f := setup(t)
	items := f.add(t, f.input("Ada", "Hello"), f.input("Linus", ""), f.input("Grace", ""))
	projects := map[string]project.Project{f.p.ID: f.p}
	list := func(filter order.GarmentFilter, after string) []order.Garment {
		t.Helper()
		out, err := f.s.Available(f.ctx, projects, filter, after, 10)
		if err != nil {
			t.Fatal(err)
		}
		return out
	}
	if got := list(order.GarmentFilter{}, ""); len(got) != 3 || got[0].ProjectName != "Sweats" || got[0].Article != "Pull" {
		t.Fatalf("all: %+v", got)
	}
	if got := list(order.GarmentFilter{Technique: "flex"}, ""); len(got) != 1 || got[0].Recipient != "Ada" {
		t.Fatalf("flex: %+v", got)
	}
	if got := list(order.GarmentFilter{Query: "lin"}, ""); len(got) != 1 {
		t.Fatalf("search: %+v", got)
	}
	if got := list(order.GarmentFilter{}, items[0].ID); len(got) != 2 {
		t.Fatalf("page: %d", len(got))
	}
	if _, err := f.s.Reserve(f.ctx, f.p, items[0].ID, testenv.Member); err != nil {
		t.Fatal(err)
	}
	if got := list(order.GarmentFilter{}, ""); len(got) != 2 {
		t.Fatalf("reserved garments stay listed: %d", len(got))
	}
	rows, err := f.s.Overview(f.ctx, []project.Project{f.p}, testenv.Member)
	if err != nil || len(rows) != 1 || rows[0].Claimed != 2 || rows[0].Mine != 2 {
		t.Fatalf("overview: %+v %v", rows, err)
	}
	sum, err := f.s.Summary(f.ctx, f.p, testenv.Member)
	if err != nil || sum.Total.Claimed != 2 || sum.Items[order.ItemStarted] != 1 {
		t.Fatalf("summary: %+v %v", sum, err)
	}
	if ids, err := f.s.OrderIDs(f.ctx); err != nil || len(ids) != 1 {
		t.Fatalf("order ids: %v %v", ids, err)
	}
	if tasks := f.tasks(t, order.TaskFilter{AssigneeID: testenv.Member, Status: order.TaskClaimed, Open: true}); len(tasks) != 2 {
		t.Fatalf("mine: %+v", tasks)
	}
}

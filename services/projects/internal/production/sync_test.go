package production_test

import (
	"errors"
	"slices"
	"sync"
	"testing"
	"time"

	"go.mongodb.org/mongo-driver/v2/bson"

	"github.com/Atelier-Epita/intranet/pkg/ids"
	"github.com/Atelier-Epita/intranet/pkg/problem"
	"github.com/Atelier-Epita/intranet/services/projects/internal/production"
	"github.com/Atelier-Epita/intranet/services/projects/internal/testenv"
)

func TestSyncIsIdempotent(t *testing.T) {
	s := newSale(t, 2)
	s.syncs(production.Synced{Created: 8, Tasks: 5})
	s.syncs(production.Synced{})
	us := s.units()
	if len(us) != 2 || us[0].Index != 1 || us[1].Index != 2 || us[0].Count != 2 || len(us[0].Tasks) != 2 || len(us[0].Options) != 3 {
		t.Fatalf("units %+v", us)
	}
	if q := us[0].Options[2]; q.Kind != production.KindOption || q.HostID != us[0].ID || q.OptionName != "Citation" || q.Index != 2 ||
		q.Personalization[0].Text != "Carpe diem" || q.Status != production.ItemTodo {
		t.Fatalf("option %+v", q)
	}
	sum := s.summary()
	if sum.Items != 8 || sum.Done != 0 || sum.Sequence != 2 || sum.Lines[s.quote].Items != 4 || sum.OrderID != s.order {
		t.Fatalf("summary %+v", sum)
	}
	if ts, err := s.Production.Tasks(s.ctx, production.TaskFilter{ProjectID: s.p.ID, OrderLevel: true}, "", 10); err != nil || len(ts) != 1 || ts[0].Name != "Livrer" {
		t.Fatalf("order tasks %+v %v", ts, err)
	}
}

func TestConcurrentSyncs(t *testing.T) {
	s := newSale(t, 5)
	var wg sync.WaitGroup
	errs := make([]error, 6)
	for i := range errs {
		wg.Go(func() { _, errs[i] = s.Production.Sync(s.ctx, s.p) })
	}
	wg.Wait()
	if err := errors.Join(errs...); err != nil {
		t.Fatal(err)
	}
	if n, err := s.Store.Items.CountDocuments(s.ctx, bson.D{}); err != nil || n != 20 {
		t.Fatalf("%d items %v", n, err)
	}
}

func TestSyncAmendedOrder(t *testing.T) {
	s := newSale(t, 2)
	s.sync()
	us := s.units()
	s.status(production.StatusChange{Status: production.ItemDone}, us[1].Options[0].ID)
	// Quantity up.
	s.plan(2, 3)
	s.syncs(production.Synced{Created: 4, Tasks: 2})
	if us = s.units(); us[0].Count != 3 {
		t.Fatalf("count %d", us[0].Count)
	}
	// Quantity down: the second unit was started and takes the only place left.
	s.plan(3, 1)
	s.syncs(production.Synced{Cancelled: 8})
	s.syncs(production.Synced{})
	if us = s.units(); len(us) != 1 || us[0].Index != 1 || us[0].Count != 1 || us[0].Options[0].Status != production.ItemDone {
		t.Fatalf("units %+v", us)
	}
	// One quote less, another text, the back embroidery replaced by a small one; order task gone.
	s.shirtTasks = s.shirtTasks[:2]
	pl := s.plan(4, 2)
	pl.Lines[2].PerParent = 1
	pl.Lines[2].Personalization = []production.Personalization{{Key: "text", Type: "text", Text: "Alea"}}
	small := ids.New()
	pl.Lines[1].LineID, pl.Lines[1].Name = small, "Petit cœur"
	pl.Lines[0].Attributes = map[string]string{"size": "L"}
	s.set(pl)
	// The done back embroidery of the shirt stays; the second shirt is new.
	s.syncs(production.Synced{Created: 4, Tasks: 2, Cancelled: 1, Updated: 2, Kept: 1})
	us = s.units()
	if us[0].Attributes["size"] != "L" || us[0].Options[0].Status != production.ItemDone || !us[0].Options[0].Surplus {
		t.Fatalf("unit %+v", us[0])
	}
	if ts, _ := s.Production.Tasks(s.ctx, production.TaskFilter{ProjectID: s.p.ID, OrderLevel: true}, "", 10); len(ts) != 0 {
		t.Fatalf("order tasks %+v", ts)
	}
	// Done items do not follow the order.
	s.status(production.StatusChange{Status: production.ItemDone}, us[0].Options[len(us[0].Options)-1].ID)
	pl.Revision = 5
	pl.Lines[1].Name = "Petit cœur rouge"
	s.set(pl)
	s.syncs(production.Synced{Updated: 1, Kept: 2})
	// The quote comes back in the freed place.
	pl.Revision, pl.Lines[2].PerParent = 6, 2
	s.set(pl)
	s.syncs(production.Synced{Created: 2, Kept: 2})
}

func TestSyncOptionOfUnproducedLine(t *testing.T) {
	s := newSale(t, 2)
	pl := s.plan(1, 2)
	pl.Lines[0].Producible = false
	s.set(pl)
	s.syncs(production.Synced{Created: 6})
	if vs := s.items(production.ItemFilter{Roots: true, LineID: s.quote}); len(vs) != 4 || vs[0].HostID != "" || vs[3].Index != 4 {
		t.Fatalf("options %+v", vs)
	}
}

func TestSyncRefusals(t *testing.T) {
	s := newSale(t, 1)
	_, err := s.Production.Sync(s.ctx, s.Create(t, testenv.Owner, "Table"))
	s.refused(err, "no_order")
	s.Sales.Err = problem.Unavailable("sales down")
	_, err = s.Production.Sync(s.ctx, s.p)
	s.refused(err, "unavailable")
	s.Sales.Err = nil
	if o := s.overview(); !o.Outdated || o.Progress.Items != 0 || len(o.Activity) != 0 {
		t.Fatalf("half written %+v", o)
	}
	for code, change := range map[string]func(*production.Plan){
		"order_not_confirmed": func(p *production.Plan) { p.Status = "draft" },
		"order_locked":        func(p *production.Plan) { p.Status = "closed" },
		"order_mismatch":      func(p *production.Plan) { p.SiteID = "lyon" },
		"validation_failed":   func(p *production.Plan) { p.Lines[0].Quantity = 1001 },
	} {
		pl := s.plan(1, 1)
		change(pl)
		s.set(pl)
		_, err := s.Production.Sync(s.ctx, s.p)
		s.refused(err, code)
	}
	pl := s.plan(1, 1000)
	pl.Lines[2].PerParent = 20
	s.set(pl)
	_, err = s.Production.Sync(s.ctx, s.p)
	s.refused(err, "validation_failed")
	if n, _ := s.Store.Items.CountDocuments(s.ctx, bson.D{}); n != 0 {
		t.Fatalf("%d items left", n)
	}
	s.plan(3, 1)
	s.sync()
	s.plan(2, 5)
	_, err = s.Production.Sync(s.ctx, s.p)
	s.refused(err, "concurrent_modification")
}

func TestOrderEvents(t *testing.T) {
	s := newSale(t, 1)
	s.sync()
	at := s.Clock.Now()
	event := func(status string, revision int, at time.Time) {
		t.Helper()
		s.must(s.Production.OrderChanged(s.ctx, production.OrderEvent{OrderID: s.order, Number: "C-1", Status: status, Revision: revision, At: at}))
	}
	if o := s.overview(); o.Outdated || o.Locked || o.Order.Number != "C-1" || o.SyncedRevision != 1 {
		t.Fatalf("after sync %+v", o)
	}
	event("confirmed", 2, at)
	if o := s.overview(); !o.Outdated {
		t.Fatal("not outdated")
	}
	event("closed", 2, at.Add(time.Minute))
	event("confirmed", 1, at) // delivered again
	if o := s.overview(); !o.Locked || o.Order.Revision != 2 {
		t.Fatalf("not locked %+v", o)
	}
	u := s.units()[0]
	_, err := s.Production.SetItemStatus(s.ctx, s.p, production.StatusInput{ItemIDs: []string{u.ID}, StatusChange: production.StatusChange{Status: "waiting"}})
	s.refused(err, "order_locked")
	// The order is closed while its plan is read: the event wins.
	event("confirmed", 2, at.Add(2*time.Minute))
	s.plan(2, 1)
	s.Sales.During = func() { event("cancelled", 2, at.Add(3*time.Minute)) }
	s.sync()
	if o := s.overview(); !o.Locked {
		t.Fatal("event lost")
	}
	s.must(s.Production.OrderChanged(s.ctx, production.OrderEvent{}))
}

// TestRefusedSyncStoresNothing: a project naming an order its caller may not read learns nothing of it.
func TestRefusedSyncStoresNothing(t *testing.T) {
	s := newSale(t, 1)
	event := production.OrderEvent{OrderID: s.order, Number: "C-1", Status: "closed", Revision: 3, At: s.Clock.Now()}
	s.Sales.Err = problem.Forbidden("no").WithCode("order_forbidden")
	_, err := s.Production.Sync(s.ctx, s.p)
	s.refused(err, "order_forbidden")
	if n, err := s.Store.Production.CountDocuments(s.ctx, bson.D{}); err != nil || n != 0 {
		t.Fatalf("%d states stored %v", n, err)
	}
	// States stored by older versions keep following the order, without showing it.
	_, err = s.Store.Production.InsertOne(s.ctx, production.State{ID: s.p.ID, SiteID: "paris", OrderID: s.order, Order: production.Order{ID: s.order}, Lines: []production.Line{}})
	s.must(err)
	s.must(s.Production.OrderChanged(s.ctx, event))
	if o := s.overview(); o.Order.Status != "" || o.Order.Number != "" || o.Order.Revision != 0 || o.Locked {
		t.Fatalf("order shown %+v", o.Order)
	}
}

// TestFirstSyncKeepsEvents: an event received while the first plan is read is not lost.
func TestFirstSyncKeepsEvents(t *testing.T) {
	s := newSale(t, 1)
	s.Sales.During = func() {
		s.must(s.Production.OrderChanged(s.ctx, production.OrderEvent{OrderID: s.order, Status: "cancelled", Revision: 1, At: s.Clock.Now()}))
	}
	s.sync()
	if o := s.overview(); !o.Locked {
		t.Fatal("event lost")
	}
}

func TestCodeCollision(t *testing.T) {
	s := newSale(t, 2)
	codes := []string{production.NewCode(), production.NewCode()}
	n := 0
	s.Production.Codes = func() string { // the first codes collide
		n++
		if n < 10 {
			return codes[n%2]
		}
		return production.NewCode()
	}
	s.syncs(production.Synced{Created: 8, Tasks: 5})
	got := map[string]bool{}
	for _, v := range s.items(production.ItemFilter{}) {
		got[v.Code] = true
	}
	if len(got) != 8 {
		t.Fatalf("codes %v", got)
	}
}

func TestQueries(t *testing.T) {
	s := newSale(t, 2)
	s.sync()
	us := s.units()
	g, err := s.Production.Group(s.ctx, s.p, production.GroupInput{Name: "Carton", ItemIDs: []string{us[0].ID}})
	s.must(err)
	count := func(want int, f production.ItemFilter) {
		t.Helper()
		if got := s.items(f); len(got) != want {
			t.Errorf("%+v: %d items, want %d", f, len(got), want)
		}
	}
	count(2, production.ItemFilter{Roots: true})
	count(3, production.ItemFilter{HostID: us[0].ID})
	count(1, production.ItemFilter{ParentID: g.ID})
	count(4, production.ItemFilter{Query: "carpe"})
	count(2, production.ItemFilter{Query: "carpe", Roots: true})
	count(1, production.ItemFilter{Query: us[1].Options[0].Code, Roots: true})
	count(1, production.ItemFilter{Query: us[1].Options[0].Code})
	count(9, production.ItemFilter{Status: production.ItemTodo})
	count(0, production.ItemFilter{Query: "absent", Roots: true})
	page, err := s.Production.Items(s.ctx, production.ItemFilter{ProjectID: s.p.ID, Roots: true}, us[0].ID, 1)
	if err != nil || len(page) != 1 || page[0].ID != us[1].ID {
		t.Fatalf("page %+v %v", page, err)
	}
	roots := s.items(production.ItemFilter{Roots: true})
	i := slices.IndexFunc(roots, func(v production.View) bool { return v.ID == g.ID })
	if i < 0 || len(roots[i].Children) != 1 || len(roots[i].Children[0].Options) != 3 {
		t.Fatalf("group view %+v", roots)
	}
	if _, err := s.Production.ByCode(s.ctx, us[0].Code); err != nil {
		t.Fatal(err)
	}
	for _, bad := range []string{"x", production.NewCode()} {
		_, err := s.Production.ByCode(s.ctx, bad)
		s.refused(err, "item_not_found")
	}
	_, err = s.Production.Item(s.ctx, "x")
	s.refused(err, "item_not_found")
	_, err = s.Production.Task(s.ctx, "x")
	s.refused(err, "task_not_found")
}

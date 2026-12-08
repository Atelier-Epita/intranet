package order_test

import (
	"context"
	"net/http"
	"testing"

	"github.com/Atelier-Epita/intranet/pkg/ids"
	"github.com/Atelier-Epita/intranet/pkg/problem"
	"github.com/Atelier-Epita/intranet/services/projects/internal/order"
	"github.com/Atelier-Epita/intranet/services/projects/internal/project"
	"github.com/Atelier-Epita/intranet/services/projects/internal/testenv"
)

// fixture is an order in production with one hoodie: a logo and a personalised quote.
type fixture struct {
	env         *testenv.Env
	s           *order.Service
	ctx         context.Context
	p           project.Project
	a           order.Article
	logo, quote string
}

func hoodie() order.ArticleInput {
	return order.ArticleInput{Label: " Pull ", Color: "Noir", Sizes: []string{"m", "L", "M", ""},
		Operations: []order.Operation{
			{Label: "Logo", Zone: "back", Technique: "embroidery", Minutes: 20},
			{Label: "Quote", Zone: "heart", Technique: "flex", Minutes: 10, Personalised: true},
		}}
}

func setup(t *testing.T) *fixture {
	t.Helper()
	env := testenv.New(t)
	f := &fixture{env: env, s: &order.Service{Store: env.Store, Now: env.Clock.Now}, ctx: testenv.As(testenv.Owner)}
	f.p = env.Create(t, testenv.Owner, "Sweats")
	f.p.Status = project.StatusOngoing
	a, err := f.s.CreateArticle(f.ctx, f.p, hoodie())
	if err != nil {
		t.Fatal(err)
	}
	f.a, f.logo, f.quote = a, a.Operations[0].ID, a.Operations[1].ID
	return f
}

func (f *fixture) input(recipient, text string) order.ItemInput {
	return order.ItemInput{ArticleID: f.a.ID, Recipient: recipient, Size: "m", Texts: map[string]string{f.quote: text}}
}

func (f *fixture) add(t *testing.T, in ...order.ItemInput) []order.Item {
	t.Helper()
	items, err := f.s.CreateItems(f.ctx, f.p, in)
	if err != nil {
		t.Fatal(err)
	}
	return items
}

func (f *fixture) tasks(t *testing.T, filter order.TaskFilter) []order.Task {
	t.Helper()
	out, err := f.s.Tasks(f.ctx, f.p, filter, "", 100)
	if err != nil {
		t.Fatal(err)
	}
	return out
}

func wantStatus(t *testing.T, err error, status int) {
	t.Helper()
	if err == nil || problem.From(err).Status != status {
		t.Fatalf("error %v, want status %d", err, status)
	}
}

func TestArticles(t *testing.T) {
	f := setup(t)
	if f.a.Label != "Pull" || len(f.a.Sizes) != 2 || f.a.Sizes[0] != "M" {
		t.Fatalf("normalised article: %+v", f.a)
	}
	bad := order.ArticleInput{Operations: []order.Operation{{Zone: "x", Technique: "x", Minutes: -1, FileID: "x"}},
		MockupFileIDs: []string{"x"}, SheetFileID: "x"}
	_, err := f.s.CreateArticle(f.ctx, f.p, bad)
	wantStatus(t, err, http.StatusUnprocessableEntity)
	if n := len(problem.From(err).Fields); n < 8 {
		t.Fatalf("fields: %v", problem.From(err).Fields)
	}

	f.add(t, f.input("Ada", "Hello"))
	wantStatus(t, f.s.DeleteArticle(f.ctx, f.p, f.a.ID), http.StatusConflict)
	wantStatus(t, f.s.DeleteArticle(f.ctx, f.p, ids.New()), http.StatusNotFound)
	wantStatus(t, f.s.DeleteArticle(f.ctx, f.p, "x"), http.StatusNotFound)

	// Removing an untouched operation drops its tasks.
	in := hoodie()
	in.Operations = []order.Operation{f.a.Operations[0]}
	if _, err := f.s.UpdateArticle(f.ctx, f.p, f.a.ID, in); err != nil {
		t.Fatal(err)
	}
	tasks := f.tasks(t, order.TaskFilter{})
	if len(tasks) != 1 || tasks[0].OperationID != f.logo {
		t.Fatalf("tasks: %+v", tasks)
	}
	// Not once somebody works on it.
	claim := order.Action{Action: order.ActionClaim, IDs: []string{tasks[0].ID}}
	if _, err := f.s.Act(f.ctx, f.p, claim, order.Actor{UserID: testenv.Member}); err != nil {
		t.Fatal(err)
	}
	in.Operations = []order.Operation{{Label: "Autre", Zone: "front", Technique: "print"}}
	_, err = f.s.UpdateArticle(f.ctx, f.p, f.a.ID, in)
	wantStatus(t, err, http.StatusConflict)
	in.Operations = []order.Operation{{ID: ids.New(), Label: "Autre", Zone: "front", Technique: "print"}}
	_, err = f.s.UpdateArticle(f.ctx, f.p, f.a.ID, in)
	wantStatus(t, err, http.StatusUnprocessableEntity)

	empty, err := f.s.CreateArticle(f.ctx, f.p, hoodie())
	if err != nil {
		t.Fatal(err)
	}
	if err := f.s.DeleteArticle(f.ctx, f.p, empty.ID); err != nil {
		t.Fatal(err)
	}
	for range order.MaxArticles - 1 {
		if _, err := f.s.CreateArticle(f.ctx, f.p, hoodie()); err != nil {
			t.Fatal(err)
		}
	}
	_, err = f.s.CreateArticle(f.ctx, f.p, hoodie())
	wantStatus(t, err, http.StatusConflict)
}

func TestItems(t *testing.T) {
	f := setup(t)
	for _, in := range [][]order.ItemInput{
		nil,
		{{ArticleID: ids.New()}},
		{{ArticleID: f.a.ID, Quantity: order.MaxQuantity + 1}},
		{{ArticleID: f.a.ID, Size: "XS", Texts: map[string]string{f.logo: "no"}}},
	} {
		_, err := f.s.CreateItems(f.ctx, f.p, in)
		wantStatus(t, err, http.StatusUnprocessableEntity)
	}
	twins := f.input("Ada", "")
	twins.Quantity = 2
	items := f.add(t, twins)
	if len(items) != 2 || len(f.tasks(t, order.TaskFilter{})) != 2 {
		t.Fatalf("quantity: %+v", items)
	}

	it, err := f.s.UpdateItem(f.ctx, f.p, items[0].ID, f.input("Linus", "Yo"))
	if err != nil || it.Recipient != "Linus" || len(f.tasks(t, order.TaskFilter{})) != 3 {
		t.Fatalf("update: %+v %v", it, err)
	}
	_, err = f.s.UpdateItem(f.ctx, f.p, it.ID, f.input("", ""))
	wantStatus(t, err, http.StatusUnprocessableEntity)

	found, err := f.s.Items(f.ctx, f.p, order.ItemFilter{ArticleID: f.a.ID, Status: order.ItemNotStarted, Query: "lin"}, "", 10)
	if err != nil || len(found) != 1 {
		t.Fatalf("search: %+v %v", found, err)
	}

	given, err := f.s.Handover(f.ctx, f.p, it.ID, true)
	if err != nil || given.Status != order.ItemGiven {
		t.Fatalf("handover: %+v %v", given, err)
	}
	wantStatus(t, f.s.DeleteItem(f.ctx, f.p, it.ID), http.StatusConflict)
	if back, err := f.s.Handover(f.ctx, f.p, it.ID, false); err != nil || back.Status != order.ItemNotStarted {
		t.Fatalf("take back: %+v %v", back, err)
	}
	if err := f.s.DeleteItem(f.ctx, f.p, it.ID); err != nil {
		t.Fatal(err)
	}
	wantStatus(t, f.s.DeleteItem(f.ctx, f.p, it.ID), http.StatusNotFound)
}

func TestTasksAndProgress(t *testing.T) {
	f := setup(t)
	item := f.add(t, f.input("Ada", "Hello"))[0]
	tasks := f.tasks(t, order.TaskFilter{Open: true})
	if len(tasks) != 2 {
		t.Fatalf("tasks: %+v", tasks)
	}
	me, other := order.Actor{UserID: testenv.Member}, order.Actor{UserID: testenv.Stranger}
	manager := order.Actor{UserID: testenv.Owner, Manager: true}
	all := []string{tasks[0].ID, tasks[1].ID}
	act := func(who order.Actor, action, reason string, id ...string) error {
		_, err := f.s.Act(f.ctx, f.p, order.Action{Action: action, Reason: reason, IDs: id}, who)
		return err
	}
	status := func() string {
		out, err := f.s.Items(f.ctx, f.p, order.ItemFilter{}, "", 10)
		if err != nil || len(out) != 1 {
			t.Fatalf("items: %v %v", out, err)
		}
		return out[0].Status
	}
	step := func(err error, want string) {
		t.Helper()
		if err != nil || status() != want {
			t.Fatalf("status %s, want %s (%v)", status(), want, err)
		}
	}
	wantStatus(t, act(me, "x", "", all...), http.StatusUnprocessableEntity)
	wantStatus(t, act(me, order.ActionFail, " ", all...), http.StatusUnprocessableEntity)
	wantStatus(t, act(me, order.ActionClaim, "", ids.New()), http.StatusNotFound)
	closed := f.p
	closed.Status = project.StatusDraft
	_, err := f.s.Act(f.ctx, closed, order.Action{Action: order.ActionClaim, IDs: all}, me)
	wantStatus(t, err, http.StatusConflict)

	step(act(me, order.ActionClaim, "", tasks[0].ID), order.ItemStarted)
	wantStatus(t, act(other, order.ActionDone, "", tasks[0].ID), http.StatusConflict)
	wantStatus(t, act(me, order.ActionReopen, "", tasks[0].ID), http.StatusConflict)
	step(act(manager, order.ActionRelease, "", tasks[0].ID), order.ItemNotStarted)
	step(act(me, order.ActionDone, "", tasks[0].ID), order.ItemPartial)
	step(act(me, order.ActionFail, "Fil cassé", tasks[1].ID), order.ItemFailed)

	sum, err := f.s.Summary(f.ctx, f.p, testenv.Member)
	if err != nil || sum.Total.Done != 1 || sum.Total.Failed != 1 || sum.Items[order.ItemFailed] != 1 {
		t.Fatalf("summary: %+v %v", sum, err)
	}
	step(act(me, order.ActionDone, "", tasks[1].ID), order.ItemFinished)
	step(act(me, order.ActionReopen, "", all...), order.ItemNotStarted)
	step(act(me, order.ActionClaim, "", all...), order.ItemStarted)

	projects := map[string]project.Project{f.p.ID: f.p}
	todo, err := f.s.Todo(f.ctx, projects, testenv.Member, "", 10)
	if err != nil || len(todo) != 2 || todo[0].Article != "Pull" || todo[0].Mine != 1 {
		t.Fatalf("todo: %+v %v", todo, err)
	}
	next, err := f.s.Todo(f.ctx, projects, testenv.Member, todo[0].OperationID, 10)
	if err != nil || len(next) != 1 {
		t.Fatalf("todo page: %+v %v", next, err)
	}
	empty := f.env.Create(t, testenv.Owner, "Vide")
	rows, err := f.s.Overview(f.ctx, []project.Project{f.p, empty}, testenv.Member)
	if err != nil || len(rows) != 2 || rows[0].Claimed != 2 || rows[1].Claimed != 0 {
		t.Fatalf("overview: %+v %v", rows, err)
	}
	orders, err := f.s.OrderIDs(f.ctx)
	if err != nil || len(orders) != 1 || orders[0] != f.p.ID {
		t.Fatalf("order ids: %v %v", orders, err)
	}
	mine := f.tasks(t, order.TaskFilter{AssigneeID: testenv.Member, Status: order.TaskClaimed, OperationID: f.logo})
	if len(mine) != 1 || mine[0].ItemID != item.ID {
		t.Fatalf("mine: %+v", mine)
	}
}

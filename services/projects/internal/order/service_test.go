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
	if _, err := f.s.Reserve(f.ctx, f.p, tasks[0].ItemID, testenv.Member); err != nil {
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

package production_test

import (
	"context"
	"testing"

	"github.com/Atelier-Epita/intranet/pkg/ids"
	"github.com/Atelier-Epita/intranet/pkg/problem"
	"github.com/Atelier-Epita/intranet/pkg/testkit"
	"github.com/Atelier-Epita/intranet/services/projects/internal/production"
	"github.com/Atelier-Epita/intranet/services/projects/internal/project"
	"github.com/Atelier-Epita/intranet/services/projects/internal/testenv"
)

const worker = testenv.Owner

// sale is a project made from an order of shirts, each with a back embroidery and two quotes.
type sale struct {
	*testing.T
	*testenv.Env
	ctx                context.Context
	product            string
	p                  project.Project
	order              string
	shirt, back, quote string
	shirtTasks         []production.TaskTemplate
}

func newSale(t *testing.T, shirts int64) *sale {
	t.Helper()
	s := &sale{T: t, Env: testenv.New(t), ctx: testkit.As(worker), order: ids.New(), shirt: ids.New(), back: ids.New(), quote: ids.New(), product: ids.New(),
		shirtTasks: []production.TaskTemplate{{Name: "Presser", Mode: production.TaskPerUnit}, {Name: "Emballer", Mode: production.TaskPerUnit},
			{Name: "Livrer", Mode: production.TaskPerOrder}}}
	p, err := s.Projects.Prepare(s.ctx, project.Input{Name: "Vente", SiteID: "paris", OrderID: s.order})
	s.must(err)
	s.p, err = s.Projects.Create(s.ctx, p)
	s.must(err)
	s.plan(1, shirts)
	return s
}

func (s *sale) must(err error) {
	s.Helper()
	if err != nil {
		s.Fatalf("%v (%v)", err, problem.From(err).Unwrap())
	}
}

func (s *sale) refused(err error, code string) {
	s.Helper()
	if err == nil || problem.From(err).Code != code {
		s.Fatalf("got %v, want %s", err, code)
	}
}

// plan sets the order: n shirts with their options.
func (s *sale) plan(revision int, n int64) *production.Plan {
	pl := production.Plan{OrderID: s.order, Number: "C-1", Status: "confirmed", SiteID: "paris", Revision: revision, DeliveryDate: "2026-10-01",
		Lines: []production.Line{
			{LineID: s.shirt, Kind: "item", ProductID: s.product, SKU: "TS", Name: "T-shirt", Quantity: n, Sourcing: "purchased",
				Attributes: map[string]string{"size": "M"}, Tasks: s.shirtTasks, Producible: true},
			{LineID: s.back, ParentLineID: s.shirt, Kind: "option", Name: "Grand dos", Quantity: n, PerParent: 1, Producible: true},
			{LineID: s.quote, ParentLineID: s.shirt, Kind: "option", Name: "Citation", Quantity: 2 * n, PerParent: 2, Producible: true,
				Personalization: []production.Personalization{{Key: "text", Label: "Texte", Type: "text", Text: "Carpe diem"}}},
		}}
	s.Sales.Plans[s.order] = pl
	return &pl
}

func (s *sale) set(pl *production.Plan) { s.Sales.Plans[s.order] = *pl }

func (s *sale) sync() production.Synced {
	s.Helper()
	res, err := s.Production.Sync(s.ctx, s.p)
	s.must(err)
	return res
}

func (s *sale) syncs(want production.Synced) {
	s.Helper()
	if got := s.sync(); got != want {
		s.Fatalf("sync %+v, want %+v", got, want)
	}
}

func (s *sale) items(f production.ItemFilter) []production.View {
	s.Helper()
	f.ProjectID = s.p.ID
	vs, err := s.Production.Items(s.ctx, f, "", 1000)
	s.must(err)
	return vs
}

// units returns the live units in the order of the line.
func (s *sale) units() []production.View {
	var out []production.View
	for _, v := range s.items(production.ItemFilter{Kind: production.KindUnit}) {
		if v.Live() {
			out = append(out, v)
		}
	}
	return out
}

func (s *sale) view(id string) production.View {
	s.Helper()
	it, err := s.Production.Item(s.ctx, id)
	s.must(err)
	v, err := s.Production.Detail(s.ctx, it)
	s.must(err)
	return v
}

func (s *sale) status(in production.StatusChange, items ...string) int {
	s.Helper()
	n, err := s.Production.SetItemStatus(s.ctx, s.p, production.StatusInput{ItemIDs: items, StatusChange: in})
	s.must(err)
	return n
}

func (s *sale) overview() production.Overview {
	s.Helper()
	o, err := s.Production.Overview(s.ctx, s.p)
	s.must(err)
	return o
}

// summary returns the last published summary.
func (s *sale) summary() (last production.Summary) {
	s.Helper()
	for _, ev := range s.Published(s, "projects.production.v1", production.EventUpdated) {
		var next production.Summary
		s.must(ev.Decode(&next))
		if next.Sequence > last.Sequence {
			last = next
		}
	}
	return last
}

package stock_test

import (
	"context"
	"errors"
	"slices"
	"testing"

	"github.com/Atelier-Epita/intranet/pkg/arn"
	"github.com/Atelier-Epita/intranet/pkg/mongox/mongotest"
	"github.com/Atelier-Epita/intranet/pkg/problem"
	"github.com/Atelier-Epita/intranet/pkg/svcclient"
	"github.com/Atelier-Epita/intranet/services/devices/internal/clients"
	"github.com/Atelier-Epita/intranet/services/devices/internal/model"
	"github.com/Atelier-Epita/intranet/services/devices/internal/stock"
	"github.com/Atelier-Epita/intranet/services/devices/internal/testenv"
)

func TestPoster(t *testing.T) {
	inv := testenv.NewInventory()
	inv.Add(clients.Item{ID: "c", Kind: "consumable", Unit: "m"})
	inv.Add(clients.Item{ID: "t", Kind: "tool"})
	p := &stock.Poster{Inventory: inv}
	ctx := context.Background()
	for id, want := range map[string]string{"c": "", "t": stock.ErrCodeRejected, "x": stock.ErrCodeNotFound} {
		if _, code, err := p.Consumable(ctx, id, "paris"); err != nil || code != want {
			t.Errorf("%s: %q %v", id, code, err)
		}
	}
	if _, code, err := p.Consumable(ctx, "c", "lyon"); err != nil || code != stock.ErrCodeRejected {
		t.Errorf("consumable of another site: %q %v", code, err)
	}
	inv.ItemErr = errors.New("down")
	if _, _, err := p.Consumable(ctx, "c", "paris"); err == nil {
		t.Fatal("error swallowed")
	}
	line := model.StockLine{ItemID: "c", Quantity: 1.0000001, Reference: "r1", Status: model.StockPending}
	for err, want := range map[error]string{
		svcclient.ErrForbidden: model.StockFailed, clients.ErrRejected: model.StockFailed,
		svcclient.ErrNotFound: model.StockFailed, problem.Unavailable("down"): model.StockPending,
	} {
		inv.MoveErr = err
		if got := p.Post(ctx, line, "", ""); got.Status != want {
			t.Errorf("%v: %+v", err, got)
		}
	}
	inv.MoveErr = nil
	if got := p.Post(ctx, line, "p", "why"); got.Status != model.StockDone || inv.Moves[0].Movement.Quantity != 1 {
		t.Fatalf("post: %+v %+v", got, inv.Moves)
	}
	if got := p.Post(ctx, line, "p", "why"); got.Status != model.StockDone || len(inv.Moves) != 1 {
		t.Fatal("reference not checked")
	}
	inv.HasErr = problem.Unavailable("down")
	if got := p.Post(ctx, line, "", ""); got.Status != model.StockPending {
		t.Fatalf("check failure: %+v", got)
	}
}

// authorizer fails the checks made on the stock of a project with its error.
type authorizer map[string]error

func (a authorizer) Check(_ context.Context, permission string, target arn.ARN, parents ...arn.ARN) error {
	if permission != stock.PermAdjust || target.String() != arn.New("inventory", "paris", "stock", "c").String() ||
		len(parents) == 0 || parents[0].String() != arn.Site("paris").String() {
		return errors.New("unexpected check")
	}
	for _, p := range parents[1:] {
		if err := a[p.Leaf().ID]; err != nil {
			return err
		}
	}
	return nil
}

// The caller must be allowed on the project of the item and on the one charged.
func TestLine(t *testing.T) {
	p := &stock.Poster{Authz: authorizer{"secret": problem.Forbidden("no"), "broken": problem.Unavailable("down")}}
	for _, c := range []struct {
		owner, charged string
		status, code   string
		fails          bool
	}{
		{"", "", model.StockPending, "", false},
		{"open", "open", model.StockPending, "", false},
		{"open", "other", model.StockPending, "", false},
		{"secret", "", model.StockFailed, stock.ErrCodeForbidden, false},
		{"open", "secret", model.StockFailed, stock.ErrCodeForbidden, false},
		{"open", "broken", model.StockPending, "", true},
	} {
		it := clients.Item{ID: "c", SiteID: "paris", ProjectID: c.owner, Unit: "m"}
		l, err := p.Line(t.Context(), it, 2, "r", c.charged)
		want := model.StockLine{ItemID: "c", Quantity: 2, Unit: "m", Reference: "r", Status: c.status, Error: c.code}
		if (err != nil) != c.fails || l != want {
			t.Errorf("%+v: %+v %v", c, l, err)
		}
	}
}

// Retrying a stored line posts it only for a caller allowed to adjust the stock.
func TestPostAs(t *testing.T) {
	inv := testenv.NewInventory()
	inv.Add(clients.Item{ID: "c", Kind: "consumable", Unit: "m"})
	p := &stock.Poster{Inventory: inv,
		Authz: authorizer{"secret": problem.Forbidden("no"), "broken": problem.Unavailable("down")}}
	pending := model.StockLine{ItemID: "c", Quantity: 1, Reference: "r", Status: model.StockPending}
	failed := pending
	failed.Status, failed.Error = model.StockFailed, stock.ErrCodeRejected
	try := func(l model.StockLine, project, status, code string, fails bool, moves int) {
		t.Helper()
		got, err := p.PostAs(t.Context(), l, project, "why")
		if (err != nil) != fails || got.Status != status || got.Error != code || len(inv.Moves) != moves {
			t.Errorf("%s on %q: %+v %v, %d moves", l.Status, project, got, err, len(inv.Moves))
		}
	}
	try(pending, "secret", model.StockPending, "", false, 0)
	try(failed, "secret", model.StockFailed, stock.ErrCodeForbidden, false, 0)
	try(failed, "broken", model.StockFailed, stock.ErrCodeRejected, true, 0)
	try(failed, "open", model.StockDone, "", false, 1)

	inv.ItemErr = problem.Unavailable("down")
	try(pending, "open", model.StockPending, "", true, 1)
	inv.ItemErr = nil
	gone := pending
	gone.ItemID, inv.MoveErr = "x", svcclient.ErrNotFound
	try(gone, "open", model.StockFailed, stock.ErrCodeNotFound, false, 1)
}

func TestFilament(t *testing.T) {
	for _, c := range []struct {
		mm, gramsPerMeter float64
		unit              string
		want              float64
		ok                bool
	}{
		{1500, 0, "m", 1.5, true},
		{1000, 0, "g", 2.98, true},
		{1000, 3, "kg", 0.003, true},
		{1.2345678, 0, "m", 0.001235, true},
		{1000, 0, "piece", 0, false},
	} {
		if got, ok := stock.Filament(c.mm, c.unit, c.gramsPerMeter); got != c.want || ok != c.ok {
			t.Errorf("%+v: %v %v", c, got, ok)
		}
	}
}

func TestExclusive(t *testing.T) {
	_, db := mongotest.Start(t)
	a, b := &stock.Poster{DB: db}, &stock.Poster{DB: db}
	var ran []string
	run := func(p *stock.Poster, id, name string, within func()) {
		t.Helper()
		if err := p.Exclusive(t.Context(), id, func(context.Context) error {
			ran = append(ran, name)
			within()
			return nil
		}); err != nil {
			t.Fatal(err)
		}
	}
	nop := func() {}
	run(a, "j1", "first", func() {
		run(b, "j1", "same job", nop)
		run(b, "j2", "other job", nop)
	})
	run(b, "j1", "later", nop)
	if want := []string{"first", "other job", "later"}; !slices.Equal(ran, want) {
		t.Fatalf("ran %q, want %q", ran, want)
	}
}

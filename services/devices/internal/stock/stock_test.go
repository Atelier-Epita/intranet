package stock_test

import (
	"context"
	"errors"
	"slices"
	"testing"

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
